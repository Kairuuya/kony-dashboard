package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"kony-dashboard/apps/api/db"
	"kony-dashboard/apps/api/internal/platform/config"
	"kony-dashboard/apps/api/internal/platform/database"
	"kony-dashboard/apps/api/internal/repacking"
)

func TestPostgres_RepackingEndToEndWorkflow(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping live PostgreSQL repacking integration test")
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, config.DatabaseConfig{
		URL:            dbURL,
		MaxConns:       5,
		MinConns:       1,
		ConnectTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	defer pool.Close()

	if err := db.MigrateUp(ctx, pool); err != nil {
		t.Fatalf("migrate up: %v", err)
	}

	_, err = pool.Exec(ctx, `
		TRUNCATE TABLE repacking_entries, master_cycletime, raw_ax, work_centers, employees CASCADE
	`)
	if err != nil {
		t.Fatalf("truncate repacking tables: %v", err)
	}

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	_, _ = f.NewSheet("raw_ax")
	_ = f.SetSheetRow("raw_ax", "A1", &[]string{
		"Production", "Item number", "Text", "Quantity", "Status",
		"Remain status", "Pool", "Work center", "Production Batch",
		"Schedule date", "ModuleID", "Item name",
	})
	_ = f.SetSheetRow("raw_ax", "A2", &[]any{
		"261205001", "ITM-RP-1", "Repack 500g", 1000, "Scheduled",
		"Material", "REPACK", "Kony 81", "B-001", 46266, "M1", "Kony 500g",
	})
	dateStyle, err := f.NewStyle(&excelize.Style{NumFmt: 14})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.SetCellStyle("raw_ax", "J2", "J2", dateStyle); err != nil {
		t.Fatal(err)
	}
	_, _ = f.NewSheet("master_employee")
	_ = f.SetSheetRow("master_employee", "A1", &[]string{"Employee ID", "Employee Name", "Position", "Status"})
	_ = f.SetSheetRow("master_employee", "A2", &[]any{"EMP-99", "Andi", "Operator", "active"})
	_, _ = f.NewSheet("master_cycletime")
	_ = f.SetSheetRow("master_cycletime", "A1", &[]string{"Item number", "Work center", "Cycle Time", "MP", "Berat per kemasan"})
	_ = f.SetSheetRow("master_cycletime", "A2", &[]any{"Kony 500g", 81, 18, 2, 0.5})
	_, _ = f.NewSheet("master_work_center")
	_ = f.SetSheetRow("master_work_center", "A1", &[]string{"Work Center", "Machine Type", "Pairing Work Center", "Status"})
	_ = f.SetSheetRow("master_work_center", "A2", &[]any{"KONY-81", "packing", "PROSES-01", "active"})
	_ = f.DeleteSheet("Sheet1")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("write xlsx: %v", err)
	}

	parsed, err := repacking.ParseWorkbook(bytes.NewReader(buf.Bytes()), "repacking.xlsm")
	if err != nil {
		t.Fatalf("parse workbook: %v", err)
	}

	repo := repacking.NewPostgresRepository(pool)
	if _, err := repo.UpsertWorkCenter(ctx, repacking.WorkCenter{WorkCenter: "KONY-81", MachineType: "packing", Status: "active"}); err != nil {
		t.Fatal(err)
	}
	parsed.CycleTimes[0].WorkCenter = "81"
	parsed.WorkCenters = append(parsed.WorkCenters, repacking.WorkCenter{WorkCenter: "KONY-92", MachineType: "packing", Status: "active"})
	parsed.CycleTimes = append(parsed.CycleTimes, repacking.MasterCycleTime{ItemNumber: "unregistered", WorkCenter: "92", CycleTimeSec: 1, MP: 1, BeratPerKemasan: 1})
	summary, err := repo.ImportWorkbook(ctx, parsed)
	if err != nil {
		t.Fatalf("import workbook: %v", err)
	}
	if summary.RawAXCount != 1 || summary.EmployeesCount != 1 || summary.CycleTimesCount != 1 || summary.RejectedCycleTimes != 1 || summary.WorkCentersCount != 0 {
		t.Fatalf("unexpected import summary: %+v", summary)
	}
	cycles, err := repo.ListCycleTimes(ctx)
	if err != nil || len(cycles) != 1 || cycles[0].WorkCenter != "KONY-81" {
		t.Fatalf("expected only validated and normalized cycle standard: %+v, %v", cycles, err)
	}
	if _, err := repo.UpsertWorkCenter(ctx, repacking.WorkCenter{WorkCenter: "Kony 81", MachineType: "packing", Status: "non"}); err != nil {
		t.Fatal(err)
	}

	orders, err := repo.ListOrders(ctx)
	if err != nil || len(orders) != 1 || orders[0].RawAXID == nil {
		t.Fatalf("unexpected orders after import: %+v (err=%v)", orders, err)
	}
	if order := orders[0]; order.ScheduleDate == nil || *order.ScheduleDate != "2026-09-01" ||
		len(order.MissingMasters) != 0 || order.WorkCenter != "KONY-81" || order.ItemName != "Kony 500g" {
		t.Fatalf("expected canonical work center and original ERP item name: %+v", order)
	}
	var sourceCenter string
	if err := pool.QueryRow(ctx, `SELECT work_center FROM raw_ax WHERE id=$1`, *orders[0].RawAXID).Scan(&sourceCenter); err != nil || sourceCenter != "Kony 81" {
		t.Fatalf("expected original ERP work center to be retained: %q, %v", sourceCenter, err)
	}

	aktualQty := 960.0
	loss := 0.01
	userID := uuid.New()
	_, err = pool.Exec(ctx, `INSERT INTO users (id, email, display_name, role) VALUES ($1, $2, 'Test user', 'admin')`, userID, userID.String()+"@example.test")
	if err != nil {
		t.Fatal(err)
	}
	entry, err := repo.CreateOrder(ctx, userID, repacking.CreateOrderInput{
		RawAXID:          orders[0].RawAXID,
		EmployeeID:       "EMP-99",
		AktualQtyKemasan: &aktualQty,
		LossKemasan:      &loss,
	})
	if err != nil {
		t.Fatalf("create repacking entry: %v", err)
	}
	if entry.WorkHoursPerPerson != 8 || entry.ManPower != 2 || entry.ActualEmployeeCount != 1 {
		t.Fatalf("expected shift hours, master MP, and selected headcount: %+v", entry)
	}
	hours := 7.5
	updated, err := repo.UpdateOrder(ctx, userID, entry.ID, repacking.UpdateOrderInput{
		WorkHoursPerPerson: &hours,
	})
	if err != nil || updated.WorkHoursPerPerson != hours {
		t.Fatalf("expected editable shift hours for an ERP order: %+v (err=%v)", updated, err)
	}

	if _, err := repo.UpsertWorkCenter(ctx, repacking.WorkCenter{WorkCenter: "SBA-80", MachineType: "proses"}); err == nil {
		t.Fatal("Repacking master should reject process work centers")
	}
	packing, err := repo.UpsertWorkCenter(ctx, repacking.WorkCenter{WorkCenter: "SBA-73", MachineType: "packing", PairingWorkCenter: "SBA-80"})
	if err != nil || packing.PairingWorkCenter != "" {
		t.Fatalf("packing must have no pairing: %+v, %v", packing, err)
	}
	var pairingIsNull bool
	if err := pool.QueryRow(ctx, `SELECT pairing_work_center IS NULL FROM work_centers WHERE id = $1`, packing.ID).Scan(&pairingIsNull); err != nil || !pairingIsNull {
		t.Fatalf("packing pairing must be NULL, got %v (%v)", pairingIsNull, err)
	}
	extra, err := repo.ImportWorkbook(ctx, &repacking.ParsedWorkbook{WorkCenters: []repacking.WorkCenter{
		{WorkCenter: "SBA-80", MachineType: "proses", Status: "active"},
		{WorkCenter: "SBA-29", MachineType: "packing", Status: "non"},
	}, RawAX: []repacking.RawAXRow{
		{Production: "process-order", WorkCenter: "SBA 80"},
		{Production: "optional-order", WorkCenter: "SBA-73"},
		{Production: "other-order", WorkCenter: "KONY-95"},
		{Production: "inactive-order", WorkCenter: "SBA-29"},
	}})
	if err != nil || extra.WorkCentersCount != 0 || extra.RawAXCount != 4 {
		t.Fatalf("expected process master skipped, raw ERP retained: %+v, %v", extra, err)
	}
	orders, err = repo.ListOrders(ctx)
	if err != nil || len(orders) != 2 || orders[1].Production != "optional-order" {
		t.Fatalf("expected standard and optional packing orders only: %+v, %v", orders, err)
	}
	dash, err := repo.GetDashboard(ctx, repacking.DashboardFilter{})
	if err != nil {
		t.Fatalf("get dashboard: %v", err)
	}
	if dash.TotalOrders != 1 || dash.ResolvedOrders != 1 || dash.TotalAktualBeratKg != 480 || dash.TotalWorkingHours != hours {
		t.Fatalf("unexpected dashboard result: %+v", dash)
	}
	extended, err := repo.GetDashboard(ctx, repacking.DashboardFilter{IncludeOptional: true})
	if err != nil || extended.TotalOrders != 2 {
		t.Fatalf("expected optional order in extended dashboard: %+v, %v", extended, err)
	}
	if _, err := repo.UpsertWorkCenter(ctx, repacking.WorkCenter{WorkCenter: "SBA-29", MachineType: "packing", Status: "active"}); err != nil {
		t.Fatal(err)
	}
	const optima = "QBond Optima  Dus 6 x 2.5 Kg"
	_, err = repo.ImportWorkbook(ctx, &repacking.ParsedWorkbook{
		RawAX:      []repacking.RawAXRow{{Production: "optima", ItemNumber: "050607211007", ItemName: optima, WorkCenter: "SBA-29", Quantity: 10}},
		CycleTimes: []repacking.MasterCycleTime{{ItemNumber: "Optima Dus 6 x 2.5 kg", WorkCenter: "29", CycleTimeSec: 176.64, MP: 2, BeratPerKemasan: 15}},
	})
	if err != nil {
		t.Fatal(err)
	}
	orders, err = repo.ListOrders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var optimaID *int64
	for _, order := range orders {
		if order.Production == "optima" && order.ItemName == optima && order.CycleTimeSec == 176.64 &&
			order.ManPower == 2 && order.BeratPerKemasan == 15 && len(order.MissingMasters) == 0 {
			optimaID = order.RawAXID
		}
	}
	if optimaID == nil {
		t.Fatal("Optima should display ERP name and resolve legacy standard")
	}
	exactQty := 10.0
	resolved, err := repo.CreateOrder(ctx, userID, repacking.CreateOrderInput{
		RawAXID: optimaID, ItemName: "Untrusted name", EmployeeID: "EMP-99", AktualQtyKemasan: &exactQty,
	})
	if err != nil || resolved.ItemName != optima || resolved.ManPower != 2 || resolved.CycleTimeSec != 176.64 {
		t.Fatalf("expected ERP identity and legacy cycle standard on save: %+v, %v", resolved, err)
	}

	var sameUnit bool
	err = pool.QueryRow(ctx, `SELECT repacking_item_name_key('Qbond PUR B Dus 6 x 500 gram') = repacking_item_name_key('Qbond PUR B Dus 6 x 500 gr')`).Scan(&sameUnit)
	if err != nil || !sameUnit {
		t.Fatalf("expected equivalent gram units: %v, %v", sameUnit, err)
	}
	if err := repo.SaveCycleNameAlias(ctx, repacking.CycleNameAlias{ItemNumber: "050607211007", WorkCenter: "29", LegacyName: "Optima Dus 6 x 2.5 kg"}); err != nil {
		t.Fatalf("save confirmed alias over equivalent work center: %v", err)
	}
	aliases, err := repo.ListCycleNameAliases(ctx)
	if err != nil || len(aliases) != 1 {
		t.Fatalf("expected one scoped alias: %+v, %v", aliases, err)
	}
	assistant := repacking.Employee{ID: "EMP-SECOND", Name: "Second employee", Status: "active"}
	if _, err := repo.UpsertEmployee(ctx, assistant); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdateOrder(ctx, userID, resolved.ID, repacking.UpdateOrderInput{
		EmployeeIDs: []string{"EMP-99", assistant.ID},
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteEmployee(ctx, assistant.ID); !errors.Is(err, repacking.ErrInUse) {
		t.Fatalf("expected secondary crew member to be protected: %v", err)
	}
	if err := repo.DeleteOrder(ctx, uuid.MustParse(resolved.ID)); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteEmployee(ctx, assistant.ID); err != nil {
		t.Fatalf("expected unused employee to be deletable: %v", err)
	}
	var rawRetained bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM raw_ax WHERE id = $1)`, optimaID).Scan(&rawRetained); err != nil || !rawRetained {
		t.Fatalf("deleting actual must preserve source ERP: %v, %v", rawRetained, err)
	}
	if err := repo.DeleteWorkCenter(ctx, packing.ID); !errors.Is(err, repacking.ErrInUse) {
		t.Fatalf("expected an ERP work center in use to be protected: %v", err)
	}
	outsideCenter, err := repo.UpsertWorkCenter(ctx, repacking.WorkCenter{WorkCenter: "KONY-95", MachineType: "packing", Status: "non"})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteWorkCenter(ctx, outsideCenter.ID); err != nil {
		t.Fatalf("ERP order should not block deletion outside Repacking scope: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM raw_ax WHERE production = 'other-order')`).Scan(&rawRetained); err != nil || !rawRetained {
		t.Fatalf("deleting outside work center must preserve the ERP order: %v, %v", rawRetained, err)
	}
	unusedCenter, err := repo.UpsertWorkCenter(ctx, repacking.WorkCenter{WorkCenter: "SBA-98", MachineType: "packing"})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteWorkCenter(ctx, unusedCenter.ID); err != nil {
		t.Fatalf("delete unused work center: %v", err)
	}
	unusedCycle, err := repo.UpsertCycleTime(ctx, repacking.MasterCycleTime{
		ItemNumber: "unused", WorkCenter: "73", CycleTimeSec: 1, MP: 1, BeratPerKemasan: 1,
	})
	if err != nil || unusedCycle.WorkCenter != "SBA-73" {
		t.Fatalf("expected canonical cycle work center: %+v, %v", unusedCycle, err)
	}
	if err := repo.DeleteCycleTime(ctx, unusedCycle.ID); err != nil {
		t.Fatalf("delete unused cycle time: %v", err)
	}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/repacking/activities/standards", strings.NewReader(`{"name":"Prepare material","durationSec":1800,"mp":2,"workCenter":""}`))
	repacking.NewHandler(repo).SaveActivityStandard(response, request)
	var standard repacking.ActivityStandard
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &standard) != nil ||
		standard.ID <= 0 || standard.DurationSec != 1800 || standard.MP != 2 || standard.WorkCenter != "" {
		t.Fatalf("expected to save activity standard with seconds and no work center, status=%d body=%s", response.Code, response.Body.String())
	}
	log, err := repo.SaveActivityLog(ctx, repacking.ActivityLog{
		Date: "2026-09-01", WorkCenter: "Kony 81", Mode: "packing", StandardID: standard.ID, Occurrences: 2,
	})
	if err != nil || log.LoadingHours != 2 {
		t.Fatalf("expected two activity events to load two man-hours: %+v, %v", log, err)
	}
	if _, err := repo.SaveActivityLog(ctx, repacking.ActivityLog{
		Date: log.Date, WorkCenter: "SBA-73", Mode: "proses", StandardID: standard.ID, Occurrences: 5,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveActivityLog(ctx, repacking.ActivityLog{
		Date: log.Date, WorkCenter: "SBA-73", Mode: "packing", StandardID: standard.ID, Occurrences: 1,
	}); err != nil {
		t.Fatal(err)
	}
	unassigned, err := repo.SaveActivityLog(ctx, repacking.ActivityLog{
		Date: log.Date, Mode: "packing", StandardID: standard.ID, Occurrences: 1,
	})
	if err != nil || unassigned.WorkCenter != "" || unassigned.LoadingHours != 1 {
		t.Fatalf("expected activity without a work center: %+v, %v", unassigned, err)
	}
	if _, err := repo.SaveActivityStandard(ctx, repacking.ActivityStandard{ID: standard.ID, Name: standard.Name, DurationSec: 3600, MP: 2}); err != nil {
		t.Fatal(err)
	}
	updatedLog, err := repo.SaveActivityLog(ctx, *log)
	if err != nil || updatedLog.LoadingHours != 2 {
		t.Fatalf("updating a log should preserve the previously captured standard: %+v, %v", updatedLog, err)
	}
	withActivities, err := repo.GetDashboard(ctx, repacking.DashboardFilter{
		From: log.Date, To: log.Date, IncludeOptional: true,
	})
	if err != nil || withActivities.TotalActivityLoadingHours != 4 || withActivities.TotalLoadingHours != 14 ||
		withActivities.TotalWorkingHours != hours {
		t.Fatalf("expected only packing activity (including optional center) without adding working hours: %+v, %v", withActivities, err)
	}
	for _, center := range withActivities.ByWorkCenter {
		if center.WorkCenter == "" {
			t.Fatal("activity without a work center must not produce an empty dashboard row")
		}
	}
	draft, err := repo.CreateOrder(ctx, userID, repacking.CreateOrderInput{
		RawAXID: optimaID, EmployeeID: "EMP-99",
	})
	if err != nil || draft.AktualQtyKemasan != nil || draft.LossKemasan != nil || draft.WorkHoursPerPerson != 8 {
		t.Fatalf("expected incomplete actual saved with default work hours: %+v, %v", draft, err)
	}
	overQty := 11.0
	if _, err := repo.UpdateOrder(ctx, userID, draft.ID, repacking.UpdateOrderInput{AktualQtyKemasan: &overQty}); !errors.Is(err, repacking.ErrInvalidInput) {
		t.Fatalf("expected unconfirmed overproduction to be rejected: %v", err)
	}
	saved, err := repo.UpdateOrder(ctx, userID, draft.ID, repacking.UpdateOrderInput{
		AktualQtyKemasan: &overQty, ConfirmWeightVariance: true,
	})
	if err != nil || saved.AktualQtyKemasan == nil || *saved.AktualQtyKemasan != overQty {
		t.Fatalf("expected confirmed overproduction to be saved: %+v, %v", saved, err)
	}
	saved, err = repo.UpdateOrder(ctx, userID, draft.ID, repacking.UpdateOrderInput{ClearAktualQtyKemasan: true})
	if err != nil || saved.AktualQtyKemasan != nil {
		t.Fatalf("expected actual to be cleared: %+v, %v", saved, err)
	}
	if err := repo.RemoveSourceOrder(ctx, *optimaID, userID); err != nil {
		t.Fatal(err)
	}
	if err := repo.RemoveSourceOrder(ctx, *optimaID, userID); err != nil {
		t.Fatalf("repeating a removal should be safe: %v", err)
	}
	var hasActual bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM raw_ax WHERE id=$1),
		EXISTS (SELECT 1 FROM repacking_entries WHERE raw_ax_id=$1)`, *optimaID).Scan(&rawRetained, &hasActual); err != nil || !rawRetained || hasActual {
		t.Fatalf("expected ERP source retained and actual removed: %v %v %v", rawRetained, hasActual, err)
	}
	if _, err := repo.CreateOrder(ctx, userID, repacking.CreateOrderInput{RawAXID: optimaID, EmployeeID: "EMP-99"}); !errors.Is(err, repacking.ErrNotFound) {
		t.Fatalf("removed order should not accept new actuals: %v", err)
	}
	orders, err = repo.ListOrders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, order := range orders {
		if order.RawAXID != nil && *order.RawAXID == *optimaID {
			t.Fatal("removed order still appears in Repacking Orders")
		}
	}
}

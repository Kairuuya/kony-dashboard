package integration

import (
	"bytes"
	"context"
	"os"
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
		"Material", "REPACK", "PACK-01", "B-001", "2026-12-05", "M1", "Kony 500g",
	})
	_, _ = f.NewSheet("master_employee")
	_ = f.SetSheetRow("master_employee", "A1", &[]string{"Employee ID", "Employee Name", "Position", "Status"})
	_ = f.SetSheetRow("master_employee", "A2", &[]any{"EMP-99", "Andi", "Operator", "active"})
	_, _ = f.NewSheet("master_cycletime")
	_ = f.SetSheetRow("master_cycletime", "A1", &[]string{"Item number", "Work center", "Cycle Time", "MP", "Berat per kemasan"})
	_ = f.SetSheetRow("master_cycletime", "A2", &[]any{"ITM-RP-1", "PACK-01", 18, 2, 0.5})
	_, _ = f.NewSheet("master_work_center")
	_ = f.SetSheetRow("master_work_center", "A1", &[]string{"Work Center", "Machine Type", "Pairing Work Center", "Status"})
	_ = f.SetSheetRow("master_work_center", "A2", &[]any{"PACK-01", "packing", "PROSES-01", "active"})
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
	summary, err := repo.ImportWorkbook(ctx, parsed)
	if err != nil {
		t.Fatalf("import workbook: %v", err)
	}
	if summary.RawAXCount != 1 || summary.EmployeesCount != 1 || summary.CycleTimesCount != 1 || summary.WorkCentersCount != 1 {
		t.Fatalf("unexpected import summary: %+v", summary)
	}

	orders, err := repo.ListOrders(ctx)
	if err != nil || len(orders) != 1 || orders[0].RawAXID == nil {
		t.Fatalf("unexpected orders after import: %+v (err=%v)", orders, err)
	}

	aktualQty := 960.0
	entry, err := repo.CreateOrder(ctx, uuid.Nil, repacking.CreateOrderInput{
		RawAXID:          orders[0].RawAXID,
		EmployeeID:       "EMP-99",
		ManPower:         2,
		AktualQtyKemasan: &aktualQty,
	})
	if err != nil {
		t.Fatalf("create repacking entry: %v", err)
	}
	if entry.WorkHoursPerPerson != 8 {
		t.Fatalf("expected default 8h, got %v", entry.WorkHoursPerPerson)
	}

	dash, err := repo.GetDashboard(ctx)
	if err != nil {
		t.Fatalf("get dashboard: %v", err)
	}
	if dash.ResolvedOrders != 1 || dash.TotalAktualBeratKg != 480 {
		t.Fatalf("unexpected dashboard result: %+v", dash)
	}
}

package repacking

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"kony-dashboard/apps/api/internal/auth"
)

func TestSaveActivityStandardSeconds(t *testing.T) {
	handler := NewHandler(newMemoryRepo())
	for _, tc := range []struct {
		name, body, want string
		code             int
	}{
		{"seconds", `{"name":"Cuci filter","durationSec":180,"mp":2,"workCenter":""}`, `"durationSec":180`, http.StatusOK},
		{"old field", `{"name":"Cuci filter","minutes":3,"mp":2}`, "isi waktu (s)", http.StatusBadRequest},
		{"missing MP", `{"name":"Cuci filter","durationSec":180}`, "isi MP standar", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := httptest.NewRecorder()
			handler.SaveActivityStandard(resp, httptest.NewRequest(http.MethodPost, "/repacking/activities/standards", strings.NewReader(tc.body)))
			if resp.Code != tc.code || !strings.Contains(resp.Body.String(), tc.want) {
				t.Fatalf("status=%d body=%s", resp.Code, resp.Body.String())
			}
		})
	}
}

type memoryRepo struct {
	employees   map[string]Employee
	workCenters map[string]WorkCenter
	cycleTimes  map[string]MasterCycleTime
	rawAX       []RawAXRow
	entries     map[string]RepackingEntry
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{
		employees: make(map[string]Employee),
		workCenters: map[string]WorkCenter{
			"PACK-81": {ID: 1, WorkCenter: "PACK-81", MachineType: "packing", Status: "active"},
			"PACK-92": {ID: 2, WorkCenter: "PACK-92", MachineType: "packing", Status: "active"},
		},
		cycleTimes: make(map[string]MasterCycleTime),
		entries:    make(map[string]RepackingEntry),
	}
}

func (m *memoryRepo) ImportWorkbook(_ context.Context, parsed *ParsedWorkbook) (*ImportSummary, error) {
	for _, e := range parsed.Employees {
		m.employees[e.ID] = e
	}
	centers, _ := m.ListWorkCenters(context.Background())
	valid, rejected := validateWorkbookCycles(parsed.CycleTimes, indexWorkCenters(centers))
	for _, ct := range valid {
		m.cycleTimes[ct.ItemNumber+"|"+ct.WorkCenter] = ct
	}
	for i, r := range parsed.RawAX {
		r.ID = int64(i + 1)
		m.rawAX = append(m.rawAX, r)
	}
	return &ImportSummary{
		RawAXCount:          len(parsed.RawAX),
		EmployeesCount:      len(parsed.Employees),
		CycleTimesCount:     len(valid),
		RejectedCycleTimes:  len(rejected),
		SkippedOrEmptyCount: parsed.SkippedCount,
	}, nil
}

func (m *memoryRepo) ListOrders(_ context.Context) ([]RepackingOrderView, error) {
	var out []RepackingOrderView
	for _, ra := range m.rawAX {
		var linked *RepackingEntry
		for _, e := range m.entries {
			if e.RawAXID != nil && *e.RawAXID == ra.ID {
				copyE := e
				linked = &copyE
				break
			}
		}
		wc, wcOk := m.workCenters[ra.WorkCenter]
		ct, ctOk := m.cycleTimes[ra.ItemNumber+"|"+ra.WorkCenter]
		var wcPtr *WorkCenter
		if wcOk {
			wcPtr = &wc
		}
		var ctPtr *MasterCycleTime
		if ctOk {
			ctPtr = &ct
		}
		var empPtr *Employee
		if linked != nil {
			if e, ok := m.employees[linked.EmployeeID]; ok {
				empPtr = &e
			}
		}
		view := RepackingOrderView{
			RawAXID:            &ra.ID,
			Production:         ra.Production,
			ItemNumber:         ra.ItemNumber,
			Quantity:           ra.Quantity,
			WorkCenter:         ra.WorkCenter,
			ItemName:           ra.ItemName,
			WorkHoursPerPerson: DefaultWorkHoursPerPerson,
		}
		if ra.ScheduleDate != nil {
			date := ra.ScheduleDate.Format("2006-01-02")
			view.ScheduleDate = &date
		}
		if wcPtr != nil {
			view.MachineType = wcPtr.MachineType
		}
		if ctPtr != nil {
			view.CycleTimeSec = ctPtr.CycleTimeSec
			view.ManPower = ctPtr.MP
			view.BeratPerKemasan = ctPtr.BeratPerKemasan
		}
		if linked != nil {
			id := linked.ID
			view.EntryID = &id
			view.EmployeeID = linked.EmployeeID
			view.EmployeeName = linked.EmployeeName
			view.CycleTimeSec = linked.CycleTimeSec
			view.ManPower = linked.ManPower
			view.WorkHoursPerPerson = linked.WorkHoursPerPerson
			view.BeratPerKemasan = linked.BeratPerKemasan
			view.AktualQtyKemasan = linked.AktualQtyKemasan
			view.LossKemasan = linked.LossKemasan
		}
		var missing []string
		if wcPtr == nil {
			missing = append(missing, "MISSING_WORK_CENTER")
		}
		if ctPtr == nil && linked == nil {
			missing = append(missing, "MISSING_MASTER_CYCLETIME")
		}
		if linked != nil && empPtr == nil {
			missing = append(missing, "MISSING_EMPLOYEE")
		}
		view.MissingMasters = missing
		if len(missing) == 0 && view.AktualQtyKemasan != nil {
			metrics := CalculateMetrics(MetricInput{
				Quantity:           view.Quantity,
				CycleTimeSec:       view.CycleTimeSec,
				ManPower:           view.ManPower,
				WorkHoursPerPerson: view.WorkHoursPerPerson,
				BeratPerKemasan:    view.BeratPerKemasan,
				AktualQtyKemasan:   *view.AktualQtyKemasan,
			})
			view.Metrics = &metrics
		}
		out = append(out, view)
	}
	return out, nil
}

func (m *memoryRepo) GetDashboard(ctx context.Context, filter DashboardFilter) (*DashboardSummary, error) {
	orders, err := m.ListOrders(ctx)
	if err != nil {
		return nil, err
	}
	return AggregateDashboard(orders, nil, filter), nil
}

func (m *memoryRepo) CreateOrder(_ context.Context, _ uuid.UUID, in CreateOrderInput) (*RepackingEntry, error) {
	if in.ManPower <= 0 || (in.AktualQtyKemasan != nil && *in.AktualQtyKemasan < 0) || in.EmployeeID == "" {
		return nil, fmt.Errorf("%w: invalid input", ErrInvalidInput)
	}
	emp, ok := m.employees[in.EmployeeID]
	if !ok {
		return nil, fmt.Errorf("%w: missing employee", ErrMissingMasterData)
	}
	wc, ok := m.workCenters[in.WorkCenter]
	if !ok || wc.Status == "non" {
		return nil, fmt.Errorf("%w: missing work center", ErrMissingMasterData)
	}
	ct, ok := m.cycleTimes[in.ItemNumber+"|"+in.WorkCenter]
	if !ok {
		return nil, fmt.Errorf("%w: missing master_cycletime", ErrMissingMasterData)
	}
	wh := DefaultWorkHoursPerPerson
	if in.WorkHoursPerPerson != nil && *in.WorkHoursPerPerson > 0 {
		wh = *in.WorkHoursPerPerson
	}
	id := uuid.NewString()
	entry := RepackingEntry{
		ID:                 id,
		RawAXID:            in.RawAXID,
		Production:         in.Production,
		ItemNumber:         in.ItemNumber,
		ItemName:           in.ItemName,
		WorkCenter:         in.WorkCenter,
		Quantity:           in.Quantity,
		EmployeeID:         emp.ID,
		EmployeeName:       emp.Name,
		CycleTimeSec:       ct.CycleTimeSec,
		ManPower:           in.ManPower,
		WorkHoursPerPerson: wh,
		BeratPerKemasan:    ct.BeratPerKemasan,
		AktualQtyKemasan:   in.AktualQtyKemasan,
		LossKemasan:        in.LossKemasan,
		UpdatedAt:          time.Now(),
	}
	m.entries[id] = entry
	return &entry, nil
}

func (m *memoryRepo) UpdateOrder(_ context.Context, _ uuid.UUID, id string, in UpdateOrderInput) (*RepackingEntry, error) {
	cur, ok := m.entries[id]
	if !ok {
		return nil, ErrNotFound
	}
	if in.ManPower != nil {
		cur.ManPower = *in.ManPower
	}
	if in.WorkHoursPerPerson != nil {
		cur.WorkHoursPerPerson = *in.WorkHoursPerPerson
	}
	if in.AktualQtyKemasan != nil {
		cur.AktualQtyKemasan = in.AktualQtyKemasan
	}
	m.entries[id] = cur
	return &cur, nil
}

func (m *memoryRepo) ListEmployees(_ context.Context) ([]Employee, error) {
	var out []Employee
	for _, e := range m.employees {
		out = append(out, e)
	}
	return out, nil
}

func (m *memoryRepo) UpsertEmployee(_ context.Context, emp Employee) (*Employee, error) {
	m.employees[emp.ID] = emp
	return &emp, nil
}

func (m *memoryRepo) ListWorkCenters(_ context.Context) ([]WorkCenter, error) {
	var out []WorkCenter
	for _, wc := range m.workCenters {
		out = append(out, wc)
	}
	return out, nil
}

func (m *memoryRepo) UpsertWorkCenter(_ context.Context, wc WorkCenter) (*WorkCenter, error) {
	m.workCenters[wc.WorkCenter] = wc
	return &wc, nil
}

func (m *memoryRepo) ListCycleTimes(_ context.Context) ([]MasterCycleTime, error) {
	var out []MasterCycleTime
	for _, ct := range m.cycleTimes {
		out = append(out, ct)
	}
	return out, nil
}

func (m *memoryRepo) ListCycleNameAliases(_ context.Context) ([]CycleNameAlias, error) {
	return nil, nil
}

func (m *memoryRepo) SaveCycleNameAlias(_ context.Context, _ CycleNameAlias) error {
	return nil
}

func (m *memoryRepo) DeleteOrder(_ context.Context, id uuid.UUID) error {
	if _, ok := m.entries[id.String()]; !ok {
		return ErrNotFound
	}
	delete(m.entries, id.String())
	return nil
}

func (m *memoryRepo) DeleteEmployee(_ context.Context, _ string) error  { return nil }
func (m *memoryRepo) DeleteWorkCenter(_ context.Context, _ int64) error { return nil }
func (m *memoryRepo) DeleteCycleTime(_ context.Context, _ int64) error  { return nil }

func (m *memoryRepo) ListActivityStandards(context.Context) ([]ActivityStandard, error) {
	return nil, nil
}
func (m *memoryRepo) SaveActivityStandard(_ context.Context, item ActivityStandard) (*ActivityStandard, error) {
	return &item, nil
}
func (m *memoryRepo) DeleteActivityStandard(context.Context, int64) error     { return nil }
func (m *memoryRepo) ListActivityLogs(context.Context) ([]ActivityLog, error) { return nil, nil }
func (m *memoryRepo) SaveActivityLog(_ context.Context, item ActivityLog) (*ActivityLog, error) {
	return &item, nil
}
func (m *memoryRepo) DeleteActivityLog(context.Context, int64) error { return nil }

func (m *memoryRepo) UpsertCycleTime(_ context.Context, ct MasterCycleTime) (*MasterCycleTime, error) {
	m.cycleTimes[ct.ItemNumber+"|"+ct.WorkCenter] = ct
	return &ct, nil
}

func (m *memoryRepo) CreateCycleTime(ctx context.Context, ct MasterCycleTime) (*MasterCycleTime, error) {
	if _, exists := m.cycleTimes[ct.ItemNumber+"|"+ct.WorkCenter]; exists {
		return nil, ErrCycleTimeExists
	}
	return m.UpsertCycleTime(ctx, ct)
}

func withPrincipal(req *http.Request, role auth.Role) *http.Request {
	ctx := auth.WithPrincipal(req.Context(), auth.Principal{
		UserID: uuid.New(),
		Role:   role,
	})
	return req.WithContext(ctx)
}

func TestHandler_UseOtherCenterStandard(t *testing.T) {
	repo := newMemoryRepo()
	router := chi.NewRouter()
	NewHandler(repo).RegisterRoutes(router)

	book, err := excelize.OpenReader(bytes.NewReader(buildTestRepackingWorkbook(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	if err := book.SetCellStr("master_cycletime", "B2", "PACK-92"); err != nil {
		t.Fatal(err)
	}
	workbook, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	choose := func(source string) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		_ = form.WriteField("itemNumber", "ITM-001")
		_ = form.WriteField("workCenter", "PACK-81")
		_ = form.WriteField("legacyName", "Kony Repack 500g")
		_ = form.WriteField("sourceWorkCenter", source)
		part, _ := form.CreateFormFile("file", "repacking.xlsx")
		_, _ = part.Write(workbook.Bytes())
		_ = form.Close()
		req := httptest.NewRequest(http.MethodPost, "/repacking/import/preview/alias", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, withPrincipal(req, auth.RoleProductionManager))
		return rec
	}
	if rec := choose("PACK-80"); rec.Code != http.StatusConflict || len(repo.cycleTimes) != 0 {
		t.Fatalf("unlisted machine should not be usable: %d %s", rec.Code, rec.Body)
	}
	rec := choose("PACK-92")
	var preview ImportPreview
	if err := json.Unmarshal(rec.Body.Bytes(), &preview); err != nil ||
		rec.Code != http.StatusOK || preview.ReadyRows != 1 || len(repo.rawAX) != 0 {
		t.Fatalf("expected refreshed preview without an ERP import: %d %s", rec.Code, rec.Body)
	}
	got := repo.cycleTimes["ITM-001|PACK-81"]
	if got.CycleTimeSec != 18 || got.MP != 2 || got.BeratPerKemasan != 0.5 {
		t.Fatalf("unexpected copied standard: %+v", got)
	}
	if rec := choose("PACK-92"); rec.Code != http.StatusConflict {
		t.Fatalf("existing target standard should not be overwritten: %d %s", rec.Code, rec.Body)
	}
}

func TestHandler_ImportCreateUpdateAndDashboard(t *testing.T) {
	repo := newMemoryRepo()
	h := NewHandler(repo)
	r := chi.NewRouter()
	h.RegisterRoutes(r)

	// 1. Viewer cannot import
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("file", "repacking.xlsm")
	_, _ = part.Write(buildTestRepackingWorkbook(t))
	_ = mw.Close()

	reqViewer := httptest.NewRequest(http.MethodPost, "/repacking/import", bytes.NewReader(body.Bytes()))
	reqViewer.Header.Set("Content-Type", mw.FormDataContentType())
	recViewer := httptest.NewRecorder()
	r.ServeHTTP(recViewer, withPrincipal(reqViewer, auth.RoleViewer))
	if recViewer.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for viewer import, got %d", recViewer.Code)
	}

	reqPreview := httptest.NewRequest(http.MethodPost, "/repacking/import/preview", bytes.NewReader(body.Bytes()))
	reqPreview.Header.Set("Content-Type", mw.FormDataContentType())
	recPreview := httptest.NewRecorder()
	r.ServeHTTP(recPreview, withPrincipal(reqPreview, auth.RoleProductionManager))
	var preview ImportPreview
	err := json.Unmarshal(recPreview.Body.Bytes(), &preview)
	if err != nil || recPreview.Code != http.StatusOK || preview.SourceRows != 1 ||
		preview.CandidateRows != 1 || preview.ReadyRows != 1 || len(repo.rawAX) != 0 {
		t.Fatalf("expected read-only preview before import, got %d (%s), %v", recPreview.Code, recPreview.Body.String(), err)
	}

	// 2. Manager imports .xlsm workbook
	reqImport := httptest.NewRequest(http.MethodPost, "/repacking/import", bytes.NewReader(body.Bytes()))
	reqImport.Header.Set("Content-Type", mw.FormDataContentType())
	recImport := httptest.NewRecorder()
	r.ServeHTTP(recImport, withPrincipal(reqImport, auth.RoleProductionManager))
	if recImport.Code != http.StatusOK {
		t.Fatalf("expected 200 on import, got %d (%s)", recImport.Code, recImport.Body.String())
	}

	// 3. Strict no-fallback check: missing master_cycletime returns 422
	badPayload := []byte(`{"itemNumber":"UNKNOWN","workCenter":"PACK-81","quantity":100,"employeeId":"EMP-001","manPower":2,"aktualQtyKemasan":90}`)
	reqMissing := httptest.NewRequest(http.MethodPost, "/repacking/orders", bytes.NewReader(badPayload))
	recMissing := httptest.NewRecorder()
	r.ServeHTTP(recMissing, withPrincipal(reqMissing, auth.RoleProductionManager))
	if recMissing.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when master_cycletime is missing, got %d", recMissing.Code)
	}

	// 4. Valid CreateOrder defaults workHoursPerPerson to 8
	validPayload := []byte(`{"rawAxId":1,"production":"260831012","itemNumber":"ITM-001","workCenter":"PACK-81","quantity":1000,"employeeId":"EMP-001","manPower":2,"aktualQtyKemasan":950}`)
	reqCreate := httptest.NewRequest(http.MethodPost, "/repacking/orders", bytes.NewReader(validPayload))
	recCreate := httptest.NewRecorder()
	r.ServeHTTP(recCreate, withPrincipal(reqCreate, auth.RoleProductionManager))
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 on valid create, got %d (%s)", recCreate.Code, recCreate.Body.String())
	}
	var created RepackingEntry
	_ = json.Unmarshal(recCreate.Body.Bytes(), &created)
	if created.WorkHoursPerPerson != 8 {
		t.Fatalf("expected default workHoursPerPerson=8, got %v", created.WorkHoursPerPerson)
	}

	// 5. Dashboard reflects resolved WHE %
	reqDash := httptest.NewRequest(http.MethodGet, "/repacking/dashboard", nil)
	recDash := httptest.NewRecorder()
	r.ServeHTTP(recDash, withPrincipal(reqDash, auth.RoleViewer))
	if recDash.Code != http.StatusOK {
		t.Fatalf("expected 200 dashboard, got %d", recDash.Code)
	}
	var dash DashboardSummary
	_ = json.Unmarshal(recDash.Body.Bytes(), &dash)
	if dash.ResolvedOrders != 1 || dash.AverageWHEPercent <= 0 {
		t.Fatalf("unexpected dashboard summary: %+v", dash)
	}
}

func (m *memoryRepo) RemoveSourceOrder(_ context.Context, _ int64, _ uuid.UUID) error { return nil }

package repacking

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/auth"
)

type memoryRepo struct {
	employees   map[string]Employee
	workCenters map[string]WorkCenter
	cycleTimes  map[string]MasterCycleTime
	rawAX       []RawAXRow
	entries     map[string]RepackingEntry
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{
		employees:   make(map[string]Employee),
		workCenters: make(map[string]WorkCenter),
		cycleTimes:  make(map[string]MasterCycleTime),
		entries:     make(map[string]RepackingEntry),
	}
}

func (m *memoryRepo) ImportWorkbook(_ context.Context, parsed *ParsedWorkbook) (*ImportSummary, error) {
	for _, e := range parsed.Employees {
		m.employees[e.ID] = e
	}
	for _, wc := range parsed.WorkCenters {
		m.workCenters[wc.WorkCenter] = wc
	}
	for _, ct := range parsed.CycleTimes {
		m.cycleTimes[ct.ItemNumber+"|"+ct.WorkCenter] = ct
	}
	for i, r := range parsed.RawAX {
		r.ID = int64(i + 1)
		m.rawAX = append(m.rawAX, r)
	}
	return &ImportSummary{
		RawAXCount:          len(parsed.RawAX),
		EmployeesCount:      len(parsed.Employees),
		CycleTimesCount:     len(parsed.CycleTimes),
		WorkCentersCount:    len(parsed.WorkCenters),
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
			qty := linked.AktualQtyKemasan
			view.AktualQtyKemasan = &qty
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

func (m *memoryRepo) GetDashboard(ctx context.Context) (*DashboardSummary, error) {
	orders, err := m.ListOrders(ctx)
	if err != nil {
		return nil, err
	}
	return AggregateDashboard(orders), nil
}

func (m *memoryRepo) CreateOrder(_ context.Context, _ uuid.UUID, in CreateOrderInput) (*RepackingEntry, error) {
	if in.ManPower <= 0 || in.AktualQtyKemasan == nil || *in.AktualQtyKemasan < 0 || in.EmployeeID == "" {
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
		AktualQtyKemasan:   *in.AktualQtyKemasan,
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
		cur.AktualQtyKemasan = *in.AktualQtyKemasan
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

func (m *memoryRepo) UpsertCycleTime(_ context.Context, ct MasterCycleTime) (*MasterCycleTime, error) {
	m.cycleTimes[ct.ItemNumber+"|"+ct.WorkCenter] = ct
	return &ct, nil
}

func withPrincipal(req *http.Request, role auth.Role) *http.Request {
	ctx := auth.WithPrincipal(req.Context(), auth.Principal{
		UserID: uuid.New(),
		Role:   role,
	})
	return req.WithContext(ctx)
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

	// 2. Manager imports .xlsm workbook
	reqImport := httptest.NewRequest(http.MethodPost, "/repacking/import", bytes.NewReader(body.Bytes()))
	reqImport.Header.Set("Content-Type", mw.FormDataContentType())
	recImport := httptest.NewRecorder()
	r.ServeHTTP(recImport, withPrincipal(reqImport, auth.RoleProductionManager))
	if recImport.Code != http.StatusOK {
		t.Fatalf("expected 200 on import, got %d (%s)", recImport.Code, recImport.Body.String())
	}

	// 3. Strict no-fallback check: missing master_cycletime returns 422
	badPayload := []byte(`{"itemNumber":"UNKNOWN","workCenter":"PACK-01","quantity":100,"employeeId":"EMP-001","manPower":2,"aktualQtyKemasan":90}`)
	reqMissing := httptest.NewRequest(http.MethodPost, "/repacking/orders", bytes.NewReader(badPayload))
	recMissing := httptest.NewRecorder()
	r.ServeHTTP(recMissing, withPrincipal(reqMissing, auth.RoleProductionManager))
	if recMissing.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when master_cycletime is missing, got %d", recMissing.Code)
	}

	// 4. Valid CreateOrder defaults workHoursPerPerson to 8
	validPayload := []byte(`{"rawAxId":1,"production":"260831012","itemNumber":"ITM-001","workCenter":"PACK-01","quantity":1000,"employeeId":"EMP-001","manPower":2,"aktualQtyKemasan":950}`)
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

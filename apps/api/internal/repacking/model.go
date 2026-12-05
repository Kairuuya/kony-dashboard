package repacking

import (
	"errors"
	"strings"
	"time"
)

const DefaultWorkHoursPerPerson = 8.0

var (
	ErrMissingMasterData = errors.New("required master data is missing or incomplete")
	ErrInvalidInput      = errors.New("invalid repacking input")
	ErrNotFound          = errors.New("repacking record not found")
)

type Employee struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Position  string    `json:"position"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type WorkCenter struct {
	ID                int64     `json:"id"`
	WorkCenter        string    `json:"workCenter"`
	MachineType       string    `json:"machineType"`
	PairingWorkCenter string    `json:"pairingWorkCenter"`
	Status            string    `json:"status"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type RawAXRow struct {
	ID              int64      `json:"id"`
	ImportBatchID   *string    `json:"importBatchId,omitempty"`
	Production      string     `json:"production"`
	ItemNumber      string     `json:"itemNumber"`
	Text            string     `json:"text"`
	Quantity        float64    `json:"quantity"`
	Status          string     `json:"status"`
	RemainStatus    string     `json:"remainStatus"`
	Pool            string     `json:"pool"`
	WorkCenter      string     `json:"workCenter"`
	ProductionBatch string     `json:"productionBatch"`
	ScheduleDate    *time.Time `json:"scheduleDate,omitempty"`
	ModuleID        string     `json:"moduleId"`
	ItemName        string     `json:"itemName"`
}

type MasterCycleTime struct {
	ID              int64     `json:"id"`
	ItemNumber      string    `json:"itemNumber"`
	WorkCenter      string    `json:"workCenter"`
	CycleTimeSec    float64   `json:"cycleTimeSec"`
	MP              float64   `json:"mp"`
	BeratPerKemasan float64   `json:"beratPerKemasan"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type RepackingEntry struct {
	ID                 string    `json:"id"`
	RawAXID            *int64    `json:"rawAxId,omitempty"`
	Production         string    `json:"production"`
	ItemNumber         string    `json:"itemNumber"`
	ItemName           string    `json:"itemName"`
	WorkCenter         string    `json:"workCenter"`
	Quantity           float64   `json:"quantity"`
	EmployeeID          string    `json:"employeeId"`
	EmployeeIDs         []string  `json:"employeeIds"`
	EmployeeName        string    `json:"employeeName"`
	CycleTimeSec        float64   `json:"cycleTimeSec"`
	ManPower            float64   `json:"manPower"`
	ActualEmployeeCount float64   `json:"actualEmployeeCount"`
	WorkHoursPerPerson  float64   `json:"workHoursPerPerson"`
	BeratPerKemasan     float64   `json:"beratPerKemasan"`
	AktualQtyKemasan    float64   `json:"aktualQtyKemasan"`
	LossKemasan         float64   `json:"lossKemasan"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type MetricInput struct {
	Quantity            float64
	CycleTimeSec        float64
	ManPower            float64
	ActualEmployeeCount float64
	WorkHoursPerPerson  float64
	BeratPerKemasan     float64
	AktualQtyKemasan    float64
	LossKemasan         float64
}

type CalculatedMetrics struct {
	LoadingHours      float64 `json:"loadingHours"`
	WorkingHours      float64 `json:"workingHours"`
	WHEPercent        float64 `json:"whePercent"`
	PlanningKemasanKg float64 `json:"planningKemasanKg"`
	AktualBeratKg     float64 `json:"aktualBeratKg"`
	LossPacking       float64 `json:"lossPacking"`
}

type RepackingOrderView struct {
	RawAXID            *int64             `json:"rawAxId,omitempty"`
	EntryID            *string            `json:"entryId,omitempty"`
	Production         string             `json:"production"`
	ItemNumber         string             `json:"itemNumber"`
	Text               string             `json:"text"`
	Quantity           float64            `json:"quantity"`
	Status             string             `json:"status"`
	RemainStatus       string             `json:"remainStatus"`
	Pool               string             `json:"pool"`
	WorkCenter         string             `json:"workCenter"`
	ProductionBatch    string             `json:"productionBatch"`
	ScheduleDate       *string            `json:"scheduleDate,omitempty"`
	ModuleID           string             `json:"moduleId"`
	ItemName           string             `json:"itemName"`
	EmployeeID          string             `json:"employeeId"`
	EmployeeIDs         []string           `json:"employeeIds"`
	EmployeeName        string             `json:"employeeName"`
	CycleTimeSec        float64            `json:"cycleTimeSec"`
	ManPower            float64            `json:"manPower"`
	ActualEmployeeCount float64            `json:"actualEmployeeCount"`
	WorkHoursPerPerson  float64            `json:"workHoursPerPerson"`
	BeratPerKemasan     float64            `json:"beratPerKemasan"`
	AktualQtyKemasan    *float64           `json:"aktualQtyKemasan,omitempty"`
	LossKemasan         float64            `json:"lossKemasan"`
	MissingMasters     []string           `json:"missingMasters"`
	Metrics            *CalculatedMetrics `json:"metrics,omitempty"`
}

type WorkCenterWHE struct {
	WorkCenter        string  `json:"workCenter"`
	OrderCount        int     `json:"orderCount"`
	LoadingHours      float64 `json:"loadingHours"`
	WorkingHours      float64 `json:"workingHours"`
	WHEPercent        float64 `json:"whePercent"`
	PlanningKemasanKg float64 `json:"planningKemasanKg"`
	AktualBeratKg     float64 `json:"aktualBeratKg"`
}

type DashboardSummary struct {
	TotalOrders            int             `json:"totalOrders"`
	ResolvedOrders         int             `json:"resolvedOrders"`
	UnresolvedMasterOrders int             `json:"unresolvedMasterOrders"`
	TotalLoadingHours      float64         `json:"totalLoadingHours"`
	TotalWorkingHours      float64         `json:"totalWorkingHours"`
	AverageWHEPercent      float64         `json:"averageWhePercent"`
	TotalPlanningKemasanKg float64         `json:"totalPlanningKemasanKg"`
	TotalAktualBeratKg     float64         `json:"totalAktualBeratKg"`
	ByWorkCenter           []WorkCenterWHE `json:"byWorkCenter"`
}

type ImportSummary struct {
	RawAXCount          int `json:"rawAxCount"`
	EmployeesCount      int `json:"employeesCount"`
	CycleTimesCount     int `json:"cycleTimesCount"`
	WorkCentersCount    int `json:"workCentersCount"`
	SkippedOrEmptyCount int `json:"skippedOrEmptyCount"`
}

type CreateOrderInput struct {
	RawAXID            *int64   `json:"rawAxId,omitempty"`
	Production         string   `json:"production"`
	ItemNumber         string   `json:"itemNumber"`
	ItemName           string   `json:"itemName"`
	WorkCenter         string   `json:"workCenter"`
	Quantity           float64  `json:"quantity"`
	EmployeeID          string   `json:"employeeId"`
	EmployeeIDs         []string `json:"employeeIds,omitempty"`
	CycleTimeSec        *float64 `json:"cycleTimeSec,omitempty"`
	ManPower            float64  `json:"manPower"`
	ActualEmployeeCount *float64 `json:"actualEmployeeCount,omitempty"`
	WorkHoursPerPerson  *float64 `json:"workHoursPerPerson,omitempty"`
	BeratPerKemasan     *float64 `json:"beratPerKemasan,omitempty"`
	AktualQtyKemasan    *float64 `json:"aktualQtyKemasan"`
	LossKemasan         *float64 `json:"lossKemasan,omitempty"`
}

type UpdateOrderInput struct {
	EmployeeID          *string  `json:"employeeId,omitempty"`
	EmployeeIDs         []string `json:"employeeIds,omitempty"`
	CycleTimeSec        *float64 `json:"cycleTimeSec,omitempty"`
	ManPower            *float64 `json:"manPower,omitempty"`
	ActualEmployeeCount *float64 `json:"actualEmployeeCount,omitempty"`
	WorkHoursPerPerson  *float64 `json:"workHoursPerPerson,omitempty"`
	BeratPerKemasan     *float64 `json:"beratPerKemasan,omitempty"`
	AktualQtyKemasan    *float64 `json:"aktualQtyKemasan,omitempty"`
	LossKemasan         *float64 `json:"lossKemasan,omitempty"`
}

func CalculateMetrics(in MetricInput) CalculatedMetrics {
	hoursPerPerson := in.WorkHoursPerPerson
	if hoursPerPerson <= 0 {
		hoursPerPerson = DefaultWorkHoursPerPerson
	}
	headcount := in.ActualEmployeeCount
	if headcount <= 0 {
		headcount = in.ManPower
	}
	loadingHours := (in.CycleTimeSec * in.ManPower * in.Quantity) / 3600.0
	workingHours := headcount * hoursPerPerson
	whePercent := 0.0
	if workingHours > 0 {
		whePercent = (loadingHours / workingHours) * 100.0
	}
	return CalculatedMetrics{
		LoadingHours:      loadingHours,
		WorkingHours:      workingHours,
		WHEPercent:        whePercent,
		PlanningKemasanKg: in.BeratPerKemasan * in.Quantity,
		AktualBeratKg:     in.BeratPerKemasan * in.AktualQtyKemasan,
		LossPacking:       in.AktualQtyKemasan * in.LossKemasan,
	}
}

func CheckMissingMasters(wc *WorkCenter, ct *MasterCycleTime, emp *Employee) []string {
	var missing []string
	if wc == nil || strings.TrimSpace(wc.WorkCenter) == "" || strings.EqualFold(wc.Status, "non") {
		missing = append(missing, "MISSING_WORK_CENTER")
	}
	if ct == nil || ct.CycleTimeSec <= 0 || ct.MP <= 0 || ct.BeratPerKemasan <= 0 {
		missing = append(missing, "MISSING_MASTER_CYCLETIME")
	}
	if emp == nil || strings.TrimSpace(emp.ID) == "" || strings.TrimSpace(emp.Name) == "" {
		missing = append(missing, "MISSING_EMPLOYEE")
	}
	return missing
}

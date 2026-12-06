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
	ErrInUse             = errors.New("repacking master is in use")
	ErrCycleTimeExists   = errors.New("repacking cycle time already exists")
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
	SourceRow       int        `json:"-"`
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
	ItemName        string    `json:"itemName,omitempty"`
	SourceRow       int       `json:"-"`
	ID              int64     `json:"id"`
	ItemNumber      string    `json:"itemNumber"`
	WorkCenter      string    `json:"workCenter"`
	CycleTimeSec    float64   `json:"cycleTimeSec"`
	MP              float64   `json:"mp"`
	BeratPerKemasan float64   `json:"beratPerKemasan"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type CycleNameAlias struct {
	ItemNumber string
	WorkCenter string
	LegacyName string
}

type RepackingEntry struct {
	ActualWeightKg      *float64  `json:"actualWeightKg,omitempty"`
	ID                  string    `json:"id"`
	RawAXID             *int64    `json:"rawAxId,omitempty"`
	Production          string    `json:"production"`
	ItemNumber          string    `json:"itemNumber"`
	ItemName            string    `json:"itemName"`
	WorkCenter          string    `json:"workCenter"`
	Quantity            float64   `json:"quantity"`
	EmployeeID          string    `json:"employeeId"`
	EmployeeIDs         []string  `json:"employeeIds"`
	EmployeeName        string    `json:"employeeName"`
	CycleTimeSec        float64   `json:"cycleTimeSec"`
	ManPower            float64   `json:"manPower"`
	ActualEmployeeCount float64   `json:"actualEmployeeCount"`
	WorkHoursPerPerson  float64   `json:"workHoursPerPerson"`
	BeratPerKemasan     float64   `json:"beratPerKemasan"`
	AktualQtyKemasan    *float64  `json:"aktualQtyKemasan,omitempty"`
	LossKemasan         *float64  `json:"lossKemasan,omitempty"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type MetricInput struct {
	ActualWeightKg      *float64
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
	OverPlanningKg        float64 `json:"overPlanningKg"`
	EffectiveCycleTimeSec float64 `json:"effectiveCycleTimeSec"`
	LoadingHours          float64 `json:"loadingHours"`
	WorkingHours          float64 `json:"workingHours"`
	WHEPercent            float64 `json:"whePercent"`
	PlanningKemasanKg     float64 `json:"planningKemasanKg"`
	AktualBeratKg         float64 `json:"aktualBeratKg"`
	LossPacking           float64 `json:"lossPacking"`
}

type RepackingOrderView struct {
	ActualWeightKg       *float64           `json:"actualWeightKg,omitempty"`
	RawAXID              *int64             `json:"rawAxId,omitempty"`
	EntryID              *string            `json:"entryId,omitempty"`
	Production           string             `json:"production"`
	ItemNumber           string             `json:"itemNumber"`
	Text                 string             `json:"text"`
	Quantity             float64            `json:"quantity"`
	Status               string             `json:"status"`
	RemainStatus         string             `json:"remainStatus"`
	Pool                 string             `json:"pool"`
	WorkCenter           string             `json:"workCenter"`
	MachineType          string             `json:"machineType,omitempty"`
	ProductionBatch      string             `json:"productionBatch"`
	ScheduleDate         *string            `json:"scheduleDate,omitempty"`
	ModuleID             string             `json:"moduleId"`
	ItemName             string             `json:"itemName"`
	EmployeeID           string             `json:"employeeId"`
	EmployeeIDs          []string           `json:"employeeIds"`
	EmployeeName         string             `json:"employeeName"`
	CycleTimeSec         float64            `json:"cycleTimeSec"`
	ManPower             float64            `json:"manPower"`
	ActualEmployeeCount  float64            `json:"actualEmployeeCount"`
	WorkHoursPerPerson   float64            `json:"workHoursPerPerson"`
	BeratPerKemasan      float64            `json:"beratPerKemasan"`
	AktualQtyKemasan     *float64           `json:"aktualQtyKemasan,omitempty"`
	LossKemasan          *float64           `json:"lossKemasan,omitempty"`
	MissingMasters       []string           `json:"missingMasters"`
	Metrics              *CalculatedMetrics `json:"metrics,omitempty"`
	DailyMetrics         *DailyMetrics      `json:"dailyMetrics,omitempty"`
	ExtendedDailyMetrics *DailyMetrics      `json:"extendedDailyMetrics,omitempty"`
}

type DailyMetrics struct {
	LoadingHours         float64 `json:"loadingHours"`
	WorkingHours         float64 `json:"workingHours"`
	WHEPercent           float64 `json:"whePercent"`
	ActivityLoadingHours float64 `json:"activityLoadingHours"`
}

type WorkCenterWHE struct {
	LossOrders           int     `json:"lossOrders"`
	WorkCenter           string  `json:"workCenter"`
	OrderCount           int     `json:"orderCount"`
	LoadingHours         float64 `json:"loadingHours"`
	ActivityLoadingHours float64 `json:"activityLoadingHours"`
	WorkingHours         float64 `json:"workingHours"`
	WHEPercent           float64 `json:"whePercent"`
	PlanningKemasanKg    float64 `json:"planningKemasanKg"`
	AktualBeratKg        float64 `json:"aktualBeratKg"`
	LossPackingKg        float64 `json:"lossPackingKg"`
	PlanningOrders       int     `json:"planningOrders"`
	ActualOrders         int     `json:"actualOrders"`
}

type DailyPackingMetrics struct {
	Date string `json:"date"`
	DailyMetrics
	PlanningKemasanKg float64 `json:"planningKemasanKg"`
	AktualBeratKg     float64 `json:"aktualBeratKg"`
	LossPackingKg     float64 `json:"lossPackingKg"`
	PlanningOrders    int     `json:"planningOrders"`
	ActualOrders      int     `json:"actualOrders"`
}

type DashboardFilter struct {
	IncludeOptional bool
	From            string
	To              string
	WorkCenter      string
}

func (f DashboardFilter) includesDate(date *string) bool {
	if f.From == "" && f.To == "" {
		return true
	}
	return date != nil && (f.From == "" || *date >= f.From) && (f.To == "" || *date <= f.To)
}

type DashboardSummary struct {
	TotalOverPlanningKg       float64               `json:"totalOverPlanningKg"`
	LossPlanningWeightKg      float64               `json:"lossPlanningWeightKg"`
	LossOrders                int                   `json:"lossOrders"`
	LossActualWeightKg        float64               `json:"lossActualWeightKg"`
	TotalOrders               int                   `json:"totalOrders"`
	ResolvedOrders            int                   `json:"resolvedOrders"`
	UnresolvedMasterOrders    int                   `json:"unresolvedMasterOrders"`
	TotalLoadingHours         float64               `json:"totalLoadingHours"`
	TotalActivityLoadingHours float64               `json:"totalActivityLoadingHours"`
	TotalWorkingHours         float64               `json:"totalWorkingHours"`
	AverageWHEPercent         float64               `json:"averageWhePercent"`
	TotalPlanningKemasanKg    float64               `json:"totalPlanningKemasanKg"`
	TotalAktualBeratKg        float64               `json:"totalAktualBeratKg"`
	ByWorkCenter              []WorkCenterWHE       `json:"byWorkCenter"`
	TotalLossPackingKg        float64               `json:"totalLossPackingKg"`
	PlanningOrders            int                   `json:"planningOrders"`
	Daily                     []DailyPackingMetrics `json:"daily"`
}

type ImportSummary struct {
	RejectedCycleTimes  int `json:"rejectedCycleTimes"`
	RawAXCount          int `json:"rawAxCount"`
	EmployeesCount      int `json:"employeesCount"`
	CycleTimesCount     int `json:"cycleTimesCount"`
	WorkCentersCount    int `json:"workCentersCount"`
	SkippedOrEmptyCount int `json:"skippedOrEmptyCount"`
}

type CreateOrderInput struct {
	ActualWeightKg        *float64 `json:"actualWeightKg,omitempty"`
	ConfirmWeightVariance bool     `json:"confirmWeightVariance,omitempty"`
	RawAXID               *int64   `json:"rawAxId,omitempty"`
	Production            string   `json:"production"`
	ItemNumber            string   `json:"itemNumber"`
	ItemName              string   `json:"itemName"`
	WorkCenter            string   `json:"workCenter"`
	Quantity              float64  `json:"quantity"`
	EmployeeID            string   `json:"employeeId"`
	EmployeeIDs           []string `json:"employeeIds,omitempty"`
	CycleTimeSec          *float64 `json:"cycleTimeSec,omitempty"`
	ManPower              float64  `json:"manPower"`
	ActualEmployeeCount   *float64 `json:"actualEmployeeCount,omitempty"`
	WorkHoursPerPerson    *float64 `json:"workHoursPerPerson,omitempty"`
	BeratPerKemasan       *float64 `json:"beratPerKemasan,omitempty"`
	AktualQtyKemasan      *float64 `json:"aktualQtyKemasan"`
	LossKemasan           *float64 `json:"lossKemasan,omitempty"`
}

type UpdateOrderInput struct {
	ClearActualWeightKg   bool     `json:"clearActualWeightKg,omitempty"`
	ActualWeightKg        *float64 `json:"actualWeightKg,omitempty"`
	ConfirmWeightVariance bool     `json:"confirmWeightVariance,omitempty"`
	ClearAktualQtyKemasan bool     `json:"clearAktualQtyKemasan,omitempty"`
	ClearLossKemasan      bool     `json:"clearLossKemasan,omitempty"`
	EmployeeID            *string  `json:"employeeId,omitempty"`
	EmployeeIDs           []string `json:"employeeIds,omitempty"`
	CycleTimeSec          *float64 `json:"cycleTimeSec,omitempty"`
	ManPower              *float64 `json:"manPower,omitempty"`
	ActualEmployeeCount   *float64 `json:"actualEmployeeCount,omitempty"`
	WorkHoursPerPerson    *float64 `json:"workHoursPerPerson,omitempty"`
	BeratPerKemasan       *float64 `json:"beratPerKemasan,omitempty"`
	AktualQtyKemasan      *float64 `json:"aktualQtyKemasan,omitempty"`
	LossKemasan           *float64 `json:"lossKemasan,omitempty"`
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
	// Each standard cycle packs one unit per standard crew member.
	loadingHours := standardLoadingHours(in.CycleTimeSec, in.ManPower, in.Quantity)
	var effectiveCycle float64
	if headcount > 0 {
		effectiveCycle = in.CycleTimeSec * in.ManPower / headcount
	}
	workingHours := headcount * hoursPerPerson
	whePercent := 0.0
	if workingHours > 0 {
		whePercent = (loadingHours / workingHours) * 100.0
	}
	plannedWeight := in.Quantity * in.BeratPerKemasan
	actualWeight := actualPackingWeight(in.AktualQtyKemasan, in.BeratPerKemasan, in.ActualWeightKg)
	variance := packingQuantityVariance(plannedWeight, actualWeight)
	return CalculatedMetrics{
		OverPlanningKg:        max(-variance, 0),
		EffectiveCycleTimeSec: effectiveCycle,
		LoadingHours:          loadingHours,
		WorkingHours:          workingHours,
		WHEPercent:            whePercent,
		PlanningKemasanKg:     in.BeratPerKemasan * in.Quantity,
		AktualBeratKg:         actualWeight,
		LossPacking:           max(variance, 0),
	}
}

func packingQuantityVariance(planned, actual float64) float64 {
	difference := planned - actual
	if difference > -1e-8 && difference < 1e-8 {
		return 0
	}
	return difference
}

func actualPackingWeight(qty, weightPerPack float64, measured *float64) float64 {
	if measured != nil {
		return *measured
	}
	return qty * weightPerPack
}

func needsWeightConfirmation(planned, actual float64) bool {
	variance := packingQuantityVariance(planned, actual)
	return variance < 0 || (planned > 0 && variance/planned >= 0.10)
}

func standardLoadingHours(cycleTimeSec, mpMinimum, quantity float64) float64 {
	return cycleTimeSec * mpMinimum * quantity / 3600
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

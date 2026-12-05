package engine

import (
	"time"

	"kony-dashboard/apps/api/internal/imports"
)

type ValidationErrorCode string

const (
	ErrUnmapped      ValidationErrorCode = "UNMAPPED"
	ErrMissingCT     ValidationErrorCode = "MISSING CT"
	ErrMissingMP     ValidationErrorCode = "MISSING MP"
	ErrCheckMaster   ValidationErrorCode = "CHECK MASTER"
	ErrCheckOverride ValidationErrorCode = "CHECK OVERRIDE"
	ErrDuplicate     ValidationErrorCode = "DUPLICATE"
	ErrCheckInput    ValidationErrorCode = "CHECK INPUT"
)

type RowValidationIssue struct {
	ProductionOrder string              `json:"productionOrder"`
	ProductionBatch string              `json:"productionBatch"`
	WorkCenter      string              `json:"workCenter"`
	ItemNumber      string              `json:"itemNumber"`
	ScheduleDate    string              `json:"scheduleDate"`
	Field           string              `json:"field"`
	Code            ValidationErrorCode `json:"code"`
	Message         string              `json:"message"`
}

type AxRowInput struct {
	Production      string
	ItemNumber      string
	Text            string
	Quantity        float64
	WorkCenter      string
	ProductionBatch string
	ScheduleDate    time.Time
	ItemName        string
}

type AxRowResult struct {
	Input                 AxRowInput
	MachineType           string
	PairingWorkCenter     string
	PackagingType         string
	PackingCTSec          *float64
	PackingMP             *float64
	PackingLoadingHours   float64
	PrepareCTSec          *float64
	PrepareMP             *float64
	PrepareLoadingHours   float64
	ProductionCTSec       *float64
	ProductionMP          *float64
	ProductionCycle       float64
	ProductionLoadingHrs  float64
	PlanningPouringSak    float64
	PlanningPouringDrum   float64
	PVAPouringHours       float64
	DrumPouringHours      float64
	TotalPouringHours     float64
	SprayCTSec            *float64
	SprayMP               *float64
	SprayLoadingHours     float64
	TotalRecordLoadingHrs float64
	OverrideStatus        string
	Issues                []RowValidationIssue
}

type PeriodValidationStatus string

const (
	PeriodSelectDate   PeriodValidationStatus = "SELECT DATE"
	PeriodInvalidRange PeriodValidationStatus = "INVALID DATE RANGE"
	PeriodNoData       PeriodValidationStatus = "NO DATA"
	PeriodValid        PeriodValidationStatus = "VALID PERIOD"
)

type LoadingBreakdown struct {
	Production    float64 `json:"production"`
	Packing       float64 `json:"packing"`
	Prepare       float64 `json:"prepare"`
	DailyActivity float64 `json:"dailyActivity"`
	Pouring       float64 `json:"pouring"`
	Spray         float64 `json:"spray"`
	Additional    float64 `json:"additional"`
	Supporting    float64 `json:"supporting"`
}

type LoadingDonut struct {
	UtilizedHours    float64 `json:"utilizedHours"`
	RemainingHours   float64 `json:"remainingHours"`
	OverloadHours    float64 `json:"overloadHours"`
	TotalLoading     float64 `json:"totalLoading"`
	AvailableWorking float64 `json:"availableWorking"`
}

type TrendSeriesPoint struct {
	Date               string  `json:"date"`
	PlanningProdIndex  float64 `json:"planningProductivityIndex"`
	ActualProdIndex    float64 `json:"actualProductivityIndex"`
	LossPercent        float64 `json:"lossPercent"`
	TotalLoadingHours  float64 `json:"totalLoadingHours"`
	AvailableHours     float64 `json:"availableHours"`
}

type MachinePerformanceRow struct {
	WorkCenter         string  `json:"workCenter"`
	LoadingHoursMH     float64 `json:"loadingHoursMh"`
	PlanKg             float64 `json:"planKg"`
	ActualKg           float64 `json:"actualKg"`
	LossPercent        float64 `json:"lossPercent"`
	AchievementPercent float64 `json:"achievementPercent"`
}

type DataCompletenessSummary struct {
	ProductionTotal       int                  `json:"productionTotal"`
	ProductionCompleted   int                  `json:"productionCompleted"`
	ProductionPercent     float64              `json:"productionPercent"`
	WorkingDaysTotal      int                  `json:"workingDaysTotal"`
	WorkingDaysCovered    int                  `json:"workingDaysCovered"`
	WorkingHoursPercent   float64              `json:"workingHoursPercent"`
	UnresolvedCount       int                  `json:"unresolvedCount"`
	DashboardDataStatus   string               `json:"dashboardDataStatus"`
	UnresolvedIssues      []RowValidationIssue `json:"unresolvedIssues"`
}

type DashboardPeriodMetrics struct {
	PeriodStatus              PeriodValidationStatus  `json:"periodStatus"`
	StartDate                 string                  `json:"startDate"`
	EndDate                   string                  `json:"endDate"`
	MinAvailableDate          string                  `json:"minAvailableDate"`
	MaxAvailableDate          string                  `json:"maxAvailableDate"`
	WHEPercent                float64                 `json:"whePercent"`
	ProductivityIndexKgPerMH  float64                 `json:"productivityIndexKgPerMh"`
	PlanningProductivityIndex float64                 `json:"planningProductivityIndex"`
	ProductionLossKg          float64                 `json:"productionLossKg"`
	ProductionLossPercent     float64                 `json:"productionLossPercent"`
	PlanningTonnageKg         float64                 `json:"planningTonnageKg"`
	ActualMaterialInputKg     float64                 `json:"actualMaterialInputKg"`
	ActualOutputKg            float64                 `json:"actualOutputKg"`
	ProductionAchievementPct  float64                 `json:"productionAchievementPercent"`
	LoadingBreakdown          LoadingBreakdown        `json:"loadingBreakdown"`
	LoadingDonut              LoadingDonut            `json:"loadingDonut"`
	Trends                    []TrendSeriesPoint      `json:"trends"`
	MachinePerformance        []MachinePerformanceRow `json:"machinePerformance"`
	DataCompleteness          DataCompletenessSummary `json:"dataCompleteness"`
}

type EngineInput struct {
	AxRows              []AxRowInput
	MasterWorkCenters   []imports.MasterWorkCenterRow
	MasterActivities    []imports.MasterActivityRow
	MasterLoadingRules  []imports.MasterLoadingRuleRow
	MasterProcessRules  []imports.MasterProcessRuleRow
	MasterPouring       []imports.MasterPouringRow
	ProductionOverrides []imports.ProductionOverrideRow
	ProductionActuals   []imports.ProductionActualRow
	WorkingHours        []imports.WorkingHoursRow
	DailyActivities     []imports.DailyActivityRow
	AdditionalSchedules []imports.AdditionalScheduleRow
	SecondsPerHour      float64
}

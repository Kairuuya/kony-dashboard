package analytics

import "time"

type Granularity string

const (
	GranularityDay   Granularity = "day"
	GranularityWeek  Granularity = "week"
	GranularityMonth Granularity = "month"
)

type DashboardSummary struct {
	ProductionOrderCount   int64      `json:"productionOrderCount"`
	OpenOrderCount         int64      `json:"openOrderCount"`
	QuantitySum            string     `json:"quantitySum"`
	DistinctItemCount      int64      `json:"distinctItemCount"`
	WorkCenterCount        int64      `json:"workCenterCount"`
	CasefoldVariantGroups  int64      `json:"casefoldVariantGroups"`
	LatestImportBatchID    *string    `json:"latestImportBatchId"`
	LatestImportFilename   *string    `json:"latestImportFilename"`
	LatestAppliedAt        *time.Time `json:"latestAppliedAt"`
	MinScheduleDate        *string    `json:"minScheduleDate"`
	MaxScheduleDate        *string    `json:"maxScheduleDate"`
	ActiveSnapshotID       *string    `json:"activeSnapshotId"`
	ActiveSnapshotState    *string    `json:"activeSnapshotState"`
	ActiveSnapshotFilename *string    `json:"activeSnapshotFilename"`
}

type TrendPoint struct {
	Period          string `json:"period"`
	OrderCount      int64  `json:"orderCount"`
	QuantitySum     string `json:"quantitySum"`
	EndedCount      int64  `json:"endedCount"`
	OpenCount       int64  `json:"openCount"`
	EndedQuantitySum string `json:"endedQuantitySum"`
	OpenQuantitySum string `json:"openQuantitySum"`
}

type CategoryValue struct {
	Label       string `json:"label"`
	IsMissing   bool   `json:"isMissing"`
	OrderCount  int64  `json:"orderCount"`
	QuantitySum string `json:"quantitySum"`
}

type TopItem struct {
	ItemNumber  string `json:"itemNumber"`
	ItemName    string `json:"itemName"`
	OrderCount  int64  `json:"orderCount"`
	QuantitySum string `json:"quantitySum"`
}

type SnapshotComparison struct {
	BaseSummary   DashboardSummary `json:"baseSummary"`
	TargetSummary DashboardSummary `json:"targetSummary"`
	BaseStatus    []CategoryValue  `json:"baseStatus"`
	TargetStatus  []CategoryValue  `json:"targetStatus"`
}

type WorkCenterBacklog struct {
	WorkCenter      string `json:"workCenter"`
	CreatedCount    int64  `json:"createdCount"`
	EstimatedCount  int64  `json:"estimatedCount"`
	ReportedCount   int64  `json:"reportedCount"`
	OtherOpenCount  int64  `json:"otherOpenCount"`
	TotalOpenCount  int64  `json:"totalOpenCount"`
	OpenQuantitySum string `json:"openQuantitySum"`
}

type AgingBucket struct {
	Bucket          string `json:"bucket"`
	CreatedCount    int64  `json:"createdCount"`
	EstimatedCount  int64  `json:"estimatedCount"`
	ReportedCount   int64  `json:"reportedCount"`
	OtherOpenCount  int64  `json:"otherOpenCount"`
	TotalOpenCount  int64  `json:"totalOpenCount"`
	OpenQuantitySum string `json:"openQuantitySum"`
}

type OpenOrderAging struct {
	AsOfDate string        `json:"asOfDate"`
	Data     []AgingBucket `json:"data"`
}

type WorkCenterModuleCell struct {
	WorkCenter  string `json:"workCenter"`
	ModuleID    string `json:"moduleId"`
	IsMissing   bool   `json:"isMissing"`
	OrderCount  int64  `json:"orderCount"`
	QuantitySum string `json:"quantitySum"`
}

type WorkCenterModuleMatrix struct {
	WorkCenters []string               `json:"workCenters"`
	Modules     []string               `json:"modules"`
	Cells       []WorkCenterModuleCell `json:"cells"`
}

type ModuleTrendSeries struct {
	ModuleID  string   `json:"moduleId"`
	IsMissing bool     `json:"isMissing"`
	Data      []string `json:"data"`
}

type ModuleTrend struct {
	Granularity Granularity         `json:"granularity"`
	Periods     []string            `json:"periods"`
	Series      []ModuleTrendSeries `json:"series"`
}

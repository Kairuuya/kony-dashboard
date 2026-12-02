package production

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrOrderNotFound = errors.New("production order not found")

type ProductionOrder struct {
	ProductionCode          string    `json:"productionCode"`
	ItemNumber              string    `json:"itemNumber"`
	TextDescription         string    `json:"textDescription"`
	Quantity                string    `json:"quantity"`
	Status                  string    `json:"status"`
	RemainStatus            *string   `json:"remainStatus"`
	Pool                    string    `json:"pool"`
	WorkCenterRaw           string    `json:"workCenterRaw"`
	WorkCenterKey           string    `json:"workCenterKey"`
	WorkCenterCasefoldKey   string    `json:"workCenterCasefoldKey"`
	EffectiveWorkCenter     string    `json:"effectiveWorkCenter"`
	ProductionBatch         string    `json:"productionBatch"`
	ScheduleDate            string    `json:"scheduleDate"`
	ModuleID                *string   `json:"moduleId"`
	ItemName                string    `json:"itemName"`
	LastSeenImportBatchID   uuid.UUID `json:"lastSeenImportBatchId"`
	PresentInLatestSnapshot bool      `json:"presentInLatestSnapshot"`
	UpdatedAt               time.Time `json:"updatedAt"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"pageSize"`
	TotalItems int64 `json:"totalItems"`
	TotalPages int   `json:"totalPages"`
}

type ProductionOrderPage struct {
	Data []ProductionOrder `json:"data"`
	Meta struct {
		Pagination PaginationMeta `json:"pagination"`
	} `json:"meta"`
}

type OrderHistoryEntry struct {
	ID            uuid.UUID       `json:"id"`
	ImportBatchID uuid.UUID       `json:"importBatchId"`
	Action        string          `json:"action"`
	BeforePayload json.RawMessage `json:"beforePayload"`
	AfterPayload  json.RawMessage `json:"afterPayload"`
	RecordedAt    time.Time       `json:"recordedAt"`
}

type OrderHistoryPage struct {
	Data []OrderHistoryEntry `json:"data"`
	Meta struct {
		Pagination PaginationMeta `json:"pagination"`
	} `json:"meta"`
}

type WorkCenterSummary struct {
	WorkCenterKey string   `json:"workCenterKey"`
	CasefoldKey   string   `json:"casefoldKey"`
	RawVariants   []string `json:"rawVariants"`
	OrderCount    int64    `json:"orderCount"`
	QuantitySum   string   `json:"quantitySum"`
}

type ItemSummary struct {
	ItemNumber  string `json:"itemNumber"`
	ItemName    string `json:"itemName"`
	OrderCount  int64  `json:"orderCount"`
	QuantitySum string `json:"quantitySum"`
}

type BatchSummary struct {
	ProductionBatch string `json:"productionBatch"`
	OrderCount      int64  `json:"orderCount"`
	QuantitySum     string `json:"quantitySum"`
}

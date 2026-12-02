package production

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type SnapshotScope string

const (
	ScopeLatest  SnapshotScope = "latest"
	ScopeMissing SnapshotScope = "missing"
	ScopeAll     SnapshotScope = "all"
)

type ProductionFilters struct {
	SnapshotID    *uuid.UUID
	SnapshotScope SnapshotScope
	From          *time.Time
	To            *time.Time
	Status        *string
	RemainStatus  *string
	WorkCenter    *string
	ModuleID      *string
	Batch         *string
	ItemNumber    *string
	ItemName      *string
	Production    *string
	ActiveOnly    bool
}

type ListOrdersInput struct {
	Filters       ProductionFilters
	Page          int
	PageSize      int
	SortBy        string
	SortDirection string
}

var allowedSortColumns = map[string]string{
	"productionCode": "production_code",
	"itemNumber":     "item_number",
	"quantity":       "quantity",
	"status":         "status",
	"workCenter":     "effective_work_center",
	"scheduleDate":   "schedule_date",
	"moduleId":       "module_id",
	"batch":          "production_batch",
}

func ParseProductionFilters(r *http.Request) (ProductionFilters, error) {
	q := r.URL.Query()
	filters := ProductionFilters{
		SnapshotScope: ScopeLatest,
	}

	if rawSnap := strings.TrimSpace(q.Get("snapshotId")); rawSnap != "" {
		id, err := uuid.Parse(rawSnap)
		if err != nil {
			return ProductionFilters{}, fmt.Errorf("invalid snapshotId UUID")
		}
		filters.SnapshotID = &id
	}

	if rawScope := strings.TrimSpace(q.Get("snapshotScope")); rawScope != "" {
		switch SnapshotScope(rawScope) {
		case ScopeLatest, ScopeMissing, ScopeAll:
			filters.SnapshotScope = SnapshotScope(rawScope)
		default:
			return ProductionFilters{}, fmt.Errorf("invalid snapshotScope %q", rawScope)
		}
	}

	if rawFrom := strings.TrimSpace(q.Get("from")); rawFrom != "" {
		t, err := time.Parse("2006-01-02", rawFrom)
		if err != nil {
			return ProductionFilters{}, fmt.Errorf("invalid from date %q: expected YYYY-MM-DD", rawFrom)
		}
		filters.From = &t
	}

	if rawTo := strings.TrimSpace(q.Get("to")); rawTo != "" {
		t, err := time.Parse("2006-01-02", rawTo)
		if err != nil {
			return ProductionFilters{}, fmt.Errorf("invalid to date %q: expected YYYY-MM-DD", rawTo)
		}
		filters.To = &t
	}

	if filters.From != nil && filters.To != nil && filters.From.After(*filters.To) {
		return ProductionFilters{}, fmt.Errorf("from date cannot be after to date")
	}

	filters.Status = optionalTrimmed(q.Get("status"))
	filters.RemainStatus = optionalTrimmed(q.Get("remainStatus"))
	filters.WorkCenter = optionalTrimmed(q.Get("workCenter"))
	filters.ModuleID = optionalTrimmed(q.Get("moduleId"))
	filters.Batch = optionalTrimmed(q.Get("batch"))
	filters.ItemNumber = optionalTrimmed(q.Get("itemNumber"))
	filters.ItemName = optionalTrimmed(q.Get("itemName"))
	filters.Production = optionalTrimmed(q.Get("production"))
	filters.ActiveOnly = strings.EqualFold(strings.TrimSpace(q.Get("activeOnly")), "true")

	return filters, nil
}

func ParseListOrdersInput(r *http.Request) (ListOrdersInput, error) {
	filters, err := ParseProductionFilters(r)
	if err != nil {
		return ListOrdersInput{}, err
	}

	q := r.URL.Query()
	page := 1
	if raw := strings.TrimSpace(q.Get("page")); raw != "" {
		p, err := strconv.Atoi(raw)
		if err != nil || p < 1 {
			return ListOrdersInput{}, fmt.Errorf("invalid page %q", raw)
		}
		page = p
	}

	pageSize := 25
	if raw := strings.TrimSpace(q.Get("pageSize")); raw != "" {
		ps, err := strconv.Atoi(raw)
		if err != nil || ps < 1 {
			return ListOrdersInput{}, fmt.Errorf("invalid pageSize %q", raw)
		}
		if ps > 100 {
			ps = 100
		}
		pageSize = ps
	}

	sortBy := "scheduleDate"
	if raw := strings.TrimSpace(q.Get("sortBy")); raw != "" {
		if _, ok := allowedSortColumns[raw]; !ok {
			return ListOrdersInput{}, fmt.Errorf("unsupported sortBy column %q", raw)
		}
		sortBy = raw
	}

	sortDir := "DESC"
	if raw := strings.TrimSpace(q.Get("sortDir")); raw != "" {
		switch strings.ToUpper(raw) {
		case "ASC":
			sortDir = "ASC"
		case "DESC":
			sortDir = "DESC"
		default:
			return ListOrdersInput{}, fmt.Errorf("invalid sortDir %q", raw)
		}
	}

	return ListOrdersInput{
		Filters:       filters,
		Page:          page,
		PageSize:      pageSize,
		SortBy:        sortBy,
		SortDirection: sortDir,
	}, nil
}

func SQLSortColumn(sortBy string) string {
	if col, ok := allowedSortColumns[sortBy]; ok {
		return col
	}
	return "schedule_date"
}

func optionalTrimmed(raw string) *string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

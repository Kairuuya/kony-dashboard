package production

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseProductionFilters(t *testing.T) {
	// Valid filters
	req := httptest.NewRequest(http.MethodGet, "/api/v1/production-orders?from=2026-01-01&to=2026-05-30&workCenter=Kony-41&activeOnly=true&page=2&pageSize=250&sortBy=quantity&sortDir=asc", nil)
	input, err := ParseListOrdersInput(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if input.Page != 2 || input.PageSize != 100 {
		t.Fatalf("expected page=2 and capped pageSize=100, got page=%d pageSize=%d", input.Page, input.PageSize)
	}
	if !input.Filters.ActiveOnly || *input.Filters.WorkCenter != "Kony-41" {
		t.Fatalf("unexpected parsed filters: %+v", input.Filters)
	}
	if input.SortBy != "quantity" || input.SortDirection != "ASC" {
		t.Fatalf("unexpected sort: %s %s", input.SortBy, input.SortDirection)
	}

	// from > to rejected
	reqBadRange := httptest.NewRequest(http.MethodGet, "/api/v1/production-orders?from=2026-05-30&to=2026-01-01", nil)
	if _, err := ParseListOrdersInput(reqBadRange); err == nil {
		t.Fatal("expected error when from > to")
	}

	// unknown sort column rejected
	reqBadSort := httptest.NewRequest(http.MethodGet, "/api/v1/production-orders?sortBy=drop_table", nil)
	if _, err := ParseListOrdersInput(reqBadSort); err == nil {
		t.Fatal("expected error for unknown sortBy column")
	}
}

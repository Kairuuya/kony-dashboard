package reports

import (
	"context"
	"errors"
	"testing"

	"github.com/xuri/excelize/v2"
	"kony-dashboard/apps/api/internal/production"
)

type fakeProdRepo struct {
	orders []production.ProductionOrder
	total  int64
}

func (f fakeProdRepo) ListProductionOrders(_ context.Context, input production.ListOrdersInput) (production.ProductionOrderPage, error) {
	var out production.ProductionOrderPage
	out.Data = f.orders
	if f.total > 0 {
		out.Meta.Pagination.TotalItems = f.total
	} else {
		out.Meta.Pagination.TotalItems = int64(len(f.orders))
	}
	out.Meta.Pagination.TotalPages = 1
	out.Meta.Pagination.Page = input.Page
	out.Meta.Pagination.PageSize = input.PageSize
	return out, nil
}
func (fakeProdRepo) GetProductionOrder(_ context.Context, _ string) (production.ProductionOrder, error) {
	return production.ProductionOrder{}, nil
}
func (fakeProdRepo) GetProductionOrderHistory(_ context.Context, _ string, _, _ int) (production.OrderHistoryPage, error) {
	return production.OrderHistoryPage{}, nil
}
func (fakeProdRepo) ListWorkCenters(_ context.Context, _ production.ProductionFilters) ([]production.WorkCenterSummary, error) {
	return nil, nil
}
func (fakeProdRepo) ListItems(_ context.Context, _ production.ProductionFilters, _, _ int) ([]production.ItemSummary, production.PaginationMeta, error) {
	return nil, production.PaginationMeta{}, nil
}
func (fakeProdRepo) ListBatches(_ context.Context, _ production.ProductionFilters) ([]production.BatchSummary, error) {
	return nil, nil
}

func TestBuildProductionWorkbook_ReconciliationAndLimit(t *testing.T) {
	svc := NewService(fakeProdRepo{
		orders: []production.ProductionOrder{
			{
				ProductionCode:  "001234",
				ItemNumber:      "000998",
				TextDescription: "Primer Gray",
				Quantity:        "500.000",
				Status:          "Estimated",
				Pool:            "Kony",
				WorkCenterRaw:   "Kony-41",
				ProductionBatch: "1",
				ScheduleDate:    "2026-05-30",
				ItemName:        "Primer Base",
			},
		},
	}, 100)

	rc, filename, err := svc.BuildProductionWorkbook(context.Background(), production.ProductionFilters{SnapshotScope: production.ScopeLatest})
	if err != nil {
		t.Fatalf("BuildProductionWorkbook failed: %v", err)
	}
	defer func() { _ = rc.Close() }()

	if filename == "" {
		t.Fatal("expected generated filename")
	}

	xf, err := excelize.OpenReader(rc)
	if err != nil {
		t.Fatalf("open exported xlsx: %v", err)
	}
	defer func() { _ = xf.Close() }()

	rows, err := xf.GetRows("Sheet1")
	if err != nil || len(rows) != 2 {
		t.Fatalf("expected 2 rows (header + 1 data row), got %d err=%v", len(rows), err)
	}
	if rows[1][0] != "001234" || rows[1][1] != "000998" {
		t.Fatalf("expected leading zeros preserved in report: %+v", rows[1])
	}

	// Row limit enforced cleanly
	limitedSvc := NewService(fakeProdRepo{total: 500}, 100)
	if _, _, err := limitedSvc.BuildProductionWorkbook(context.Background(), production.ProductionFilters{}); !errors.Is(err, ErrRowLimitExceeded) {
		t.Fatalf("expected ErrRowLimitExceeded, got %v", err)
	}
}

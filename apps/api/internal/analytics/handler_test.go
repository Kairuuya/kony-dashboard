package analytics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/analytics/engine"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
	"kony-dashboard/apps/api/internal/production"
)

type fakeAnalyticsRepo struct{}

func (fakeAnalyticsRepo) GetDashboardSummary(_ context.Context, _ production.ProductionFilters) (DashboardSummary, error) {
	return DashboardSummary{ProductionOrderCount: 16377, OpenOrderCount: 80, QuantitySum: "500000.000"}, nil
}
func (fakeAnalyticsRepo) GetProductionTrend(_ context.Context, _ production.ProductionFilters, _ Granularity) ([]TrendPoint, error) {
	return []TrendPoint{}, nil
}
func (fakeAnalyticsRepo) GetStatusDistribution(_ context.Context, _ production.ProductionFilters) ([]CategoryValue, error) {
	return []CategoryValue{}, nil
}
func (fakeAnalyticsRepo) GetQuantityByWorkCenter(_ context.Context, _ production.ProductionFilters, _ int) ([]CategoryValue, error) {
	return []CategoryValue{}, nil
}
func (fakeAnalyticsRepo) GetQuantityByModule(_ context.Context, _ production.ProductionFilters) ([]CategoryValue, error) {
	return []CategoryValue{{Label: "(missing)", IsMissing: true, OrderCount: 14, QuantitySum: "100.000"}}, nil
}
func (fakeAnalyticsRepo) GetTopItems(_ context.Context, _ production.ProductionFilters, _ int) ([]TopItem, error) {
	return []TopItem{}, nil
}
func (fakeAnalyticsRepo) GetBatchDistribution(_ context.Context, _ production.ProductionFilters) ([]CategoryValue, error) {
	return []CategoryValue{}, nil
}
func (fakeAnalyticsRepo) CompareSnapshots(_ context.Context, _, _ uuid.UUID, _ production.ProductionFilters) (SnapshotComparison, error) {
	return SnapshotComparison{}, nil
}
func (fakeAnalyticsRepo) GetOpenBacklogByWorkCenter(_ context.Context, _ production.ProductionFilters, _ int) ([]WorkCenterBacklog, error) {
	return []WorkCenterBacklog{{WorkCenter: "SBA-79", CreatedCount: 5, EstimatedCount: 21, TotalOpenCount: 26, OpenQuantitySum: "126.000"}}, nil
}
func (fakeAnalyticsRepo) GetOpenOrderAging(_ context.Context, _ production.ProductionFilters) (OpenOrderAging, error) {
	return OpenOrderAging{AsOfDate: "2026-05-30", Data: []AgingBucket{{Bucket: "0-7d", ReportedCount: 15, TotalOpenCount: 15, OpenQuantitySum: "7189.000"}}}, nil
}
func (fakeAnalyticsRepo) GetWorkCenterModuleMatrix(_ context.Context, _ production.ProductionFilters, _ int) (WorkCenterModuleMatrix, error) {
	return WorkCenterModuleMatrix{WorkCenters: []string{"Kony-92"}, Modules: []string{"KONY"}, Cells: []WorkCenterModuleCell{{WorkCenter: "Kony-92", ModuleID: "KONY", OrderCount: 10, QuantitySum: "500.000"}}}, nil
}
func (fakeAnalyticsRepo) GetModuleTrend(_ context.Context, _ production.ProductionFilters, g Granularity) (ModuleTrend, error) {
	return ModuleTrend{Granularity: g, Periods: []string{"2026-05"}, Series: []ModuleTrendSeries{{ModuleID: "KONY", Data: []string{"100.000"}}}}, nil
}
func (fakeAnalyticsRepo) GetAxDashboard(_ context.Context, _ *uuid.UUID, startDate, endDate string) (engine.DashboardPeriodMetrics, error) {
	return engine.DashboardPeriodMetrics{PeriodStatus: engine.PeriodValid, StartDate: startDate, EndDate: endDate}, nil
}

func TestAnalyticsHandler_AuthAndGranularity(t *testing.T) {
	h := NewHandler(fakeAnalyticsRepo{})
	var authed bool
	srv := httpserver.NewServer(httpserver.Dependencies{
		RegisterV1: func(r chi.Router) {
			r.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					if authed {
						req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: uuid.New(), Role: auth.RoleViewer}))
					}
					next.ServeHTTP(w, req)
				})
			})
			h.RegisterRoutes(r)
		},
	})

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/summary", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	authed = true
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/summary", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/analytics/production-trend?granularity=hour", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid granularity, got %d", rec.Code)
	}

	for _, path := range []string{
		"/api/v1/analytics/open-backlog-by-work-center",
		"/api/v1/analytics/open-order-aging",
		"/api/v1/analytics/work-center-module-matrix",
		"/api/v1/analytics/module-trend?granularity=month",
	} {
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d", path, rec.Code)
		}
	}
}

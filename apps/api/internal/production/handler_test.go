package production

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
)

type fakeRepo struct{}

func (fakeRepo) ListProductionOrders(_ context.Context, input ListOrdersInput) (ProductionOrderPage, error) {
	var out ProductionOrderPage
	out.Data = []ProductionOrder{{ProductionCode: "001234", Quantity: "500.000", Status: "Estimated"}}
	out.Meta.Pagination = buildPaginationMeta(input.Page, input.PageSize, 1)
	return out, nil
}
func (fakeRepo) GetProductionOrder(_ context.Context, code string) (ProductionOrder, error) {
	if code == "missing" {
		return ProductionOrder{}, ErrOrderNotFound
	}
	return ProductionOrder{ProductionCode: code}, nil
}
func (fakeRepo) GetProductionOrderHistory(_ context.Context, _ string, page, pageSize int) (OrderHistoryPage, error) {
	var out OrderHistoryPage
	out.Data = []OrderHistoryEntry{}
	out.Meta.Pagination = buildPaginationMeta(page, pageSize, 0)
	return out, nil
}
func (fakeRepo) ListWorkCenters(_ context.Context, _ ProductionFilters) ([]WorkCenterSummary, error) {
	return []WorkCenterSummary{}, nil
}
func (fakeRepo) ListItems(_ context.Context, _ ProductionFilters, page, pageSize int) ([]ItemSummary, PaginationMeta, error) {
	return []ItemSummary{}, buildPaginationMeta(page, pageSize, 0), nil
}
func (fakeRepo) ListBatches(_ context.Context, _ ProductionFilters) ([]BatchSummary, error) {
	return []BatchSummary{}, nil
}

func TestHandler_AuthAndInvalidFilterErrors(t *testing.T) {
	h := NewHandler(fakeRepo{})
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

	// Unauthenticated -> 401
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/production-orders", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Viewer -> 200
	authed = true
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/production-orders", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for viewer, got %d", rec.Code)
	}

	// Not found order -> 404
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/production-orders/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}

	// Invalid filter -> 400
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/production-orders?sortBy=bad", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

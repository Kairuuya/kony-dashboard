package production

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(authed chi.Router) {
		authed.Use(auth.RequireAuth())
		authed.Get("/production-orders", h.ListOrders)
		authed.Get("/production-orders/{productionCode}", h.GetOrder)
		authed.Get("/production-orders/{productionCode}/history", h.GetOrderHistory)
		authed.Get("/work-centers", h.ListWorkCenters)
		authed.Get("/items", h.ListItems)
		authed.Get("/batches", h.ListBatches)
	})
}

func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	input, err := ParseListOrdersInput(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	page, err := h.repo.ListProductionOrders(r.Context(), input)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to query production orders", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "productionCode")
	order, err := h.repo.GetProductionOrder(r.Context(), code)
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			httpserver.WriteError(w, http.StatusNotFound, "not_found", "production order not found", nil)
			return
		}
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load production order", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]ProductionOrder{"order": order})
}

func (h *Handler) GetOrderHistory(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "productionCode")
	page, pageSize := 1, 25
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(r.URL.Query().Get("pageSize")); err == nil && ps > 0 {
		if ps > 100 {
			ps = 100
		}
		pageSize = ps
	}
	history, err := h.repo.GetProductionOrderHistory(r.Context(), code, page, pageSize)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load order history", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, history)
}

func (h *Handler) ListWorkCenters(w http.ResponseWriter, r *http.Request) {
	filters, err := ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	items, err := h.repo.ListWorkCenters(r.Context(), filters)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to list work centers", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) {
	filters, err := ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	page, pageSize := 1, 25
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(r.URL.Query().Get("pageSize")); err == nil && ps > 0 && ps <= 100 {
		pageSize = ps
	}
	items, meta, err := h.repo.ListItems(r.Context(), filters, page, pageSize)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to list items", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"data": items,
		"meta": map[string]PaginationMeta{"pagination": meta},
	})
}

func (h *Handler) ListBatches(w http.ResponseWriter, r *http.Request) {
	filters, err := ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	items, err := h.repo.ListBatches(r.Context(), filters)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to list batches", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

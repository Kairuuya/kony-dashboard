package analytics

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
	"kony-dashboard/apps/api/internal/production"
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
		authed.Get("/dashboard/summary", h.Summary)
		authed.Get("/analytics/production-trend", h.Trend)
		authed.Get("/analytics/status-distribution", h.StatusDistribution)
		authed.Get("/analytics/quantity-by-work-center", h.WorkCenters)
		authed.Get("/analytics/quantity-by-module", h.Modules)
		authed.Get("/analytics/top-items", h.TopItems)
		authed.Get("/analytics/batch-distribution", h.Batches)
		authed.Get("/analytics/snapshot-compare", h.Compare)
		authed.Get("/analytics/open-backlog-by-work-center", h.OpenBacklogByWorkCenter)
		authed.Get("/analytics/open-order-aging", h.OpenOrderAging)
		authed.Get("/analytics/work-center-module-matrix", h.WorkCenterModuleMatrix)
		authed.Get("/analytics/module-trend", h.ModuleTrend)
		authed.Get("/analytics/ax-dashboard", h.AxDashboard)
	})
}

func (h *Handler) AxDashboard(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("startDate")
	endDate := r.URL.Query().Get("endDate")
	var snapPtr *uuid.UUID
	if rawSnap := r.URL.Query().Get("snapshotId"); rawSnap != "" {
		parsed, err := uuid.Parse(rawSnap)
		if err != nil {
			httpserver.WriteError(w, http.StatusBadRequest, "invalid_snapshot_id", "snapshotId must be a valid UUID", nil)
			return
		}
		snapPtr = &parsed
	}
	res, err := h.repo.GetAxDashboard(r.Context(), snapPtr, startDate, endDate)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to compute ax dashboard", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	res, err := h.repo.GetDashboardSummary(r.Context(), filters)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load dashboard summary", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) Trend(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	granularity := Granularity(r.URL.Query().Get("granularity"))
	switch granularity {
	case "", GranularityDay:
		granularity = GranularityDay
	case GranularityWeek, GranularityMonth:
	default:
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_granularity", "granularity must be day, week, or month", nil)
		return
	}

	points, err := h.repo.GetProductionTrend(r.Context(), filters, granularity)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load production trend", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": points, "granularity": granularity})
}

func (h *Handler) StatusDistribution(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	data, err := h.repo.GetStatusDistribution(r.Context(), filters)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load status distribution", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (h *Handler) WorkCenters(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	limit := parseCapLimit(r, 12, 20)
	data, err := h.repo.GetQuantityByWorkCenter(r.Context(), filters, limit)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load work center distribution", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (h *Handler) Modules(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	data, err := h.repo.GetQuantityByModule(r.Context(), filters)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load module distribution", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (h *Handler) TopItems(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	limit := parseCapLimit(r, 10, 20)
	data, err := h.repo.GetTopItems(r.Context(), filters, limit)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load top items", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (h *Handler) Batches(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	data, err := h.repo.GetBatchDistribution(r.Context(), filters)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load batch distribution", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (h *Handler) Compare(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	baseID, err := uuid.Parse(r.URL.Query().Get("baseSnapshotId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_snapshot_id", "baseSnapshotId must be a valid UUID", nil)
		return
	}
	targetID, err := uuid.Parse(r.URL.Query().Get("targetSnapshotId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_snapshot_id", "targetSnapshotId must be a valid UUID", nil)
		return
	}
	comp, err := h.repo.CompareSnapshots(r.Context(), baseID, targetID, filters)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to compare snapshots", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, comp)
}

func parseCapLimit(r *http.Request, defaultLimit, maxLimit int) int {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return defaultLimit
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 {
		return defaultLimit
	}
	if v > maxLimit {
		return maxLimit
	}
	return v
}

func (h *Handler) OpenBacklogByWorkCenter(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	limit := parseCapLimit(r, 12, 20)
	data, err := h.repo.GetOpenBacklogByWorkCenter(r.Context(), filters, limit)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load open backlog by work center", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (h *Handler) OpenOrderAging(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	data, err := h.repo.GetOpenOrderAging(r.Context(), filters)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load open order aging", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, data)
}

func (h *Handler) WorkCenterModuleMatrix(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	limit := parseCapLimit(r, 12, 20)
	data, err := h.repo.GetWorkCenterModuleMatrix(r.Context(), filters, limit)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load work center module matrix", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, data)
}

func (h *Handler) ModuleTrend(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}
	granularity := Granularity(r.URL.Query().Get("granularity"))
	switch granularity {
	case "", GranularityMonth:
		if granularity == "" {
			granularity = GranularityMonth
		}
	case GranularityDay, GranularityWeek:
	default:
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_granularity", "granularity must be day, week, or month", nil)
		return
	}
	data, err := h.repo.GetModuleTrend(r.Context(), filters, granularity)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load module trend", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, data)
}

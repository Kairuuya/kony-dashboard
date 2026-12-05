package repacking

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
)

const DefaultMaxUploadBytes = 25 << 20 // 25 MiB

type Handler struct {
	repo           Repository
	maxUploadBytes int64
}

func NewHandler(repo Repository) *Handler {
	return &Handler{
		repo:           repo,
		maxUploadBytes: DefaultMaxUploadBytes,
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(authed chi.Router) {
		authed.Use(auth.RequireAuth())
		authed.Get("/repacking/dashboard", h.Dashboard)
		authed.Get("/repacking/orders", h.ListOrders)
		authed.Get("/repacking/masters/employees", h.ListEmployees)
		authed.Get("/repacking/masters/work-centers", h.ListWorkCenters)
		authed.Get("/repacking/masters/cycle-times", h.ListCycleTimes)
	})

	r.Group(func(managers chi.Router) {
		managers.Use(auth.RequireRole(auth.RoleAdmin, auth.RoleProductionManager))
		managers.Post("/repacking/import", h.Import)
		managers.Post("/repacking/orders", h.CreateOrder)
		managers.Patch("/repacking/orders/{id}", h.UpdateOrder)
		managers.Post("/repacking/masters/employees", h.UpsertEmployee)
		managers.Post("/repacking/masters/work-centers", h.UpsertWorkCenter)
		managers.Post("/repacking/masters/cycle-times", h.UpsertCycleTime)
	})
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	summary, err := h.repo.GetDashboard(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to compute repacking dashboard", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, summary)
}

func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListOrders(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to list repacking orders", nil)
		return
	}
	if items == nil {
		items = []RepackingOrderView{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}
	var body CreateOrderInput
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid JSON request body", nil)
		return
	}
	created, err := h.repo.CreateOrder(r.Context(), principal.UserID, body)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}
	id := chi.URLParam(r, "id")
	var body UpdateOrderInput
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid JSON request body", nil)
		return
	}
	updated, err := h.repo.UpdateOrder(r.Context(), principal.UserID, id, body)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes)
	if err := r.ParseMultipartForm(h.maxUploadBytes); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_multipart", "failed to parse multipart upload", nil)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "missing_file", "file field is required", nil)
		return
	}
	defer func() { _ = file.Close() }()

	parsed, err := ParseWorkbook(file, header.Filename)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	summary, err := h.repo.ImportWorkbook(r.Context(), parsed)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, summary)
}

func (h *Handler) ListEmployees(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListEmployees(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load employees", nil)
		return
	}
	if items == nil {
		items = []Employee{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) UpsertEmployee(w http.ResponseWriter, r *http.Request) {
	var body Employee
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body", nil)
		return
	}
	saved, err := h.repo.UpsertEmployee(r.Context(), body)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, saved)
}

func (h *Handler) ListWorkCenters(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListWorkCenters(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load work centers", nil)
		return
	}
	if items == nil {
		items = []WorkCenter{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) UpsertWorkCenter(w http.ResponseWriter, r *http.Request) {
	var body WorkCenter
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body", nil)
		return
	}
	saved, err := h.repo.UpsertWorkCenter(r.Context(), body)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, saved)
}

func (h *Handler) ListCycleTimes(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListCycleTimes(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load cycle times", nil)
		return
	}
	if items == nil {
		items = []MasterCycleTime{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) UpsertCycleTime(w http.ResponseWriter, r *http.Request) {
	var body MasterCycleTime
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body", nil)
		return
	}
	saved, err := h.repo.UpsertCycleTime(r.Context(), body)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, saved)
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrMissingMasterData):
		httpserver.WriteError(w, http.StatusUnprocessableEntity, "missing_master_data", err.Error(), nil)
	case errors.Is(err, ErrInvalidInput):
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_input", err.Error(), nil)
	case errors.Is(err, ErrNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "not_found", err.Error(), nil)
	default:
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil)
	}
}

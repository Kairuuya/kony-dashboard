package repacking

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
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
		authed.Get("/repacking/activities", h.ListActivityLogs)
		authed.Get("/repacking/activities/standards", h.ListActivityStandards)
		authed.Get("/repacking/orders", h.ListOrders)
		authed.Get("/repacking/masters/employees", h.ListEmployees)
		authed.Get("/repacking/masters/work-centers", h.ListWorkCenters)
		authed.Get("/repacking/masters/cycle-times", h.ListCycleTimes)
	})

	r.Group(func(managers chi.Router) {
		managers.Use(auth.RequireRole(auth.RoleAdmin, auth.RoleProductionManager))
		managers.Post("/repacking/import", h.Import)
		managers.Post("/repacking/activities", h.SaveActivityLog)
		managers.Delete("/repacking/activities/{id}", deleteNumericMaster(h.repo.DeleteActivityLog))
		managers.Post("/repacking/activities/standards", h.SaveActivityStandard)
		managers.Delete("/repacking/activities/standards/{id}", deleteNumericMaster(h.repo.DeleteActivityStandard))
		managers.Post("/repacking/import/preview", h.PreviewImport)
		managers.Post("/repacking/import/preview/alias", h.ConfirmImportAlias)
		managers.Post("/repacking/orders", h.CreateOrder)
		managers.Patch("/repacking/orders/{id}", h.UpdateOrder)
		managers.Delete("/repacking/orders/{id}", h.DeleteOrder)
		managers.Delete("/repacking/source-orders/{id}", h.RemoveSourceOrder)
		managers.Post("/repacking/masters/employees", h.UpsertEmployee)
		managers.Delete("/repacking/masters/employees/{id}", h.DeleteEmployee)
		managers.Post("/repacking/masters/work-centers", h.UpsertWorkCenter)
		managers.Delete("/repacking/masters/work-centers/{id}", deleteNumericMaster(h.repo.DeleteWorkCenter))
		managers.Post("/repacking/masters/cycle-times", h.UpsertCycleTime)
		managers.Delete("/repacking/masters/cycle-times/{id}", deleteNumericMaster(h.repo.DeleteCycleTime))
	})
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := DashboardFilter{IncludeOptional: query.Get("includeOptional") == "true", From: query.Get("from"), To: query.Get("to"), WorkCenter: query.Get("workCenter")}
	if !validDashboardDate(filter.From) || !validDashboardDate(filter.To) ||
		filter.From != "" && filter.To != "" && filter.From > filter.To {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_date_range", "Rentang tanggal tidak valid. Gunakan YYYY-MM-DD dan pastikan tanggal awal tidak melewati tanggal akhir.", nil)
		return
	}
	summary, err := h.repo.GetDashboard(r.Context(), filter)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to compute repacking dashboard", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, summary)
}

func validDashboardDate(value string) bool {
	if value == "" {
		return true
	}
	date, err := time.Parse(time.DateOnly, value)
	return err == nil && date.Year() > 0 && date.Format(time.DateOnly) == value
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
	parsed := h.readWorkbook(w, r)
	if parsed == nil {
		return
	}
	summary, err := h.repo.ImportWorkbook(r.Context(), parsed)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, summary)
}

func (h *Handler) PreviewImport(w http.ResponseWriter, r *http.Request) {
	parsed := h.readWorkbook(w, r)
	if parsed == nil {
		return
	}
	preview, err := h.buildPreview(r.Context(), parsed)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "preview_failed", "failed to load preview masters", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, preview)
}

func (h *Handler) ConfirmImportAlias(w http.ResponseWriter, r *http.Request) {
	parsed := h.readWorkbook(w, r)
	if parsed == nil {
		return
	}
	alias := CycleNameAlias{
		ItemNumber: r.FormValue("itemNumber"),
		WorkCenter: r.FormValue("workCenter"),
		LegacyName: r.FormValue("legacyName"),
	}
	sourceWorkCenter := r.FormValue("sourceWorkCenter")
	preview, err := h.buildPreview(r.Context(), parsed)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "preview_failed", "failed to load preview masters", nil)
		return
	}
	for _, issue := range preview.Issues {
		if issue.Code != "MISSING_MASTER_CYCLETIME" || issue.ItemNumber != alias.ItemNumber || issue.WorkCenter != alias.WorkCenter {
			continue
		}
		if sourceWorkCenter != "" {
			for _, standard := range issue.OtherCenterStandards {
				if standard.WorkCenter != sourceWorkCenter || standard.LegacyName != alias.LegacyName {
					continue
				}
				_, err := h.repo.CreateCycleTime(r.Context(), MasterCycleTime{
					ItemNumber: issue.ItemNumber, WorkCenter: issue.WorkCenter,
					CycleTimeSec: standard.CycleTime, MP: standard.MP, BeratPerKemasan: standard.Weight,
				})
				if err != nil {
					writeDomainError(w, err)
					return
				}
				h.refreshImportPreview(w, r, parsed)
				return
			}
			continue
		}
		for _, suggestion := range issue.Suggestions {
			if suggestion.LegacyName == alias.LegacyName {
				if err := h.repo.SaveCycleNameAlias(r.Context(), alias); err != nil {
					writeDomainError(w, err)
					return
				}
				h.refreshImportPreview(w, r, parsed)
				return
			}
		}
	}
	httpserver.WriteError(w, http.StatusConflict, "alias_suggestion_changed", "Saran sudah berubah. Muat ulang preview workbook.", nil)
}

func (h *Handler) refreshImportPreview(w http.ResponseWriter, r *http.Request, parsed *ParsedWorkbook) {
	preview, err := h.buildPreview(r.Context(), parsed)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "preview_failed", "Pilihan standar tersimpan. Muat ulang preview untuk melihat hasilnya.", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, preview)
}

func (h *Handler) buildPreview(ctx context.Context, parsed *ParsedWorkbook) (ImportPreview, error) {
	centers, err := h.repo.ListWorkCenters(ctx)
	if err != nil {
		return ImportPreview{}, err
	}
	cycleTimes, err := h.repo.ListCycleTimes(ctx)
	if err != nil {
		return ImportPreview{}, err
	}
	aliases, err := h.repo.ListCycleNameAliases(ctx)
	if err != nil {
		return ImportPreview{}, err
	}
	return BuildImportPreview(parsed, centers, cycleTimes, aliases), nil
}

func (h *Handler) readWorkbook(w http.ResponseWriter, r *http.Request) *ParsedWorkbook {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes)
	if err := r.ParseMultipartForm(h.maxUploadBytes); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_multipart", "failed to parse multipart upload", nil)
		return nil
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	file, header, err := r.FormFile("file")
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "missing_file", "file field is required", nil)
		return nil
	}
	defer func() { _ = file.Close() }()

	parsed, err := ParseWorkbook(file, header.Filename)
	if err != nil {
		writeDomainError(w, err)
		return nil
	}
	if rawChoices := r.FormValue("cycleReviewChoices"); rawChoices != "" {
		var choices cycleReviewChoices
		if err := json.Unmarshal([]byte(rawChoices), &choices); err != nil {
			httpserver.WriteError(w, http.StatusBadRequest, "invalid_cycle_choices", "Pilihan review cycle time tidak valid.", nil)
			return nil
		}
		parsed.CycleTimes, err = applyCycleReviewChoices(parsed.CycleTimes, choices)
		if err != nil {
			writeDomainError(w, err)
			return nil
		}
	}
	return parsed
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
	case errors.Is(err, ErrCycleTimeExists):
		httpserver.WriteError(w, http.StatusConflict, "cycle_time_exists", "Standar mesin tujuan sudah tersedia. Muat ulang preview workbook.", nil)
	case errors.Is(err, ErrInUse):
		httpserver.WriteError(w, http.StatusConflict, "master_in_use", err.Error(), nil)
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

func (h *Handler) RemoveSourceOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeDomainError(w, ErrInvalidInput)
		return
	}
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}
	writeDeleteResult(w, h.repo.RemoveSourceOrder(r.Context(), id, principal.UserID))
}

func (h *Handler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, ErrInvalidInput)
		return
	}
	writeDeleteResult(w, h.repo.DeleteOrder(r.Context(), id))
}

func (h *Handler) DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	writeDeleteResult(w, h.repo.DeleteEmployee(r.Context(), chi.URLParam(r, "id")))
}

func deleteNumericMaster(remove func(context.Context, int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil || id <= 0 {
			writeDomainError(w, ErrInvalidInput)
			return
		}
		writeDeleteResult(w, remove(r.Context(), id))
	}
}

func writeDeleteResult(w http.ResponseWriter, err error) {
	if err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

package imports

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
)

type Handler struct {
	service        Service
	maxUploadBytes int64
}

func NewHandler(svc Service, maxUploadBytes int64) *Handler {
	if maxUploadBytes <= 0 {
		maxUploadBytes = DefaultMaxUploadBytes
	}
	return &Handler{service: svc, maxUploadBytes: maxUploadBytes}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	// Read endpoints for import history/preview (all authenticated roles)
	r.Group(func(authed chi.Router) {
		authed.Use(auth.RequireAuth())
		authed.Get("/imports", h.List)
		authed.Get("/imports/{importId}", h.Get)
		authed.Get("/imports/{importId}/preview", h.Preview)
	})

	// Mutating & raw S3 download endpoints (admin and production_manager only)
	r.Group(func(managers chi.Router) {
		managers.Use(auth.RequireRole(auth.RoleAdmin, auth.RoleProductionManager))
		managers.Post("/imports", h.Upload)
		managers.Get("/imports/{importId}/file", h.DownloadOriginal)
		managers.Post("/imports/{importId}/recalculate", h.Recalculate)
		managers.Post("/imports/{importId}/resolve-case-variant", h.ResolveCaseVariant)
		managers.Post("/imports/{importId}/apply", h.Apply)
		managers.Post("/imports/{importId}/reject", h.Reject)
	})
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes+1024*1024)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_multipart", "unable to read multipart upload", nil)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "missing_file", "form field 'file' is required", []httpserver.FieldError{
			{Field: "file", Message: "please attach an .xlsx file"},
		})
		return
	}
	defer func() { _ = file.Close() }()

	var sourceExportedAt *time.Time
	if rawTs := strings.TrimSpace(r.FormValue("sourceExportedAt")); rawTs != "" {
		parsed, err := time.Parse(time.RFC3339, rawTs)
		if err != nil {
			httpserver.WriteError(w, http.StatusBadRequest, "invalid_timestamp", "sourceExportedAt must be RFC3339 timestamp", nil)
			return
		}
		sourceExportedAt = &parsed
	}
	confirmed := strings.EqualFold(strings.TrimSpace(r.FormValue("latestExportConfirmed")), "true")

	batch, err := h.service.Create(r.Context(), CreateImportInput{
		Filename:              header.Filename,
		ContentType:           header.Header.Get("Content-Type"),
		Body:                  file,
		Size:                  header.Size,
		UploadedBy:            principal.UserID,
		SourceExportedAt:      sourceExportedAt,
		LatestExportConfirmed: confirmed,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	status := http.StatusAccepted
	if batch.State == StatusDuplicateNoop {
		status = http.StatusOK
	}
	httpserver.WriteJSON(w, status, map[string]ImportBatch{"batch": batch})
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, pageSize := parsePagination(r)
	result, err := h.service.List(r.Context(), page, pageSize)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "importId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid importId UUID", nil)
		return
	}
	batch, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]ImportBatch{"batch": batch})
}

func (h *Handler) Preview(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "importId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid importId UUID", nil)
		return
	}
	page, pageSize := parsePagination(r)
	preview, err := h.service.GetPreview(r.Context(), id, page, pageSize)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, preview)
}

func (h *Handler) DownloadOriginal(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "importId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid importId UUID", nil)
		return
	}
	rc, filename, err := h.service.DownloadOriginal(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	defer func() { _ = rc.Close() }()

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}

func (h *Handler) Recalculate(w http.ResponseWriter, r *http.Request) {
	principal, _ := auth.PrincipalFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "importId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid importId UUID", nil)
		return
	}
	batch, err := h.service.Recalculate(r.Context(), id, principal.UserID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]ImportBatch{"batch": batch})
}

type applyRequest struct {
	LatestExportConfirmed bool `json:"latestExportConfirmed"`
}

func (h *Handler) Apply(w http.ResponseWriter, r *http.Request) {
	principal, _ := auth.PrincipalFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "importId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid importId UUID", nil)
		return
	}

	var req applyRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid apply payload", nil)
		return
	}

	batch, err := h.service.RequestApply(r.Context(), id, principal.UserID, req.LatestExportConfirmed)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusAccepted, map[string]ImportBatch{"batch": batch})
}

type rejectRequest struct {
	Reason string `json:"reason"`
}

func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	principal, _ := auth.PrincipalFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "importId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid importId UUID", nil)
		return
	}

	var req rejectRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid reject payload", nil)
		return
	}

	batch, err := h.service.Reject(r.Context(), id, principal.UserID, req.Reason)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]ImportBatch{"batch": batch})
}

func (h *Handler) ResolveCaseVariant(w http.ResponseWriter, r *http.Request) {
	principal, _ := auth.PrincipalFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "importId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid importId UUID", nil)
		return
	}

	var req ResolveCaseVariantInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid case-variant resolution payload", nil)
		return
	}

	batch, err := h.service.ResolveCaseVariant(r.Context(), id, principal.UserID, req)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]ImportBatch{"batch": batch})
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBatchNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "not_found", "import batch not found", nil)
	case errors.Is(err, ErrInvalidFileFormat):
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_file_format", err.Error(), nil)
	case errors.Is(err, ErrInvalidCaseResolution):
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_case_resolution", err.Error(), nil)
	case errors.Is(err, ErrFileTooLarge):
		httpserver.WriteError(w, http.StatusRequestEntityTooLarge, "file_too_large", err.Error(), nil)
	case errors.Is(err, ErrInvalidBatchState), errors.Is(err, ErrHasInvalidRows), errors.Is(err, ErrConfirmationRequire), errors.Is(err, ErrStaleSourceExport):
		httpserver.WriteError(w, http.StatusConflict, "invalid_state", err.Error(), nil)
	default:
		slog.Error("import operation failed", "error", err)
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "import operation failed", nil)
	}
}

func parsePagination(r *http.Request) (page, pageSize int) {
	page = 1
	pageSize = 25
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(r.URL.Query().Get("pageSize")); err == nil && ps > 0 {
		if ps > 100 {
			ps = 100
		}
		pageSize = ps
	}
	return page, pageSize
}

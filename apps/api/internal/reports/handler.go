package reports

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
	"kony-dashboard/apps/api/internal/production"
)

type Handler struct {
	service Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(authed chi.Router) {
		authed.Use(auth.RequireAuth())
		authed.Get("/reports/production.xlsx", h.ExportProductionXLSX)
	})
}

func (h *Handler) ExportProductionXLSX(w http.ResponseWriter, r *http.Request) {
	filters, err := production.ParseProductionFilters(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_filters", err.Error(), nil)
		return
	}

	rc, filename, err := h.service.BuildProductionWorkbook(r.Context(), filters)
	if err != nil {
		if errors.Is(err, ErrRowLimitExceeded) {
			httpserver.WriteError(w, http.StatusUnprocessableEntity, "report_too_large", err.Error(), nil)
			return
		}
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to generate report workbook", nil)
		return
	}
	defer func() { _ = rc.Close() }()

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}

package formulas

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(authed chi.Router) {
		authed.Use(auth.RequireAuth())
		authed.Get("/formulas", h.List)
	})
	r.Group(func(managers chi.Router) {
		managers.Use(auth.RequireRole(auth.RoleAdmin, auth.RoleProductionManager))
		managers.Post("/formulas/validate", h.Validate)
		managers.Put("/formulas/{key}", h.Update)
	})
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rules, err := h.svc.List(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load formulas", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"items":     rules,
		"variables": AllowedVariables,
	})
}

func (h *Handler) Validate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DSLExpression string `json:"dslExpression"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid json body", nil)
		return
	}
	res := h.svc.ValidateDSL(body.DSLExpression)
	httpserver.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}
	key := chi.URLParam(r, "key")
	var req UpdateRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_body", "invalid json body", nil)
		return
	}
	rule, err := h.svc.Update(r.Context(), key, req, &principal.UserID)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "validation_failed", err.Error(), nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, rule)
}

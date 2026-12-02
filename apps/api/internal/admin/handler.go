package admin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
)

type Handler struct {
	service Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(admins chi.Router) {
		admins.Use(auth.RequireRole(auth.RoleAdmin))
		admins.Get("/admin/users", h.ListUsers)
		admins.Post("/admin/users", h.CreateUser)
		admins.Patch("/admin/users/{userId}", h.UpdateUser)
		admins.Post("/admin/users/{userId}/reset-password", h.ResetPassword)
		admins.Get("/admin/audit-logs", h.ListAuditLogs)
		admins.Get("/admin/work-center-aliases", h.ListAliases)
		admins.Put("/admin/work-center-aliases", h.ReplaceAliases)
	})
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, pageSize := parsePagination(r)
	res, err := h.service.ListUsers(r.Context(), page, pageSize)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to list users", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, res)
}

type createUserRequest struct {
	Email           string    `json:"email"`
	Username        *string   `json:"username"`
	DisplayName     string    `json:"displayName"`
	Role            auth.Role `json:"role"`
	InitialPassword *string   `json:"initialPassword"`
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.PrincipalFromContext(r.Context())
	var req createUserRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid create user payload", nil)
		return
	}

	user, err := h.service.CreateUser(r.Context(), actor.UserID, CreateUserInput(req))
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, map[string]AdminUser{"user": user})
}

type updateUserRequest struct {
	DisplayName *string    `json:"displayName"`
	Username    *string    `json:"username"`
	Role        *auth.Role `json:"role"`
	IsActive    *bool      `json:"isActive"`
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.PrincipalFromContext(r.Context())
	targetID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid userId UUID", nil)
		return
	}

	var req updateUserRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid update user payload", nil)
		return
	}

	user, err := h.service.UpdateUser(r.Context(), actor.UserID, targetID, UpdateUserInput(req))
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]AdminUser{"user": user})
}

type resetPasswordRequest struct {
	NewPassword string `json:"newPassword"`
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.PrincipalFromContext(r.Context())
	targetID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_id", "invalid userId UUID", nil)
		return
	}

	var req resetPasswordRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid password payload", nil)
		return
	}

	if err := h.service.ResetPassword(r.Context(), actor.UserID, targetID, req.NewPassword); err != nil {
		h.handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	page, pageSize := parsePagination(r)
	res, err := h.service.ListAuditLogs(r.Context(), page, pageSize)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load audit logs", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) ListAliases(w http.ResponseWriter, r *http.Request) {
	aliases, err := h.service.ListWorkCenterAliases(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to load work-center aliases", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": aliases})
}

type replaceAliasesRequest struct {
	Aliases []AliasMappingInput `json:"aliases"`
}

func (h *Handler) ReplaceAliases(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.PrincipalFromContext(r.Context())
	var req replaceAliasesRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid alias payload", nil)
		return
	}
	aliases, err := h.service.ReplaceWorkCenterAliases(r.Context(), actor.UserID, req.Aliases)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "validation_error", "invalid work-center alias configuration", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": aliases})
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrUserNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "not_found", err.Error(), nil)
	case errors.Is(err, ErrUserConflict):
		httpserver.WriteError(w, http.StatusConflict, "user_conflict", err.Error(), nil)
	case errors.Is(err, ErrLastAdminProtection):
		httpserver.WriteError(w, http.StatusConflict, "last_admin_protected", err.Error(), nil)
	case errors.Is(err, ErrInvalidRole):
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_role", err.Error(), nil)
	default:
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "an unexpected error occurred", nil)
	}
}

func parsePagination(r *http.Request) (page, pageSize int) {
	page, pageSize = 1, 25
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

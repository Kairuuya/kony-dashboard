package admin

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/auth"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrUserConflict        = errors.New("email or username already exists")
	ErrLastAdminProtection = errors.New("cannot deactivate or demote the last active admin")
	ErrInvalidRole         = errors.New("invalid role")
)

type AdminUser struct {
	ID              uuid.UUID `json:"id"`
	Email           string    `json:"email"`
	Username        *string   `json:"username"`
	DisplayName     string    `json:"displayName"`
	Role            auth.Role `json:"role"`
	IsActive        bool      `json:"isActive"`
	HasPassword     bool      `json:"hasPassword"`
	HasGoogleLinked bool      `json:"hasGoogleLinked"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type AdminUserPage struct {
	Items      []AdminUser `json:"items"`
	Page       int         `json:"page"`
	PageSize   int         `json:"pageSize"`
	TotalItems int64       `json:"totalItems"`
}

type CreateUserInput struct {
	Email           string
	Username        *string
	DisplayName     string
	Role            auth.Role
	InitialPassword *string
}

type UpdateUserInput struct {
	DisplayName *string
	Username    *string
	Role        *auth.Role
	IsActive    *bool
}

type AuditLogEntry struct {
	ID           uuid.UUID       `json:"id"`
	ActorUserID  *uuid.UUID      `json:"actorUserId"`
	ActorEmail   *string         `json:"actorEmail"`
	Action       string          `json:"action"`
	ResourceType string          `json:"resourceType"`
	ResourceID   *string         `json:"resourceId"`
	Metadata     json.RawMessage `json:"metadata"`
	CreatedAt    time.Time       `json:"createdAt"`
}

type AuditLogPage struct {
	Items      []AuditLogEntry `json:"items"`
	Page       int             `json:"page"`
	PageSize   int             `json:"pageSize"`
	TotalItems int64           `json:"totalItems"`
}

type WorkCenterAlias struct {
	RawLabel     string    `json:"rawLabel"`
	CanonicalKey string    `json:"canonicalKey"`
	UpdatedBy    uuid.UUID `json:"updatedBy"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type AliasMappingInput struct {
	RawLabel     string `json:"rawLabel"`
	CanonicalKey string `json:"canonicalKey"`
}

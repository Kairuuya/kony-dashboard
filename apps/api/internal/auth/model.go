package auth

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin             Role = "admin"
	RoleProductionManager Role = "production_manager"
	RoleViewer            Role = "viewer"
)

func (r Role) IsValid() bool {
	switch r {
	case RoleAdmin, RoleProductionManager, RoleViewer:
		return true
	default:
		return false
	}
}

type Principal struct {
	UserID          uuid.UUID `json:"id"`
	Email           string    `json:"email"`
	Username        *string   `json:"username"`
	DisplayName     string    `json:"displayName"`
	Role            Role      `json:"role"`
	HasPassword     bool      `json:"hasPassword"`
	HasGoogleLinked bool      `json:"hasGoogleLinked"`
}

var ErrInvalidCurrentPassword = errors.New("current password is incorrect")

type UserRecord struct {
	ID           uuid.UUID
	Email        string
	Username     *string
	DisplayName  string
	PasswordHash *string
	Role         Role
	IsActive     bool
}

type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	RawToken  string
	TokenHash string
	ExpiresAt time.Time
	Principal Principal
}

type GoogleUserInfo struct {
	Subject       string
	Email         string
	EmailVerified bool
	DisplayName   string
	HostedDomain  string
}

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrAccountDisabled     = errors.New("account is disabled")
	ErrAccountNotProvision = errors.New("account is not provisioned")
	ErrSessionNotFound     = errors.New("session not found or expired")
	ErrRateLimited         = errors.New("too many login attempts")
)

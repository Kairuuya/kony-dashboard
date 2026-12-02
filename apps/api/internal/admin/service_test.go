package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/httpserver"
)

type fakeAdminRepo struct {
	users   map[uuid.UUID]AdminUser
	hashes  map[uuid.UUID]*string
	aliases []WorkCenterAlias
	audits  []AuditLogEntry
}

func newFakeAdminRepo() *fakeAdminRepo {
	return &fakeAdminRepo{
		users:  make(map[uuid.UUID]AdminUser),
		hashes: make(map[uuid.UUID]*string),
	}
}

func (f *fakeAdminRepo) ListUsers(_ context.Context, page, pageSize int) (AdminUserPage, error) {
	out := make([]AdminUser, 0, len(f.users))
	for _, u := range f.users {
		out = append(out, u)
	}
	return AdminUserPage{Items: out, Page: page, PageSize: pageSize, TotalItems: int64(len(out))}, nil
}

func (f *fakeAdminRepo) CreateUser(_ context.Context, _ uuid.UUID, email string, username *string, displayName string, role auth.Role, passwordHash *string) (AdminUser, error) {
	for _, existing := range f.users {
		if existing.Email == email {
			return AdminUser{}, ErrUserConflict
		}
	}
	uid := uuid.New()
	u := AdminUser{
		ID:          uid,
		Email:       email,
		Username:    username,
		DisplayName: displayName,
		Role:        role,
		IsActive:    true,
		HasPassword: passwordHash != nil,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	f.users[uid] = u
	f.hashes[uid] = passwordHash
	return u, nil
}

func (f *fakeAdminRepo) UpdateUser(_ context.Context, _ uuid.UUID, userID uuid.UUID, input UpdateUserInput) (AdminUser, error) {
	u, ok := f.users[userID]
	if !ok {
		return AdminUser{}, ErrUserNotFound
	}
	if u.Role == auth.RoleAdmin && u.IsActive && ((input.Role != nil && *input.Role != auth.RoleAdmin) || (input.IsActive != nil && !*input.IsActive)) {
		otherAdmins := 0
		for id, other := range f.users {
			if id != userID && other.Role == auth.RoleAdmin && other.IsActive {
				otherAdmins++
			}
		}
		if otherAdmins == 0 {
			return AdminUser{}, ErrLastAdminProtection
		}
	}
	if input.Role != nil {
		u.Role = *input.Role
	}
	if input.IsActive != nil {
		u.IsActive = *input.IsActive
	}
	f.users[userID] = u
	return u, nil
}

func (f *fakeAdminRepo) ResetPassword(_ context.Context, _ uuid.UUID, userID uuid.UUID, passwordHash string) error {
	u, ok := f.users[userID]
	if !ok {
		return ErrUserNotFound
	}
	f.hashes[userID] = &passwordHash
	u.HasPassword = true
	f.users[userID] = u
	return nil
}

func (f *fakeAdminRepo) ListAuditLogs(_ context.Context, page, pageSize int) (AuditLogPage, error) {
	return AuditLogPage{Items: f.audits, Page: page, PageSize: pageSize, TotalItems: int64(len(f.audits))}, nil
}

func (f *fakeAdminRepo) ListWorkCenterAliases(_ context.Context) ([]WorkCenterAlias, error) {
	return f.aliases, nil
}

func (f *fakeAdminRepo) ReplaceWorkCenterAliases(_ context.Context, actorID uuid.UUID, aliases []AliasMappingInput) ([]WorkCenterAlias, error) {
	out := make([]WorkCenterAlias, 0, len(aliases))
	for _, a := range aliases {
		out = append(out, WorkCenterAlias{RawLabel: a.RawLabel, CanonicalKey: a.CanonicalKey, UpdatedBy: actorID, UpdatedAt: time.Now().UTC()})
	}
	f.aliases = out
	return out, nil
}

func TestAdmin_UserProvisioningLastAdminAndRBAC(t *testing.T) {
	repo := newFakeAdminRepo()
	svc := NewService(repo)
	h := NewHandler(svc)

	var currentRole = auth.RoleProductionManager
	actorID := uuid.New()
	srv := httpserver.NewServer(httpserver.Dependencies{
		RegisterV1: func(r chi.Router) {
			r.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					req = req.WithContext(auth.WithPrincipal(req.Context(), auth.Principal{UserID: actorID, Role: currentRole}))
					next.ServeHTTP(w, req)
				})
			})
			h.RegisterRoutes(r)
		},
	})

	// Non-admin receives 403
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for production_manager, got %d", rec.Code)
	}

	// Admin creates Google-only user (nil password)
	currentRole = auth.RoleAdmin
	body, _ := json.Marshal(map[string]any{
		"email":       "google.user@kony.co.id",
		"displayName": "Google User",
		"role":        "viewer",
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", bytes.NewReader(body)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for Google-only user creation, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Last admin cannot be deactivated
	adminUser, _ := svc.CreateUser(context.Background(), actorID, CreateUserInput{
		Email:       "root@kony.co.id",
		DisplayName: "Root Admin",
		Role:        auth.RoleAdmin,
	})
	disable := false
	if _, err := svc.UpdateUser(context.Background(), actorID, adminUser.ID, UpdateUserInput{IsActive: &disable}); err != ErrLastAdminProtection {
		t.Fatalf("expected ErrLastAdminProtection, got %v", err)
	}
}

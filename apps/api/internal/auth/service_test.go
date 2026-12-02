package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	users      map[uuid.UUID]UserRecord
	identities map[string]uuid.UUID
	sessions   map[string]Session
	revoked    map[string]bool
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		users:      make(map[uuid.UUID]UserRecord),
		identities: make(map[string]uuid.UUID),
		sessions:   make(map[string]Session),
		revoked:    make(map[string]bool),
	}
}

func (f *fakeStore) GetUserByIdentifier(_ context.Context, identifier string) (UserRecord, error) {
	needle := strings.ToLower(strings.TrimSpace(identifier))
	for _, u := range f.users {
		if strings.ToLower(u.Email) == needle {
			return u, nil
		}
		if u.Username != nil && strings.ToLower(*u.Username) == needle {
			return u, nil
		}
	}
	return UserRecord{}, ErrSessionNotFound
}

func (f *fakeStore) GetUserByEmail(_ context.Context, email string) (UserRecord, error) {
	needle := strings.ToLower(strings.TrimSpace(email))
	for _, u := range f.users {
		if strings.ToLower(u.Email) == needle {
			return u, nil
		}
	}
	return UserRecord{}, ErrSessionNotFound
}

func (f *fakeStore) GetUserByGoogleIdentity(_ context.Context, subject string) (UserRecord, error) {
	uid, ok := f.identities[subject]
	if !ok {
		return UserRecord{}, ErrSessionNotFound
	}
	u, exists := f.users[uid]
	if !exists {
		return UserRecord{}, ErrSessionNotFound
	}
	return u, nil
}

func (f *fakeStore) UpsertGoogleIdentity(_ context.Context, userID uuid.UUID, subject, _ string) error {
	f.identities[subject] = userID
	return nil
}

func (f *fakeStore) CreateSession(_ context.Context, sess Session) error {
	f.sessions[sess.TokenHash] = sess
	return nil
}

func (f *fakeStore) ResolveSessionByTokenHash(_ context.Context, tokenHash string) (Session, error) {
	if f.revoked[tokenHash] {
		return Session{}, ErrSessionNotFound
	}
	sess, ok := f.sessions[tokenHash]
	if !ok {
		return Session{}, ErrSessionNotFound
	}
	if !f.users[sess.UserID].IsActive {
		return Session{}, ErrSessionNotFound
	}
	return sess, nil
}

func (f *fakeStore) RevokeSessionByTokenHash(_ context.Context, tokenHash string) error {
	f.revoked[tokenHash] = true
	return nil
}

func (f *fakeStore) InsertAuditLog(_ context.Context, _ *uuid.UUID, _, _ string, _ *string, _ map[string]string) error {
	return nil
}

func (f *fakeStore) CountUsers(_ context.Context) (int64, error) {
	return int64(len(f.users)), nil
}

func (f *fakeStore) CreateInitialAdmin(_ context.Context, email string, username *string, displayName, passwordHash string) (UserRecord, error) {
	if len(f.users) > 0 {
		return UserRecord{}, ErrSetupAlreadyCompleted
	}
	u := UserRecord{
		ID:           uuid.New(),
		Email:        email,
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: &passwordHash,
		Role:         RoleAdmin,
		IsActive:     true,
	}
	f.users[u.ID] = u
	return u, nil
}

func (f *fakeStore) GetUserAuthInfo(_ context.Context, userID uuid.UUID) (UserRecord, bool, error) {
	u, ok := f.users[userID]
	if !ok {
		return UserRecord{}, false, ErrSessionNotFound
	}
	hasGoogle := false
	for _, linkedID := range f.identities {
		if linkedID == userID {
			hasGoogle = true
			break
		}
	}
	return u, hasGoogle, nil
}

func (f *fakeStore) UpdatePasswordHash(_ context.Context, userID uuid.UUID, passwordHash string) error {
	u, ok := f.users[userID]
	if !ok {
		return ErrSessionNotFound
	}
	u.PasswordHash = &passwordHash
	f.users[userID] = u
	return nil
}

func TestService_PasswordAndUsernameLoginLifecycle(t *testing.T) {
	store := newFakeStore()
	hash, err := HashPassword("CorrectPass#123")
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	uname := "kony.admin"
	uid := uuid.New()
	store.users[uid] = UserRecord{
		ID:           uid,
		Email:        "admin@kony.local",
		Username:     &uname,
		DisplayName:  "Kony Admin",
		PasswordHash: &hash,
		Role:         RoleAdmin,
		IsActive:     true,
	}

	svc := NewService(store, time.Hour)

	// Login by username
	sess, err := svc.Login(context.Background(), "kony.admin", "CorrectPass#123")
	if err != nil {
		t.Fatalf("expected username login success, got %v", err)
	}
	if sess.RawToken == "" || sess.TokenHash == sess.RawToken {
		t.Fatal("expected raw token to be hashed before storage")
	}
	if _, stored := store.sessions[sess.TokenHash]; !stored {
		t.Fatal("expected session hash in store")
	}

	// Resolve active session
	principal, err := svc.ResolveSession(context.Background(), sess.RawToken)
	if err != nil || principal.UserID != uid {
		t.Fatalf("expected resolved principal, got %+v err=%v", principal, err)
	}

	// Wrong password
	if _, err := svc.Login(context.Background(), "admin@kony.local", "wrong-pass"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// Logout revokes session
	if err := svc.Logout(context.Background(), sess.RawToken); err != nil {
		t.Fatalf("logout failed: %v", err)
	}
	if _, err := svc.ResolveSession(context.Background(), sess.RawToken); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound after logout, got %v", err)
	}
}

func TestService_GoogleLoginPreProvisionedOnly(t *testing.T) {
	store := newFakeStore()
	uid := uuid.New()
	store.users[uid] = UserRecord{
		ID:           uid,
		Email:        "manager@kony.co.id",
		DisplayName:  "Prod Manager",
		PasswordHash: nil, // Google-only provisioned account
		Role:         RoleProductionManager,
		IsActive:     true,
	}

	svc := NewService(store, time.Hour)

	// Google-only user cannot log in with password
	if _, err := svc.Login(context.Background(), "manager@kony.co.id", "anything123"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for google-only user, got %v", err)
	}

	// Unknown Google account is rejected (never auto-registered)
	if _, err := svc.CompleteGoogleLogin(context.Background(), GoogleUserInfo{
		Subject:       "sub-stranger",
		Email:         "stranger@gmail.com",
		EmailVerified: true,
	}, ""); !errors.Is(err, ErrAccountNotProvision) {
		t.Fatalf("expected ErrAccountNotProvision, got %v", err)
	}

	// Pre-provisioned active account succeeds and binds subject
	sess, err := svc.CompleteGoogleLogin(context.Background(), GoogleUserInfo{
		Subject:       "sub-manager-1",
		Email:         "manager@kony.co.id",
		EmailVerified: true,
	}, "kony.co.id")
	if err != nil {
		t.Fatalf("expected pre-provisioned google login to succeed, got %v", err)
	}
	if sess.Principal.Role != RoleProductionManager {
		t.Fatalf("expected production_manager role, got %s", sess.Principal.Role)
	}
	if store.identities["sub-manager-1"] != uid {
		t.Fatal("expected google subject to be linked to user ID")
	}
}

func TestService_InactiveUserRejected(t *testing.T) {
	store := newFakeStore()
	hash, _ := HashPassword("SecretPass#123")
	uid := uuid.New()
	store.users[uid] = UserRecord{
		ID:           uid,
		Email:        "disabled@kony.local",
		DisplayName:  "Disabled",
		PasswordHash: &hash,
		Role:         RoleViewer,
		IsActive:     false,
	}

	svc := NewService(store, time.Hour)
	if _, err := svc.Login(context.Background(), "disabled@kony.local", "SecretPass#123"); !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("expected ErrAccountDisabled, got %v", err)
	}
}

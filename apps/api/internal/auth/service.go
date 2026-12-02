package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"kony-dashboard/apps/api/internal/platform/database/sqlcgen"
)

var ErrSetupAlreadyCompleted = errors.New("initial setup has already been completed")

type SetupInput struct {
	Email       string
	Username    string
	DisplayName string
	Password    string
}

type Store interface {
	GetUserByIdentifier(ctx context.Context, identifier string) (UserRecord, error)
	GetUserByEmail(ctx context.Context, email string) (UserRecord, error)
	GetUserByGoogleIdentity(ctx context.Context, subject string) (UserRecord, error)
	UpsertGoogleIdentity(ctx context.Context, userID uuid.UUID, subject, email string) error
	CreateSession(ctx context.Context, session Session) error
	ResolveSessionByTokenHash(ctx context.Context, tokenHash string) (Session, error)
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error
	InsertAuditLog(ctx context.Context, actorID *uuid.UUID, action, resourceType string, resourceID *string, metadata map[string]string) error
	CountUsers(ctx context.Context) (int64, error)
	CreateInitialAdmin(ctx context.Context, email string, username *string, displayName, passwordHash string) (UserRecord, error)
	GetUserAuthInfo(ctx context.Context, userID uuid.UUID) (UserRecord, bool, error)
	UpdatePasswordHash(ctx context.Context, userID uuid.UUID, passwordHash string) error
}

type Service interface {
	Login(ctx context.Context, identifier, password string) (Session, error)
	CompleteGoogleLogin(ctx context.Context, info GoogleUserInfo, allowedDomain string) (Session, error)
	Logout(ctx context.Context, rawToken string) error
	ResolveSession(ctx context.Context, rawToken string) (Principal, error)
	NeedsInitialSetup(ctx context.Context) (bool, error)
	SetupInitialAdmin(ctx context.Context, input SetupInput) (Session, error)
	GetAccountInfo(ctx context.Context, userID uuid.UUID) (Principal, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, currentPassword, newPassword string) error
}

type service struct {
	store      Store
	sessionTTL time.Duration
	now        func() time.Time
}

func NewService(store Store, sessionTTL time.Duration) Service {
	if sessionTTL <= 0 {
		sessionTTL = 24 * time.Hour
	}
	return &service{
		store:      store,
		sessionTTL: sessionTTL,
		now:        time.Now,
	}
}

func HashSessionToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

func generateOpaqueToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (s *service) Login(ctx context.Context, identifier, password string) (Session, error) {
	cleanID := strings.TrimSpace(identifier)
	if cleanID == "" || password == "" {
		return Session{}, ErrInvalidCredentials
	}

	user, err := s.store.GetUserByIdentifier(ctx, cleanID)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) || errors.Is(err, pgx.ErrNoRows) {
			_, _ = VerifyPassword(dummyArgon2Hash, password)
			return Session{}, ErrInvalidCredentials
		}
		return Session{}, err
	}

	if !user.IsActive {
		_, _ = VerifyPassword(dummyArgon2Hash, password)
		return Session{}, ErrAccountDisabled
	}

	if user.PasswordHash == nil || *user.PasswordHash == "" {
		_, _ = VerifyPassword(dummyArgon2Hash, password)
		return Session{}, ErrInvalidCredentials
	}

	ok, err := VerifyPassword(*user.PasswordHash, password)
	if err != nil || !ok {
		return Session{}, ErrInvalidCredentials
	}

	sess, err := s.issueSession(ctx, user)
	if err != nil {
		return Session{}, err
	}

	uid := user.ID.String()
	_ = s.store.InsertAuditLog(ctx, &user.ID, "auth.login.password", "user", &uid, map[string]string{"method": "password"})
	return sess, nil
}

func (s *service) CompleteGoogleLogin(ctx context.Context, info GoogleUserInfo, allowedDomain string) (Session, error) {
	if !info.EmailVerified || strings.TrimSpace(info.Subject) == "" || strings.TrimSpace(info.Email) == "" {
		return Session{}, ErrAccountNotProvision
	}

	normalizedEmail := strings.ToLower(strings.TrimSpace(info.Email))
	if domain := strings.ToLower(strings.TrimSpace(allowedDomain)); domain != "" {
		parts := strings.Split(normalizedEmail, "@")
		if len(parts) != 2 || parts[1] != domain {
			return Session{}, ErrAccountNotProvision
		}
	}

	user, err := s.store.GetUserByGoogleIdentity(ctx, info.Subject)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) && !errors.Is(err, ErrSessionNotFound) {
			return Session{}, err
		}
		// Fall back to pre-provisioned active user by verified email and link identity.
		user, err = s.store.GetUserByEmail(ctx, normalizedEmail)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, ErrSessionNotFound) {
				return Session{}, ErrAccountNotProvision
			}
			return Session{}, err
		}
	}

	if !user.IsActive {
		return Session{}, ErrAccountDisabled
	}

	if err := s.store.UpsertGoogleIdentity(ctx, user.ID, info.Subject, normalizedEmail); err != nil {
		return Session{}, fmt.Errorf("link google identity: %w", err)
	}

	sess, err := s.issueSession(ctx, user)
	if err != nil {
		return Session{}, err
	}

	uid := user.ID.String()
	_ = s.store.InsertAuditLog(ctx, &user.ID, "auth.login.google", "user", &uid, map[string]string{"method": "google_oauth"})
	return sess, nil
}

func (s *service) Logout(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return nil
	}
	return s.store.RevokeSessionByTokenHash(ctx, HashSessionToken(rawToken))
}

func (s *service) ResolveSession(ctx context.Context, rawToken string) (Principal, error) {
	if strings.TrimSpace(rawToken) == "" {
		return Principal{}, ErrSessionNotFound
	}
	sess, err := s.store.ResolveSessionByTokenHash(ctx, HashSessionToken(rawToken))
	if err != nil {
		return Principal{}, ErrSessionNotFound
	}
	if sess.ExpiresAt.Before(s.now()) {
		return Principal{}, ErrSessionNotFound
	}
	return sess.Principal, nil
}

func (s *service) issueSession(ctx context.Context, user UserRecord) (Session, error) {
	rawToken, err := generateOpaqueToken()
	if err != nil {
		return Session{}, err
	}
	sess := Session{
		ID:        uuid.New(),
		UserID:    user.ID,
		RawToken:  rawToken,
		TokenHash: HashSessionToken(rawToken),
		ExpiresAt: s.now().UTC().Add(s.sessionTTL),
		Principal: Principal{
			UserID:      user.ID,
			Email:       user.Email,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			Role:        user.Role,
		},
	}
	if err := s.store.CreateSession(ctx, sess); err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return sess, nil
}

func (s *service) NeedsInitialSetup(ctx context.Context) (bool, error) {
	count, err := s.store.CountUsers(ctx)
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

func (s *service) SetupInitialAdmin(ctx context.Context, input SetupInput) (Session, error) {
	cleanEmail := strings.ToLower(strings.TrimSpace(input.Email))
	if cleanEmail == "" || !strings.Contains(cleanEmail, "@") {
		return Session{}, errors.New("valid email is required")
	}
	cleanName := strings.TrimSpace(input.DisplayName)
	if cleanName == "" {
		return Session{}, errors.New("displayName is required")
	}
	if len(input.Password) < 8 {
		return Session{}, errors.New("password must be at least 8 characters")
	}

	var uname *string
	if cleanUser := strings.TrimSpace(input.Username); cleanUser != "" {
		uname = &cleanUser
	}

	hash, err := HashPassword(input.Password)
	if err != nil {
		return Session{}, err
	}

	user, err := s.store.CreateInitialAdmin(ctx, cleanEmail, uname, cleanName, hash)
	if err != nil {
		return Session{}, err
	}

	sess, err := s.issueSession(ctx, user)
	if err != nil {
		return Session{}, err
	}
	uid := user.ID.String()
	_ = s.store.InsertAuditLog(ctx, &user.ID, "auth.initial_admin_setup", "user", &uid, map[string]string{
		"email": user.Email,
	})
	return sess, nil
}

type PostgresStore struct {
	queries *sqlcgen.Queries
	pool    *pgxpool.Pool
}

func NewPostgresStore(queries *sqlcgen.Queries, pool ...*pgxpool.Pool) *PostgresStore {
	var p *pgxpool.Pool
	if len(pool) > 0 {
		p = pool[0]
	}
	return &PostgresStore{queries: queries, pool: p}
}

func (p *PostgresStore) GetUserByIdentifier(ctx context.Context, identifier string) (UserRecord, error) {
	row, err := p.queries.GetUserByIdentifier(ctx, identifier)
	if err != nil {
		return UserRecord{}, err
	}
	return mapUserRow(row.ID, row.Email, row.Username, row.DisplayName, row.PasswordHash, row.Role, row.IsActive), nil
}

func (p *PostgresStore) GetUserByEmail(ctx context.Context, email string) (UserRecord, error) {
	row, err := p.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return UserRecord{}, err
	}
	return mapUserRow(row.ID, row.Email, row.Username, row.DisplayName, row.PasswordHash, row.Role, row.IsActive), nil
}

func (p *PostgresStore) GetUserByGoogleIdentity(ctx context.Context, subject string) (UserRecord, error) {
	row, err := p.queries.GetUserByGoogleIdentity(ctx, subject)
	if err != nil {
		return UserRecord{}, err
	}
	return mapUserRow(row.ID, row.Email, row.Username, row.DisplayName, row.PasswordHash, row.Role, row.IsActive), nil
}

func (p *PostgresStore) UpsertGoogleIdentity(ctx context.Context, userID uuid.UUID, subject, email string) error {
	return p.queries.UpsertGoogleIdentity(ctx, sqlcgen.UpsertGoogleIdentityParams{
		ID:              uuid.New(),
		UserID:          userID,
		ProviderSubject: subject,
		Email:           email,
	})
}

func (p *PostgresStore) CreateSession(ctx context.Context, sess Session) error {
	_, err := p.queries.CreateSession(ctx, sqlcgen.CreateSessionParams{
		ID:        sess.ID,
		UserID:    sess.UserID,
		TokenHash: sess.TokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: sess.ExpiresAt, Valid: true},
	})
	return err
}

func (p *PostgresStore) ResolveSessionByTokenHash(ctx context.Context, tokenHash string) (Session, error) {
	row, err := p.queries.ResolveSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		return Session{}, err
	}
	return Session{
		ID:        row.SessionID,
		UserID:    row.UserID,
		TokenHash: tokenHash,
		ExpiresAt: row.ExpiresAt.Time,
		Principal: Principal{
			UserID:      row.UserID,
			Email:       row.Email,
			Username:    row.Username,
			DisplayName: row.DisplayName,
			Role:        Role(row.Role),
		},
	}, nil
}

func (p *PostgresStore) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error {
	return p.queries.RevokeSessionByTokenHash(ctx, tokenHash)
}

func (p *PostgresStore) CountUsers(ctx context.Context) (int64, error) {
	if p.pool == nil {
		return 0, errors.New("database pool not configured for CountUsers")
	}
	var count int64
	err := p.pool.QueryRow(ctx, `SELECT COUNT(*)::BIGINT FROM users`).Scan(&count)
	return count, err
}

func (p *PostgresStore) CreateInitialAdmin(ctx context.Context, email string, username *string, displayName, passwordHash string) (UserRecord, error) {
	if p.pool == nil {
		return UserRecord{}, errors.New("database pool not configured for CreateInitialAdmin")
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return UserRecord{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `LOCK TABLE users IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return UserRecord{}, err
	}

	var count int64
	if err := tx.QueryRow(ctx, `SELECT COUNT(*)::BIGINT FROM users`).Scan(&count); err != nil {
		return UserRecord{}, err
	}
	if count > 0 {
		return UserRecord{}, ErrSetupAlreadyCompleted
	}

	id := uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, username, display_name, password_hash, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'admin', TRUE, NOW(), NOW())`,
		id, email, username, displayName, passwordHash,
	)
	if err != nil {
		return UserRecord{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return UserRecord{}, err
	}

	return UserRecord{
		ID:           id,
		Email:        email,
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: &passwordHash,
		Role:         RoleAdmin,
		IsActive:     true,
	}, nil
}

func (s *service) GetAccountInfo(ctx context.Context, userID uuid.UUID) (Principal, error) {
	user, hasGoogle, err := s.store.GetUserAuthInfo(ctx, userID)
	if err != nil {
		return Principal{}, err
	}
	return Principal{
		UserID:          user.ID,
		Email:           user.Email,
		Username:        user.Username,
		DisplayName:     user.DisplayName,
		Role:            user.Role,
		HasPassword:     user.PasswordHash != nil && *user.PasswordHash != "",
		HasGoogleLinked: hasGoogle,
	}, nil
}

func (s *service) ChangePassword(ctx context.Context, userID uuid.UUID, currentPassword, newPassword string) error {
	user, _, err := s.store.GetUserAuthInfo(ctx, userID)
	if err != nil {
		return err
	}
	if !user.IsActive {
		return ErrAccountDisabled
	}

	if user.PasswordHash != nil && *user.PasswordHash != "" {
		ok, err := VerifyPassword(*user.PasswordHash, currentPassword)
		if err != nil || !ok {
			return ErrInvalidCurrentPassword
		}
	}

	newHash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	if err := s.store.UpdatePasswordHash(ctx, userID, newHash); err != nil {
		return err
	}

	uid := userID.String()
	_ = s.store.InsertAuditLog(ctx, &userID, "auth.change_password", "user", &uid, map[string]string{})
	return nil
}

func (p *PostgresStore) InsertAuditLog(ctx context.Context, actorID *uuid.UUID, action, resourceType string, resourceID *string, metadata map[string]string) error {
	rawMeta, err := json.Marshal(metadata)
	if err != nil {
		rawMeta = []byte("{}")
	}
	return p.queries.InsertAuditLog(ctx, sqlcgen.InsertAuditLogParams{
		ID:           uuid.New(),
		ActorUserID:  actorID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Metadata:     rawMeta,
	})
}

func (p *PostgresStore) GetUserAuthInfo(ctx context.Context, userID uuid.UUID) (UserRecord, bool, error) {
	if p.pool == nil {
		return UserRecord{}, false, errors.New("database pool not configured for GetUserAuthInfo")
	}
	var (
		u         UserRecord
		roleStr   string
		hasGoogle bool
	)
	err := p.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.username, u.display_name, u.password_hash, u.role, u.is_active,
		       EXISTS (SELECT 1 FROM user_identities ui WHERE ui.user_id = u.id AND ui.provider = 'google')
		FROM users u
		WHERE u.id = $1`, userID).
		Scan(&u.ID, &u.Email, &u.Username, &u.DisplayName, &u.PasswordHash, &roleStr, &u.IsActive, &hasGoogle)
	if err != nil {
		return UserRecord{}, false, err
	}
	u.Role = Role(roleStr)
	return u, hasGoogle, nil
}

func (p *PostgresStore) UpdatePasswordHash(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	if p.pool == nil {
		return errors.New("database pool not configured for UpdatePasswordHash")
	}
	_, err := p.pool.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash)
	return err
}

func mapUserRow(id uuid.UUID, email string, username *string, displayName string, passwordHash *string, role string, isActive bool) UserRecord {
	return UserRecord{
		ID:           id,
		Email:        email,
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: passwordHash,
		Role:         Role(role),
		IsActive:     isActive,
	}
}

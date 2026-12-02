package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"kony-dashboard/apps/api/internal/auth"
)

type Repository interface {
	ListUsers(ctx context.Context, page, pageSize int) (AdminUserPage, error)
	CreateUser(ctx context.Context, actorID uuid.UUID, email string, username *string, displayName string, role auth.Role, passwordHash *string) (AdminUser, error)
	UpdateUser(ctx context.Context, actorID, userID uuid.UUID, input UpdateUserInput) (AdminUser, error)
	ResetPassword(ctx context.Context, actorID, userID uuid.UUID, passwordHash string) error
	ListAuditLogs(ctx context.Context, page, pageSize int) (AuditLogPage, error)
	ListWorkCenterAliases(ctx context.Context) ([]WorkCenterAlias, error)
	ReplaceWorkCenterAliases(ctx context.Context, actorID uuid.UUID, aliases []AliasMappingInput) ([]WorkCenterAlias, error)
}

type Service interface {
	ListUsers(ctx context.Context, page, pageSize int) (AdminUserPage, error)
	CreateUser(ctx context.Context, actorID uuid.UUID, input CreateUserInput) (AdminUser, error)
	UpdateUser(ctx context.Context, actorID, userID uuid.UUID, input UpdateUserInput) (AdminUser, error)
	ResetPassword(ctx context.Context, actorID, userID uuid.UUID, newPassword string) error
	ListAuditLogs(ctx context.Context, page, pageSize int) (AuditLogPage, error)
	ListWorkCenterAliases(ctx context.Context) ([]WorkCenterAlias, error)
	ReplaceWorkCenterAliases(ctx context.Context, actorID uuid.UUID, aliases []AliasMappingInput) ([]WorkCenterAlias, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) ListUsers(ctx context.Context, page, pageSize int) (AdminUserPage, error) {
	page, pageSize = clampPage(page, pageSize)
	return s.repo.ListUsers(ctx, page, pageSize)
}

func (s *service) CreateUser(ctx context.Context, actorID uuid.UUID, input CreateUserInput) (AdminUser, error) {
	if !input.Role.IsValid() {
		return AdminUser{}, ErrInvalidRole
	}
	cleanEmail := strings.ToLower(strings.TrimSpace(input.Email))
	if cleanEmail == "" {
		return AdminUser{}, errors.New("email is required")
	}
	cleanName := strings.TrimSpace(input.DisplayName)
	if cleanName == "" {
		return AdminUser{}, errors.New("displayName is required")
	}

	var uname *string
	if input.Username != nil {
		trimmed := strings.TrimSpace(*input.Username)
		if trimmed != "" {
			uname = &trimmed
		}
	}

	var hashPtr *string
	if input.InitialPassword != nil && *input.InitialPassword != "" {
		hashed, err := auth.HashPassword(*input.InitialPassword)
		if err != nil {
			return AdminUser{}, err
		}
		hashPtr = &hashed
	}

	return s.repo.CreateUser(ctx, actorID, cleanEmail, uname, cleanName, input.Role, hashPtr)
}

func (s *service) UpdateUser(ctx context.Context, actorID, userID uuid.UUID, input UpdateUserInput) (AdminUser, error) {
	if input.Role != nil && !input.Role.IsValid() {
		return AdminUser{}, ErrInvalidRole
	}
	return s.repo.UpdateUser(ctx, actorID, userID, input)
}

func (s *service) ResetPassword(ctx context.Context, actorID, userID uuid.UUID, newPassword string) error {
	hashed, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.repo.ResetPassword(ctx, actorID, userID, hashed)
}

func (s *service) ListAuditLogs(ctx context.Context, page, pageSize int) (AuditLogPage, error) {
	page, pageSize = clampPage(page, pageSize)
	return s.repo.ListAuditLogs(ctx, page, pageSize)
}

func (s *service) ListWorkCenterAliases(ctx context.Context) ([]WorkCenterAlias, error) {
	return s.repo.ListWorkCenterAliases(ctx)
}

func (s *service) ReplaceWorkCenterAliases(ctx context.Context, actorID uuid.UUID, aliases []AliasMappingInput) ([]WorkCenterAlias, error) {
	cleaned := make([]AliasMappingInput, 0, len(aliases))
	for _, a := range aliases {
		raw := strings.TrimSpace(a.RawLabel)
		canon := strings.TrimSpace(a.CanonicalKey)
		if raw == "" || canon == "" {
			return nil, errors.New("rawLabel and canonicalKey are required for each alias")
		}
		cleaned = append(cleaned, AliasMappingInput{RawLabel: raw, CanonicalKey: canon})
	}
	return s.repo.ReplaceWorkCenterAliases(ctx, actorID, cleaned)
}

func clampPage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 25
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ListUsers(ctx context.Context, page, pageSize int) (AdminUserPage, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&total); err != nil {
		return AdminUserPage{}, err
	}
	offset := (page - 1) * pageSize
	rows, err := r.pool.Query(ctx, `
		SELECT
			u.id, u.email, u.username, u.display_name, u.role, u.is_active,
			(u.password_hash IS NOT NULL) AS has_password,
			EXISTS (SELECT 1 FROM user_identities ui WHERE ui.user_id = u.id AND ui.provider = 'google') AS has_google,
			u.created_at, u.updated_at
		FROM users u
		ORDER BY u.created_at DESC
		LIMIT $1 OFFSET $2`, pageSize, offset)
	if err != nil {
		return AdminUserPage{}, err
	}
	defer rows.Close()

	items := []AdminUser{}
	for rows.Next() {
		var u AdminUser
		var roleStr string
		if err := rows.Scan(&u.ID, &u.Email, &u.Username, &u.DisplayName, &roleStr, &u.IsActive, &u.HasPassword, &u.HasGoogleLinked, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return AdminUserPage{}, err
		}
		u.Role = auth.Role(roleStr)
		items = append(items, u)
	}
	return AdminUserPage{Items: items, Page: page, PageSize: pageSize, TotalItems: total}, nil
}

func (r *PostgresRepository) CreateUser(ctx context.Context, actorID uuid.UUID, email string, username *string, displayName string, role auth.Role, passwordHash *string) (AdminUser, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AdminUser{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	uid := uuid.New()
	var u AdminUser
	var roleStr string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (id, email, username, display_name, password_hash, role, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, TRUE)
		RETURNING id, email, username, display_name, role, is_active, (password_hash IS NOT NULL), FALSE, created_at, updated_at`,
		uid, email, username, displayName, passwordHash, string(role)).
		Scan(&u.ID, &u.Email, &u.Username, &u.DisplayName, &roleStr, &u.IsActive, &u.HasPassword, &u.HasGoogleLinked, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return AdminUser{}, ErrUserConflict
		}
		return AdminUser{}, err
	}
	u.Role = auth.Role(roleStr)

	meta, _ := json.Marshal(map[string]string{
		"email":        u.Email,
		"role":         string(u.Role),
		"has_password": fmt.Sprintf("%t", u.HasPassword),
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (id, actor_user_id, action, resource_type, resource_id, metadata)
		VALUES ($1, $2, 'admin.user.create', 'user', $3, $4)`,
		uuid.New(), actorID, u.ID.String(), meta); err != nil {
		return AdminUser{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return AdminUser{}, err
	}
	return u, nil
}

func (r *PostgresRepository) UpdateUser(ctx context.Context, actorID, userID uuid.UUID, input UpdateUserInput) (AdminUser, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return AdminUser{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var currentRole string
	var currentActive bool
	var currentDisplay string
	var currentUsername *string
	if err := tx.QueryRow(ctx, `
		SELECT role, is_active, display_name, username
		FROM users WHERE id = $1 FOR UPDATE`, userID).
		Scan(&currentRole, &currentActive, &currentDisplay, &currentUsername); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AdminUser{}, ErrUserNotFound
		}
		return AdminUser{}, err
	}

	nextRole := currentRole
	if input.Role != nil {
		nextRole = string(*input.Role)
	}
	nextActive := currentActive
	if input.IsActive != nil {
		nextActive = *input.IsActive
	}
	nextDisplay := currentDisplay
	if input.DisplayName != nil && strings.TrimSpace(*input.DisplayName) != "" {
		nextDisplay = strings.TrimSpace(*input.DisplayName)
	}
	nextUsername := currentUsername
	if input.Username != nil {
		trimmed := strings.TrimSpace(*input.Username)
		if trimmed == "" {
			nextUsername = nil
		} else {
			nextUsername = &trimmed
		}
	}

	// Guard against removing the last active admin.
	if currentRole == string(auth.RoleAdmin) && currentActive && (nextRole != string(auth.RoleAdmin) || !nextActive) {
		var otherAdmins int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM users
			WHERE role = 'admin' AND is_active = TRUE AND id <> $1`, userID).Scan(&otherAdmins); err != nil {
			return AdminUser{}, err
		}
		if otherAdmins == 0 {
			return AdminUser{}, ErrLastAdminProtection
		}
	}

	var u AdminUser
	var roleStr string
	err = tx.QueryRow(ctx, `
		UPDATE users
		SET role = $2, is_active = $3, display_name = $4, username = $5, updated_at = NOW()
		WHERE id = $1
		RETURNING id, email, username, display_name, role, is_active, (password_hash IS NOT NULL),
			EXISTS (SELECT 1 FROM user_identities ui WHERE ui.user_id = id AND ui.provider = 'google'),
			created_at, updated_at`,
		userID, nextRole, nextActive, nextDisplay, nextUsername).
		Scan(&u.ID, &u.Email, &u.Username, &u.DisplayName, &roleStr, &u.IsActive, &u.HasPassword, &u.HasGoogleLinked, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return AdminUser{}, ErrUserConflict
		}
		return AdminUser{}, err
	}
	u.Role = auth.Role(roleStr)

	if !nextActive {
		if _, err := tx.Exec(ctx, `UPDATE user_sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
			return AdminUser{}, err
		}
	}

	meta, _ := json.Marshal(map[string]string{
		"role":      string(u.Role),
		"is_active": fmt.Sprintf("%t", u.IsActive),
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (id, actor_user_id, action, resource_type, resource_id, metadata)
		VALUES ($1, $2, 'admin.user.update', 'user', $3, $4)`,
		uuid.New(), actorID, u.ID.String(), meta); err != nil {
		return AdminUser{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return AdminUser{}, err
	}
	return u, nil
}

func (r *PostgresRepository) ResetPassword(ctx context.Context, actorID, userID uuid.UUID, passwordHash string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	if _, err := tx.Exec(ctx, `UPDATE user_sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (id, actor_user_id, action, resource_type, resource_id, metadata)
		VALUES ($1, $2, 'admin.user.reset_password', 'user', $3, '{}'::jsonb)`,
		uuid.New(), actorID, userID.String()); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresRepository) ListAuditLogs(ctx context.Context, page, pageSize int) (AuditLogPage, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs`).Scan(&total); err != nil {
		return AuditLogPage{}, err
	}
	offset := (page - 1) * pageSize
	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.actor_user_id, u.email, a.action, a.resource_type, a.resource_id, a.metadata, a.created_at
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.actor_user_id
		ORDER BY a.created_at DESC
		LIMIT $1 OFFSET $2`, pageSize, offset)
	if err != nil {
		return AuditLogPage{}, err
	}
	defer rows.Close()

	items := []AuditLogEntry{}
	for rows.Next() {
		var entry AuditLogEntry
		var rawMeta []byte
		if err := rows.Scan(&entry.ID, &entry.ActorUserID, &entry.ActorEmail, &entry.Action, &entry.ResourceType, &entry.ResourceID, &rawMeta, &entry.CreatedAt); err != nil {
			return AuditLogPage{}, err
		}
		entry.Metadata = json.RawMessage(rawMeta)
		items = append(items, entry)
	}
	return AuditLogPage{Items: items, Page: page, PageSize: pageSize, TotalItems: total}, nil
}

func (r *PostgresRepository) ListWorkCenterAliases(ctx context.Context) ([]WorkCenterAlias, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT work_center_raw, canonical_work_center_key, updated_by, updated_at
		FROM work_center_aliases
		ORDER BY work_center_raw ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []WorkCenterAlias{}
	for rows.Next() {
		var a WorkCenterAlias
		if err := rows.Scan(&a.RawLabel, &a.CanonicalKey, &a.UpdatedBy, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

func (r *PostgresRepository) ReplaceWorkCenterAliases(ctx context.Context, actorID uuid.UUID, aliases []AliasMappingInput) ([]WorkCenterAlias, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM work_center_aliases`); err != nil {
		return nil, err
	}
	for _, a := range aliases {
		if _, err := tx.Exec(ctx, `
			INSERT INTO work_center_aliases (work_center_raw, canonical_work_center_key, updated_by, updated_at)
			VALUES ($1, $2, $3, NOW())`, a.RawLabel, a.CanonicalKey, actorID); err != nil {
			return nil, err
		}
	}

	meta, _ := json.Marshal(map[string]int{"alias_count": len(aliases)})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (id, actor_user_id, action, resource_type, resource_id, metadata)
		VALUES ($1, $2, 'admin.work_center_aliases.update', 'work_center_aliases', NULL, $3)`,
		uuid.New(), actorID, meta); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.ListWorkCenterAliases(ctx)
}

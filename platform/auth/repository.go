package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound           = errors.New("authentication record not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInactiveUser       = errors.New("user account is inactive")
	ErrInvalidSession     = errors.New("invalid or expired session")
	ErrInvalidProfile     = errors.New("invalid profile")
)

type User struct {
	ID           int
	Name         string
	Email        string
	Phone        string
	Timezone     string
	Language     string
	ProfileImage string
	PasswordHash string
	Active       bool
	Roles        []Role
}

type Role struct {
	Name        string
	Permissions []string
}

type Session struct {
	ID        int
	TokenHash string
	User      User
	ExpiresAt time.Time
	CreatedAt time.Time
}

type Repository struct {
	db      *sql.DB
	dialect string
}

func NewRepository(db *sql.DB, dialect string) *Repository {
	return &Repository{db: db, dialect: strings.ToLower(strings.TrimSpace(dialect))}
}

func (r *Repository) check() error {
	if r == nil || r.db == nil {
		return errors.New("authentication database is not configured")
	}
	return nil
}

func (r *Repository) bind(query string) string {
	if r.dialect != "postgres" && r.dialect != "pgx" {
		return query
	}
	var b strings.Builder
	n := 1
	for _, ch := range query {
		if ch == '?' {
			fmt.Fprintf(&b, "$%d", n)
			n++
		} else {
			b.WriteRune(ch)
		}
	}
	return b.String()
}

func (r *Repository) FindUserByID(ctx context.Context, userID int) (User, error) {
	if err := r.check(); err != nil { return User{}, err }
	return r.findUser(ctx, "u.id = ?", userID)
}

func (r *Repository) FindUserByEmail(ctx context.Context, email string) (User, error) {
	if err := r.check(); err != nil { return User{}, err }
	return r.findUser(ctx, "u.email = ?", email)
}

func (r *Repository) findUser(ctx context.Context, condition string, arg any) (User, error) {
	query := `SELECT u.id, u.name, u.email, u.phone, u.timezone, u.language,
		u.profile_image, u.password_hash, u.active
		FROM users u WHERE ` + condition
	var result User
	err := r.db.QueryRowContext(ctx, r.bind(query), arg).Scan(
		&result.ID, &result.Name, &result.Email, &result.Phone, &result.Timezone,
		&result.Language, &result.ProfileImage, &result.PasswordHash, &result.Active,
	)
	if errors.Is(err, sql.ErrNoRows) { return User{}, ErrNotFound }
	if err != nil { return User{}, fmt.Errorf("find user: %w", err) }
	result.Roles, err = r.userRoles(ctx, result.ID)
	if err != nil { return User{}, err }
	return result, nil
}

func (r *Repository) userRoles(ctx context.Context, userID int) ([]Role, error) {
	rows, err := r.db.QueryContext(ctx, r.bind(`SELECT r.name, r.permissions
		FROM roles r INNER JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = ? ORDER BY r.name`), userID)
	if err != nil { return nil, fmt.Errorf("load user roles: %w", err) }
	defer rows.Close()
	roles := make([]Role, 0)
	for rows.Next() {
		var role Role
		var permissions []byte
		if err := rows.Scan(&role.Name, &permissions); err != nil { return nil, fmt.Errorf("scan user role: %w", err) }
		if len(permissions) > 0 {
			if err := json.Unmarshal(permissions, &role.Permissions); err != nil { return nil, fmt.Errorf("decode role permissions: %w", err) }
		}
		if role.Permissions == nil { role.Permissions = []string{} }
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate user roles: %w", err) }
	return roles, nil
}

func (r *Repository) UpdatePasswordHash(ctx context.Context, userID int, passwordHash string) error {
	if err := r.check(); err != nil { return err }
	result, err := r.db.ExecContext(ctx, r.bind("UPDATE users SET password_hash = ? WHERE id = ?"), passwordHash, userID)
	if err != nil { return fmt.Errorf("update password hash: %w", err) }
	n, err := result.RowsAffected()
	if err != nil { return err }
	if n == 0 { return ErrNotFound }
	return nil
}

func (r *Repository) CreateSession(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error {
	if err := r.check(); err != nil { return err }
	_, err := r.db.ExecContext(ctx, r.bind("INSERT INTO sessions (token_hash, expires_at, created_at, user_sessions) VALUES (?, ?, ?, ?)"),
		tokenHash, expiresAt, time.Now().UTC(), userID)
	if err != nil { return fmt.Errorf("create session: %w", err) }
	return nil
}

func (r *Repository) FindSessionByTokenHash(ctx context.Context, tokenHash string) (Session, error) {
	if err := r.check(); err != nil { return Session{}, err }
	var result Session
	var userID int
	err := r.db.QueryRowContext(ctx, r.bind("SELECT id, token_hash, expires_at, created_at, user_sessions FROM sessions WHERE token_hash = ?"), tokenHash).
		Scan(&result.ID, &result.TokenHash, &result.ExpiresAt, &result.CreatedAt, &userID)
	if errors.Is(err, sql.ErrNoRows) { return Session{}, ErrNotFound }
	if err != nil { return Session{}, fmt.Errorf("find session: %w", err) }
	var userID int
	err = r.db.QueryRowContext(ctx, r.bind("SELECT user_sessions FROM sessions WHERE id = ?"), result.ID).Scan(&userID)
	if err != nil { return Session{}, fmt.Errorf("load session user ID: %w", err) }
	result.User, err = r.FindUserByID(ctx, userID)
	if err != nil { return Session{}, fmt.Errorf("load session user: %w", err) }
	return result, nil
}

// RefreshSessionExpiry extends an active session's idle expiry without extending its absolute lifetime.
func (r *Repository) RefreshSessionExpiry(ctx context.Context, tokenHash string, now, expiresAt time.Time) error {
	if err := r.check(); err != nil { return err }
	result, err := r.db.ExecContext(ctx, r.bind("UPDATE sessions SET expires_at = ? WHERE token_hash = ? AND expires_at > ?"), expiresAt, tokenHash, now)
	if err != nil { return fmt.Errorf("refresh session expiry: %w", err) }
	n, err := result.RowsAffected()
	if err != nil { return err }
	if n == 0 { return ErrNotFound }
	return nil
}

// ListActiveUserSessions returns only unexpired sessions owned by the user.
func (r *Repository) ListActiveUserSessions(ctx context.Context, userID int, now time.Time) ([]Session, error) {
	if err := r.check(); err != nil { return nil, err }
	if userID <= 0 { return nil, errors.New("valid user ID is required") }
	rows, err := r.db.QueryContext(ctx, r.bind("SELECT id, expires_at, created_at FROM sessions WHERE user_sessions = ? AND expires_at > ? ORDER BY created_at DESC"), userID, now)
	if err != nil { return nil, fmt.Errorf("list active user sessions: %w", err) }
	defer rows.Close()
	result := make([]Session, 0)
	for rows.Next() {
		var item Session
		if err := rows.Scan(&item.ID, &item.ExpiresAt, &item.CreatedAt); err != nil { return nil, fmt.Errorf("scan active session: %w", err) }
		result = append(result, item)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate active sessions: %w", err) }
	return result, nil
}

func (r *Repository) DeleteSessionForUser(ctx context.Context, userID, sessionID int) error {
	if err := r.check(); err != nil { return err }
	if userID <= 0 || sessionID <= 0 { return errors.New("valid user and session IDs are required") }
	result, err := r.db.ExecContext(ctx, r.bind("DELETE FROM sessions WHERE id = ? AND user_sessions = ?"), sessionID, userID)
	if err != nil { return fmt.Errorf("revoke session: %w", err) }
	n, err := result.RowsAffected()
	if err != nil { return err }
	if n == 0 { return ErrNotFound }
	return nil
}

func (r *Repository) DeleteSessionByTokenHash(ctx context.Context, tokenHash string) error {
	if err := r.check(); err != nil { return err }
	result, err := r.db.ExecContext(ctx, r.bind("DELETE FROM sessions WHERE token_hash = ?"), tokenHash)
	if err != nil { return fmt.Errorf("delete session: %w", err) }
	n, err := result.RowsAffected()
	if err != nil { return err }
	if n == 0 { return ErrNotFound }
	return nil
}

func (r *Repository) DeleteUserSessions(ctx context.Context, userID int) error {
	if err := r.check(); err != nil { return err }
	_, err := r.db.ExecContext(ctx, r.bind("DELETE FROM sessions WHERE user_sessions = ?"), userID)
	if err != nil { return fmt.Errorf("delete user sessions: %w", err) }
	return nil
}

// UpdateProfile changes only self-service profile fields and returns the refreshed user.
func (r *Repository) UpdateProfile(ctx context.Context, userID int, request UpdateProfileRequest) (User, error) {
	if err := r.check(); err != nil { return User{}, err }
	if userID <= 0 { return User{}, errors.New("valid user ID is required") }
	result, err := r.db.ExecContext(ctx, r.bind(`UPDATE users SET name = ?, phone = ?, timezone = ?,
		language = ?, profile_image = ? WHERE id = ?`),
		request.Name, request.Phone, request.Timezone, request.Language, request.ProfileImage, userID)
	if err != nil { return User{}, fmt.Errorf("update user profile: %w", err) }
	n, err := result.RowsAffected()
	if err != nil { return User{}, err }
	if n == 0 { return User{}, ErrNotFound }
	return r.FindUserByID(ctx, userID)
}

// UpdatePasswordAndRevokeSessions changes the password and revokes all existing sessions atomically.
func (r *Repository) UpdatePasswordAndRevokeSessions(ctx context.Context, userID int, passwordHash string) error {
	if err := r.check(); err != nil { return err }
	if userID <= 0 { return errors.New("valid user ID is required") }
	if passwordHash == "" { return errors.New("password hash is required") }
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil { return fmt.Errorf("begin password change transaction: %w", err) }
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, r.bind("UPDATE users SET password_hash = ? WHERE id = ?"), passwordHash, userID)
	if err != nil { return fmt.Errorf("update password hash: %w", err) }
	n, err := result.RowsAffected()
	if err != nil { return err }
	if n == 0 { return ErrNotFound }
	if _, err := tx.ExecContext(ctx, r.bind("DELETE FROM sessions WHERE user_sessions = ?"), userID); err != nil {
		return fmt.Errorf("revoke user sessions: %w", err)
	}
	if err := tx.Commit(); err != nil { return fmt.Errorf("commit password change: %w", err) }
	return nil
}

package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/session"
	"github.com/incurl/nodra-desk/ent/role"
	"github.com/incurl/nodra-desk/ent/user"
)

var (
	ErrNotFound           = errors.New("authentication record not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInactiveUser       = errors.New("user account is inactive")
	ErrInvalidSession     = errors.New("invalid or expired session")
)

type User struct {
	ID           int
	Email        string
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
}

type Repository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) ListRoles(ctx context.Context) ([]Role, error) {
	if r == nil || r.client == nil { return nil, errors.New("authentication database is not configured") }
	records, err := r.client.Role.Query().Order(ent.Asc(role.FieldName)).All(ctx)
	if err != nil { return nil, fmt.Errorf("list roles: %w", err) }
	result := make([]Role, 0, len(records))
	for _, record := range records { result = append(result, Role{Name: record.Name, Permissions: record.Permissions}) }
	return result, nil
}

func (r *Repository) FindUserByID(
	ctx context.Context,
	userID int,
) (User, error) {
	if r == nil || r.client == nil {
		return User{}, errors.New("authentication database is not configured")
	}

	record, err := r.client.User.
		Query().
		Where(user.IDEQ(userID)).
		WithRoles().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("find user by ID: %w", err)
	}

	return mapUser(record), nil
}

func (r *Repository) FindUserByEmail(
	ctx context.Context,
	email string,
) (User, error) {
	if r == nil || r.client == nil {
		return User{}, errors.New("authentication database is not configured")
	}

	record, err := r.client.User.
		Query().
		Where(user.EmailEQ(email)).
		WithRoles().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("find user by email: %w", err)
	}

	return mapUser(record), nil
}

func (r *Repository) UpdatePasswordHash(
	ctx context.Context,
	userID int,
	passwordHash string,
) error {
	if r == nil || r.client == nil {
		return errors.New("authentication database is not configured")
	}

	_, err := r.client.User.
		UpdateOneID(userID).
		SetPasswordHash(passwordHash).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return ErrNotFound
		}
		return fmt.Errorf("update password hash: %w", err)
	}

	return nil
}

func (r *Repository) CreateSession(
	ctx context.Context,
	userID int,
	tokenHash string,
	expiresAt time.Time,
) error {
	if r == nil || r.client == nil {
		return errors.New("authentication database is not configured")
	}

	_, err := r.client.Session.
		Create().
		SetTokenHash(tokenHash).
		SetExpiresAt(expiresAt).
		SetUserID(userID).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

func (r *Repository) FindSessionByTokenHash(
	ctx context.Context,
	tokenHash string,
) (Session, error) {
	if r == nil || r.client == nil {
		return Session{}, errors.New("authentication database is not configured")
	}

	record, err := r.client.Session.
		Query().
		Where(session.TokenHashEQ(tokenHash)).
		WithUser(func(query *ent.UserQuery) {
			query.WithRoles()
		}).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return Session{}, ErrNotFound
		}
		return Session{}, fmt.Errorf("find session: %w", err)
	}

	if record.Edges.User == nil {
		return Session{}, errors.New("session has no associated user")
	}

	return Session{
		ID:        record.ID,
		TokenHash: record.TokenHash,
		User:      mapUser(record.Edges.User),
		ExpiresAt: record.ExpiresAt,
	}, nil
}

func (r *Repository) DeleteSessionByTokenHash(
	ctx context.Context,
	tokenHash string,
) error {
	if r == nil || r.client == nil {
		return errors.New("authentication database is not configured")
	}

	deleted, err := r.client.Session.
		Delete().
		Where(session.TokenHashEQ(tokenHash)).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	if deleted == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *Repository) DeleteUserSessions(
	ctx context.Context,
	userID int,
) error {
	if r == nil || r.client == nil {
		return errors.New("authentication database is not configured")
	}

	_, err := r.client.Session.
		Delete().
		Where(session.HasUserWith(user.IDEQ(userID))).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete user sessions: %w", err)
	}

	return nil
}

func mapUser(record *ent.User) User {
	result := User{
		ID:           record.ID,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		Active:       record.Active,
		Roles:        make([]Role, 0, len(record.Edges.Roles)),
	}

	for _, assignedRole := range record.Edges.Roles {
		result.Roles = append(result.Roles, Role{
			Name:        assignedRole.Name,
			Permissions: assignedRole.Permissions,
		})
	}

	return result
}

// UpdatePasswordAndRevokeSessions changes the password and revokes all
// existing sessions in one database transaction.
func (r *Repository) UpdatePasswordAndRevokeSessions(
	ctx context.Context,
	userID int,
	passwordHash string,
) error {
	if r == nil || r.client == nil {
		return errors.New("authentication database is not configured")
	}

	if userID <= 0 {
		return errors.New("valid user ID is required")
	}

	if passwordHash == "" {
		return errors.New("password hash is required")
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin password change transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.User.
		UpdateOneID(userID).
		SetPasswordHash(passwordHash).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return ErrNotFound
		}
		return fmt.Errorf("update password hash: %w", err)
	}

	_, err = tx.Session.
		Delete().
		Where(session.HasUserWith(user.IDEQ(userID))).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("revoke user sessions: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password change: %w", err)
	}

	return nil
}

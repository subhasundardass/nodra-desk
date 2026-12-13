package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Login authenticates a user and creates a database-backed session.
func (s *Service) Login(ctx context.Context, request LoginRequest) (LoginResponse, error) {
	if s == nil || s.repo == nil {
		return LoginResponse{}, errors.New("authentication service is not configured")
	}

	email := strings.ToLower(strings.TrimSpace(request.Email))
	if email == "" || request.Password == "" {
		return LoginResponse{}, ErrInvalidCredentials
	}

	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return LoginResponse{}, ErrInvalidCredentials
		}
		return LoginResponse{}, fmt.Errorf("find user: %w", err)
	}

	valid, err := VerifyPassword(request.Password, user.PasswordHash)
	if err != nil || !valid {
		return LoginResponse{}, ErrInvalidCredentials
	}

	if !user.Active {
		return LoginResponse{}, ErrInactiveUser
	}

	token, err := GenerateSessionToken()
	if err != nil {
		return LoginResponse{}, err
	}

	tokenHash, err := HashSessionToken(token)
	if err != nil {
		return LoginResponse{}, err
	}

	expiresAt := NewSessionExpiry(time.Now())

	if err := s.repo.CreateSession(ctx, user.ID, tokenHash, expiresAt); err != nil {
		return LoginResponse{}, fmt.Errorf("create session: %w", err)
	}

	return LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      toUserDTO(user),
	}, nil
}

// Authenticate validates a session and returns its current database identity.
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	if s == nil || s.repo == nil {
		return User{}, errors.New("authentication service is not configured")
	}

	tokenHash, err := HashSessionToken(token)
	if err != nil {
		return User{}, ErrInvalidSession
	}

	session, err := s.repo.FindSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return User{}, ErrInvalidSession
		}
		return User{}, fmt.Errorf("find session: %w", err)
	}

	if !session.ExpiresAt.After(time.Now()) {
		_ = s.repo.DeleteSessionByTokenHash(ctx, tokenHash)
		return User{}, ErrInvalidSession
	}

	if !session.User.Active {
		_ = s.repo.DeleteSessionByTokenHash(ctx, tokenHash)
		return User{}, ErrInvalidSession
	}

	return session.User, nil
}

// CurrentSession returns the authenticated user's current session information.
func (s *Service) CurrentSession(ctx context.Context, token string) (SessionDTO, error) {
	user, err := s.Authenticate(ctx, token)
	if err != nil {
		return SessionDTO{}, err
	}

	tokenHash, err := HashSessionToken(token)
	if err != nil {
		return SessionDTO{}, ErrInvalidSession
	}

	session, err := s.repo.FindSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return SessionDTO{}, ErrInvalidSession
		}
		return SessionDTO{}, fmt.Errorf("find session: %w", err)
	}

	return SessionDTO{
		User:      toUserDTO(user),
		ExpiresAt: session.ExpiresAt,
	}, nil
}

// Logout revokes the supplied session.
func (s *Service) Logout(ctx context.Context, token string) error {
	if s == nil || s.repo == nil {
		return errors.New("authentication service is not configured")
	}

	tokenHash, err := HashSessionToken(token)
	if err != nil {
		return ErrInvalidSession
	}

	err = s.repo.DeleteSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidSession
		}
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

// ChangePassword updates the password and revokes all existing user sessions.
func (s *Service) ChangePassword(
	ctx context.Context,
	userID int,
	request ChangePasswordRequest,
) error {
	if s == nil || s.repo == nil {
		return errors.New("authentication service is not configured")
	}

	if userID <= 0 {
		return errors.New("valid user ID is required")
	}

	if request.CurrentPassword == "" || request.NewPassword == "" {
		return errors.New("current and new passwords are required")
	}

	if request.CurrentPassword == request.NewPassword {
		return errors.New("new password must be different")
	}

	// The caller must obtain the authenticated user's identity from
	// Authenticate, not from an untrusted request body.
	user, err := s.findUserForPasswordChange(ctx, userID)
	if err != nil {
		return err
	}

	valid, err := VerifyPassword(request.CurrentPassword, user.PasswordHash)
	if err != nil || !valid {
		return ErrInvalidCredentials
	}

	newHash, err := HashPassword(request.NewPassword)
	if err != nil {
		return err
	}

	if err := s.repo.UpdatePasswordHash(ctx, userID, newHash); err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	if err := s.repo.DeleteUserSessions(ctx, userID); err != nil {
		return fmt.Errorf("revoke user sessions: %w", err)
	}

	return nil
}

func (s *Service) findUserForPasswordChange(ctx context.Context, userID int) (User, error) {
	// The repository currently exposes email lookup only. A dedicated
	// user-ID lookup will be added to the repository contract.
	return User{}, errors.New("password change repository lookup is not implemented")
}

func toUserDTO(user User) UserDTO {
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}

	return UserDTO{
		ID:    user.ID,
		Email: user.Email,
		Roles: roles,
	}
}

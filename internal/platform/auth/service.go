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

// ListRoles returns the configured application roles.
func (s *Service) ListRoles(ctx context.Context) ([]Role, error) {
	if err := s.checkRepository(); err != nil { return nil, err }
	return s.repo.ListRoles(ctx)
}

// Login authenticates a user and creates a database-backed session.
func (s *Service) Login(ctx context.Context, request LoginRequest) (LoginResponse, error) {
	if err := s.checkRepository(); err != nil {
		return LoginResponse{}, err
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
		return LoginResponse{}, fmt.Errorf("generate session token: %w", err)
	}

	tokenHash, err := HashSessionToken(token)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("hash session token: %w", err)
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
	if err := s.checkRepository(); err != nil {
		return User{}, err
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

	if !session.ExpiresAt.After(time.Now()) || !session.User.Active {
		// Best-effort cleanup of expired or inactive sessions.
		_ = s.repo.DeleteSessionByTokenHash(ctx, tokenHash)
		return User{}, ErrInvalidSession
	}

	return session.User, nil
}

// CurrentSession returns the authenticated user's current session.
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
		return SessionDTO{}, fmt.Errorf("find current session: %w", err)
	}

	return SessionDTO{
		User:      toUserDTO(user),
		ExpiresAt: session.ExpiresAt,
	}, nil
}

// Logout revokes the supplied session.
func (s *Service) Logout(ctx context.Context, token string) error {
	if err := s.checkRepository(); err != nil {
		return err
	}

	tokenHash, err := HashSessionToken(token)
	if err != nil {
		return ErrInvalidSession
	}

	if err := s.repo.DeleteSessionByTokenHash(ctx, tokenHash); err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidSession
		}
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

// ChangePassword verifies the current password, updates the password,
// and revokes every session belonging to the user.
func (s *Service) ChangePassword(
	ctx context.Context,
	userID int,
	request ChangePasswordRequest,
) error {
	if err := s.checkRepository(); err != nil {
		return err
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

	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidCredentials
		}
		return fmt.Errorf("find user for password change: %w", err)
	}

	if !user.Active {
		return ErrInactiveUser
	}

	valid, err := VerifyPassword(request.CurrentPassword, user.PasswordHash)
	if err != nil || !valid {
		return ErrInvalidCredentials
	}

	newHash, err := HashPassword(request.NewPassword)
	if err != nil {
		return err
	}

	if err := s.repo.UpdatePasswordAndRevokeSessions(ctx, userID, newHash); err != nil {
		return fmt.Errorf("change password: %w", err)
	}

	return nil
}

func (s *Service) checkRepository() error {
	if s == nil || s.repo == nil {
		return errors.New("authentication service is not configured")
	}
	return nil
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

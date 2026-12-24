package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/incurl/nodra-desk/ent"
	entrole "github.com/incurl/nodra-desk/ent/role"
	"github.com/incurl/nodra-desk/ent/session"
	"github.com/incurl/nodra-desk/ent/user"
)

var (
	ErrPermissionDenied  = errors.New("permission denied")
	ErrConflict          = errors.New("resource conflict")
	ErrRoleInUse         = errors.New("role is assigned to users")
	ErrProtectedRole     = errors.New("the Administrator role cannot be deleted")
	ErrLastAdministrator = errors.New("at least one active Administrator must remain")
	ErrInvalidRole       = errors.New("invalid role or permission assignment")
)

type CreateUserRequest struct {
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	Phone    string   `json:"phone"`
	Timezone string   `json:"timezone"`
	Language string   `json:"language"`
	Roles    []string `json:"roles"`
}

type UpdateUserRequest struct {
	Name         string   `json:"name"`
	Email        string   `json:"email"`
	Phone        string   `json:"phone"`
	Timezone     string   `json:"timezone"`
	Language     string   `json:"language"`
	ProfileImage string   `json:"profile_image"`
	Active       *bool    `json:"active"`
	Roles        []string `json:"roles"`
}

type CreateRoleRequest struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

type UpdateRoleRequest struct {
	Permissions []string `json:"permissions"`
}

type RoleDTO struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	UserCount   int      `json:"user_count"`
}

var (
	adminRoleNamePattern       = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 _-]{0,63}$`)
	permissionResourcePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,127}$`)
)

func (s *Service) requireAdministrator(ctx context.Context, token string) (User, error) {
	current, err := s.Authenticate(ctx, token)
	if err != nil {
		return User{}, err
	}
	if !hasRole(current.Roles, "Administrator") {
		return User{}, ErrPermissionDenied
	}
	return current, nil
}

func (s *Service) ListUsers(ctx context.Context, token string) ([]UserDTO, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return nil, err
	}
	if err := s.checkRepository(); err != nil {
		return nil, err
	}
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]UserDTO, 0, len(users))
	for _, record := range users {
		result = append(result, toUserDTO(record))
	}
	return result, nil
}

func (s *Service) CreateUser(ctx context.Context, token string, request CreateUserRequest) (UserDTO, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return UserDTO{}, err
	}
	if err := s.checkRepository(); err != nil {
		return UserDTO{}, err
	}
	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.Phone = strings.TrimSpace(request.Phone)
	request.Timezone = strings.TrimSpace(request.Timezone)
	request.Language = strings.TrimSpace(request.Language)
	if request.Timezone == "" { request.Timezone = "UTC" }
	if request.Language == "" { request.Language = "en" }
	if err := validateAdminUser(request.Name, request.Email, request.Timezone, request.Language); err != nil {
		return UserDTO{}, err
	}
	passwordHash, err := HashPassword(request.Password)
	if err != nil {
		return UserDTO{}, err
	}
	created, err := s.repo.CreateUser(ctx, request, passwordHash)
	if err != nil {
		return UserDTO{}, err
	}
	return toUserDTO(created), nil
}

func (s *Service) UpdateUser(ctx context.Context, token string, userID int, request UpdateUserRequest) (UserDTO, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return UserDTO{}, err
	}
	if err := s.checkRepository(); err != nil {
		return UserDTO{}, err
	}
	if userID <= 0 { return UserDTO{}, errors.New("valid user ID is required") }
	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.Phone = strings.TrimSpace(request.Phone)
	request.Timezone = strings.TrimSpace(request.Timezone)
	request.Language = strings.TrimSpace(request.Language)
	request.ProfileImage = strings.TrimSpace(request.ProfileImage)
	if request.Timezone == "" { request.Timezone = "UTC" }
	if request.Language == "" { request.Language = "en" }
	if err := validateAdminUser(request.Name, request.Email, request.Timezone, request.Language); err != nil {
		return UserDTO{}, err
	}
	if len(request.Roles) == 0 { return UserDTO{}, fmt.Errorf("%w: at least one role is required", ErrInvalidRole) }
	if request.ProfileImage != "" {
		imageURL, err := url.ParseRequestURI(request.ProfileImage)
		if err != nil || imageURL.Host == "" || (imageURL.Scheme != "https" && imageURL.Scheme != "http") {
			return UserDTO{}, errors.New("profile image must be an absolute HTTP or HTTPS URL")
		}
	}
	current, err := s.repo.FindUserByID(ctx, userID)
	if err != nil { return UserDTO{}, err }
	active := current.Active
	if request.Active != nil { active = *request.Active }
	request.Active = &active
	wasAdministrator := hasRole(current.Roles, "Administrator") && current.Active
	remainsAdministrator := active && containsRoleName(request.Roles, "Administrator")
	if wasAdministrator && !remainsAdministrator {
		count, countErr := s.repo.CountActiveAdministrators(ctx)
		if countErr != nil { return UserDTO{}, countErr }
		if count <= 1 { return UserDTO{}, ErrLastAdministrator }
	}
	updated, err := s.repo.UpdateUser(ctx, userID, request)
	if err != nil { return UserDTO{}, err }
	return toUserDTO(updated), nil
}

func (s *Service) ListRoles(ctx context.Context, token string) ([]RoleDTO, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil { return nil, err }
	if err := s.checkRepository(); err != nil { return nil, err }
	return s.repo.ListRoles(ctx)
}

func (s *Service) CreateRole(ctx context.Context, token string, request CreateRoleRequest) (RoleDTO, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil { return RoleDTO{}, err }
	if err := s.checkRepository(); err != nil { return RoleDTO{}, err }
	request.Name = strings.TrimSpace(request.Name)
	if !adminRoleNamePattern.MatchString(request.Name) {
		return RoleDTO{}, fmt.Errorf("%w: role name is invalid", ErrInvalidRole)
	}
	permissions, err := validateRolePermissions(request.Permissions)
	if err != nil { return RoleDTO{}, err }
	return s.repo.CreateRole(ctx, request.Name, permissions)
}

func (s *Service) UpdateRole(ctx context.Context, token, name string, request UpdateRoleRequest) (RoleDTO, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil { return RoleDTO{}, err }
	if err := s.checkRepository(); err != nil { return RoleDTO{}, err }
	name = strings.TrimSpace(name)
	if name == "" { return RoleDTO{}, fmt.Errorf("%w: role name is required", ErrInvalidRole) }
	permissions, err := validateRolePermissions(request.Permissions)
	if err != nil { return RoleDTO{}, err }
	return s.repo.UpdateRolePermissions(ctx, name, permissions)
}

func (s *Service) DeleteRole(ctx context.Context, token, name string) error {
	if _, err := s.requireAdministrator(ctx, token); err != nil { return err }
	if err := s.checkRepository(); err != nil { return err }
	return s.repo.DeleteRole(ctx, strings.TrimSpace(name))
}

func validateAdminUser(name, email, timezone, language string) error {
	if name == "" || len(name) > 120 { return errors.New("name is required and must be 120 characters or fewer") }
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email { return errors.New("a valid email address is required") }
	if _, err := time.LoadLocation(timezone); err != nil { return errors.New("timezone must be a valid IANA timezone") }
	if !languageTagPattern.MatchString(language) { return errors.New("language must be a valid language tag") }
	return nil
}

func validateRolePermissions(values []string) ([]string, error) {
	if len(values) > 512 { return nil, fmt.Errorf("%w: no more than 512 grants are allowed", ErrInvalidRole) }
	actions := map[string]bool{"read": true, "create": true, "update": true, "delete": true, "submit": true, "cancel": true}
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		resource, action, ok := strings.Cut(value, ":")
		if !ok || !permissionResourcePattern.MatchString(resource) || !actions[action] || seen[value] {
			return nil, fmt.Errorf("%w: invalid or duplicate grant %q", ErrInvalidRole, value)
		}
		seen[value] = true
		result = append(result, value)
	}
	return result, nil
}

func hasRole(roles []Role, name string) bool {
	for _, assigned := range roles { if assigned.Name == name { return true } }
	return false
}

func containsRoleName(roles []string, name string) bool {
	for _, assigned := range roles { if strings.TrimSpace(assigned) == name { return true } }
	return false
}

func (r *Repository) resolveRoles(ctx context.Context, names []string) ([]*ent.Role, error) {
	if len(names) == 0 { return nil, fmt.Errorf("%w: at least one role is required", ErrInvalidRole) }
	unique := make(map[string]bool, len(names))
	clean := make([]string, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || unique[name] { return nil, fmt.Errorf("%w: role names must be non-empty and unique", ErrInvalidRole) }
		unique[name] = true
		clean = append(clean, name)
	}
	records, err := r.client.Role.Query().Where(entrole.NameIn(clean...)).All(ctx)
	if err != nil { return nil, fmt.Errorf("resolve assigned roles: %w", err) }
	if len(records) != len(clean) { return nil, fmt.Errorf("%w: one or more assigned roles do not exist", ErrInvalidRole) }
	return records, nil
}

func (r *Repository) ListUsers(ctx context.Context) ([]User, error) {
	if r == nil || r.client == nil { return nil, errors.New("authentication database is not configured") }
	records, err := r.client.User.Query().WithRoles().All(ctx)
	if err != nil { return nil, fmt.Errorf("list users: %w", err) }
	result := make([]User, 0, len(records))
	for _, record := range records { result = append(result, mapUser(record)) }
	return result, nil
}

func (r *Repository) CreateUser(ctx context.Context, request CreateUserRequest, passwordHash string) (User, error) {
	if r == nil || r.client == nil { return User{}, errors.New("authentication database is not configured") }
	roles, err := r.resolveRoles(ctx, request.Roles)
	if err != nil { return User{}, err }
	record, err := r.client.User.Create().SetName(request.Name).SetEmail(request.Email).
		SetPhone(request.Phone).SetTimezone(request.Timezone).SetLanguage(request.Language).
		SetPasswordHash(passwordHash).SetActive(true).AddRoles(roles...).Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) { return User{}, ErrConflict }
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return r.FindUserByID(ctx, record.ID)
}

func (r *Repository) UpdateUser(ctx context.Context, userID int, request UpdateUserRequest) (User, error) {
	if r == nil || r.client == nil { return User{}, errors.New("authentication database is not configured") }
	roles, err := r.resolveRoles(ctx, request.Roles)
	if err != nil { return User{}, err }
	tx, err := r.client.Tx(ctx)
	if err != nil { return User{}, fmt.Errorf("begin user update: %w", err) }
	defer tx.Rollback()
	_, err = tx.User.UpdateOneID(userID).SetName(request.Name).SetEmail(request.Email).
		SetPhone(request.Phone).SetTimezone(request.Timezone).SetLanguage(request.Language).
		SetProfileImage(request.ProfileImage).SetActive(*request.Active).ClearRoles().AddRoles(roles...).Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) { return User{}, ErrNotFound }
		if ent.IsConstraintError(err) { return User{}, ErrConflict }
		return User{}, fmt.Errorf("update user: %w", err)
	}
	if !*request.Active {
		if _, err := tx.Session.Delete().Where(session.HasUserWith(user.IDEQ(userID))).Exec(ctx); err != nil {
			return User{}, fmt.Errorf("revoke deactivated user sessions: %w", err)
		}
	}
	if err := tx.Commit(); err != nil { return User{}, fmt.Errorf("commit user update: %w", err) }
	return r.FindUserByID(ctx, userID)
}

func (r *Repository) CountActiveAdministrators(ctx context.Context) (int, error) {
	if r == nil || r.client == nil { return 0, errors.New("authentication database is not configured") }
	count, err := r.client.Role.Query().Where(entrole.NameEQ("Administrator")).QueryUsers().Where(user.ActiveEQ(true)).Count(ctx)
	if err != nil { return 0, fmt.Errorf("count active administrators: %w", err) }
	return count, nil
}

func (r *Repository) ListRoles(ctx context.Context) ([]RoleDTO, error) {
	if r == nil || r.client == nil { return nil, errors.New("authentication database is not configured") }
	records, err := r.client.Role.Query().WithUsers().All(ctx)
	if err != nil { return nil, fmt.Errorf("list roles: %w", err) }
	result := make([]RoleDTO, 0, len(records))
	for _, record := range records {
		permissions := append([]string{}, record.Permissions...)\n\t\tresult = append(result, RoleDTO{Name: record.Name, Permissions: permissions, UserCount: len(record.Edges.Users)})
	}
	return result, nil
}

func (r *Repository) CreateRole(ctx context.Context, name string, permissions []string) (RoleDTO, error) {
	if r == nil || r.client == nil { return RoleDTO{}, errors.New("authentication database is not configured") }
	record, err := r.client.Role.Create().SetName(name).SetPermissions(permissions).Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) { return RoleDTO{}, ErrConflict }
		return RoleDTO{}, fmt.Errorf("create role: %w", err)
	}
	return RoleDTO{Name: record.Name, Permissions: append([]string{}, record.Permissions...)}, nil
}

func (r *Repository) UpdateRolePermissions(ctx context.Context, name string, permissions []string) (RoleDTO, error) {
	if r == nil || r.client == nil { return RoleDTO{}, errors.New("authentication database is not configured") }
	record, err := r.client.Role.Query().Where(entrole.NameEQ(name)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) { return RoleDTO{}, ErrNotFound }
		return RoleDTO{}, fmt.Errorf("find role: %w", err)
	}
	if _, err := r.client.Role.UpdateOneID(record.ID).SetPermissions(permissions).Save(ctx); err != nil {
		return RoleDTO{}, fmt.Errorf("update role permissions: %w", err)
	}
	return r.roleSummary(ctx, name)
}

func (r *Repository) roleSummary(ctx context.Context, name string) (RoleDTO, error) {
	record, err := r.client.Role.Query().Where(entrole.NameEQ(name)).WithUsers().Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) { return RoleDTO{}, ErrNotFound }
		return RoleDTO{}, err
	}
	return RoleDTO{Name: record.Name, Permissions: append([]string{}, record.Permissions...), UserCount: len(record.Edges.Users)}, nil
}

func (r *Repository) DeleteRole(ctx context.Context, name string) error {
	if r == nil || r.client == nil { return errors.New("authentication database is not configured") }
	if name == "Administrator" { return ErrProtectedRole }
	tx, err := r.client.Tx(ctx)
	if err != nil { return fmt.Errorf("begin role deletion: %w", err) }
	defer tx.Rollback()
	record, err := tx.Role.Query().Where(entrole.NameEQ(name)).WithUsers().Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) { return ErrNotFound }
		return fmt.Errorf("find role: %w", err)
	}
	if len(record.Edges.Users) > 0 { return ErrRoleInUse }
	if err := tx.Role.DeleteOneID(record.ID).Exec(ctx); err != nil { return fmt.Errorf("delete role: %w", err) }
	if err := tx.Commit(); err != nil { return fmt.Errorf("commit role deletion: %w", err) }
	return nil
}

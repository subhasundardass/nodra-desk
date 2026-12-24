package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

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

func (r *Repository) resolveRoles(ctx context.Context, names []string) ([]int, error) {
	if len(names) == 0 { return nil, fmt.Errorf("%w: at least one role is required", ErrInvalidRole) }
	unique := make(map[string]bool, len(names))
	ids := make([]int, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || unique[name] { return nil, fmt.Errorf("%w: role names must be non-empty and unique", ErrInvalidRole) }
		unique[name] = true
		var id int
		if err := r.db.QueryRowContext(ctx, r.bind("SELECT id FROM roles WHERE name = ?"), name).Scan(&id); err != nil {
			if errors.Is(err, sql.ErrNoRows) { return nil, fmt.Errorf("%w: role %q does not exist", ErrInvalidRole, name) }
			return nil, fmt.Errorf("resolve assigned role %q: %w", name, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *Repository) ListUsers(ctx context.Context) ([]User, error) {
	if err := r.check(); err != nil { return nil, err }
	rows, err := r.db.QueryContext(ctx, "SELECT id FROM users ORDER BY name, id")
	if err != nil { return nil, fmt.Errorf("list users: %w", err) }
	defer rows.Close()
	ids := make([]int, 0)
	for rows.Next() { var id int; if err := rows.Scan(&id); err != nil { return nil, err }; ids = append(ids, id) }
	if err := rows.Err(); err != nil { return nil, err }
	if err := rows.Close(); err != nil { return nil, fmt.Errorf("close user list rows: %w", err) }
	result := make([]User, 0, len(ids))
	for _, id := range ids { item, err := r.FindUserByID(ctx, id); if err != nil { return nil, err }; result = append(result, item) }
	return result, nil
}

func (r *Repository) CreateUser(ctx context.Context, request CreateUserRequest, passwordHash string) (User, error) {
	if err := r.check(); err != nil { return User{}, err }
	roleIDs, err := r.resolveRoles(ctx, request.Roles)
	if err != nil { return User{}, err }
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil { return User{}, fmt.Errorf("begin user creation: %w", err) }
	defer tx.Rollback()
	var id64 int64
	if r.dialect == "postgres" || r.dialect == "pgx" {
		err = tx.QueryRowContext(ctx, `INSERT INTO users (name,email,phone,timezone,language,profile_image,password_hash,active,created_at)
			VALUES ($1,$2,$3,$4,$5,'',$6,TRUE,$7) RETURNING id`,
			request.Name, request.Email, request.Phone, request.Timezone, request.Language, passwordHash, time.Now().UTC()).Scan(&id64)
	} else {
		var result sql.Result
		result, err = tx.ExecContext(ctx, r.bind("INSERT INTO users (name,email,phone,timezone,language,profile_image,password_hash,active,created_at) VALUES (?,?,?,?,?,?,?,?,?)"), request.Name, request.Email, request.Phone, request.Timezone, request.Language, "", passwordHash, true, time.Now().UTC())
		if err == nil { id64, err = result.LastInsertId() }
	}
	if err != nil {
		if isAuthConstraintError(err) { return User{}, ErrConflict }
		return User{}, fmt.Errorf("create user: %w", err)
	}
	for _, roleID := range roleIDs {
		if _, err := tx.ExecContext(ctx, r.bind("INSERT INTO user_roles (user_id,role_id) VALUES (?,?)"), id64, roleID); err != nil { return User{}, fmt.Errorf("assign user role: %w", err) }
	}
	if err := tx.Commit(); err != nil { return User{}, fmt.Errorf("commit user creation: %w", err) }
	return r.FindUserByID(ctx, int(id64))
}

func (r *Repository) UpdateUser(ctx context.Context, userID int, request UpdateUserRequest) (User, error) {
	if err := r.check(); err != nil { return User{}, err }
	roleIDs, err := r.resolveRoles(ctx, request.Roles)
	if err != nil { return User{}, err }
	if request.Active == nil { return User{}, errors.New("active status is required") }
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil { return User{}, fmt.Errorf("begin user update: %w", err) }
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, r.bind(`UPDATE users SET name=?,email=?,phone=?,timezone=?,language=?,profile_image=?,active=? WHERE id=?`),
		request.Name, request.Email, request.Phone, request.Timezone, request.Language, request.ProfileImage, *request.Active, userID)
	if err != nil { if isAuthConstraintError(err) { return User{}, ErrConflict }; return User{}, fmt.Errorf("update user: %w", err) }
	n, err := result.RowsAffected()
	if err != nil { return User{}, err }
	if n == 0 { return User{}, ErrNotFound }
	if _, err := tx.ExecContext(ctx, r.bind("DELETE FROM user_roles WHERE user_id=?"), userID); err != nil { return User{}, fmt.Errorf("replace user roles: %w", err) }
	for _, roleID := range roleIDs {
		if _, err := tx.ExecContext(ctx, r.bind("INSERT INTO user_roles (user_id,role_id) VALUES (?,?)"), userID, roleID); err != nil { return User{}, fmt.Errorf("assign user role: %w", err) }
	}
	if !*request.Active {
		if _, err := tx.ExecContext(ctx, r.bind("DELETE FROM sessions WHERE user_sessions=?"), userID); err != nil { return User{}, fmt.Errorf("revoke deactivated user sessions: %w", err) }
	}
	if err := tx.Commit(); err != nil { return User{}, fmt.Errorf("commit user update: %w", err) }
	return r.FindUserByID(ctx, userID)
}

func (r *Repository) CountActiveAdministrators(ctx context.Context) (int, error) {
	if err := r.check(); err != nil { return 0, err }
	var count int
	err := r.db.QueryRowContext(ctx, r.bind(`SELECT COUNT(DISTINCT u.id) FROM users u
		INNER JOIN user_roles ur ON ur.user_id=u.id
		INNER JOIN roles r ON r.id=ur.role_id
		WHERE r.name=? AND u.active=?`), "Administrator", true).Scan(&count)
	if err != nil { return 0, fmt.Errorf("count active administrators: %w", err) }
	return count, nil
}

func (r *Repository) ListRoles(ctx context.Context) ([]RoleDTO, error) {
	if err := r.check(); err != nil { return nil, err }
	rows, err := r.db.QueryContext(ctx, `SELECT r.name,r.permissions,COUNT(ur.user_id)
		FROM roles r LEFT JOIN user_roles ur ON ur.role_id=r.id
		GROUP BY r.id,r.name,r.permissions ORDER BY r.name`)
	if err != nil { return nil, fmt.Errorf("list roles: %w", err) }
	defer rows.Close()
	result := make([]RoleDTO, 0)
	for rows.Next() {
		var item RoleDTO; var raw []byte
		if err := rows.Scan(&item.Name,&raw,&item.UserCount); err != nil { return nil, err }
		if len(raw)>0 { if err:=json.Unmarshal(raw,&item.Permissions);err!=nil{return nil,fmt.Errorf("decode role permissions: %w",err)} }
		if item.Permissions==nil { item.Permissions=[]string{} }
		result=append(result,item)
	}
	if err:=rows.Err();err!=nil{return nil,err}
	return result,nil
}

func (r *Repository) CreateRole(ctx context.Context, name string, permissions []string) (RoleDTO, error) {
	if err:=r.check();err!=nil{return RoleDTO{},err}
	raw,err:=json.Marshal(permissions);if err!=nil{return RoleDTO{},fmt.Errorf("encode role permissions: %w",err)}
	_,err=r.db.ExecContext(ctx,r.bind("INSERT INTO roles (name,permissions) VALUES (?,?)"),name,string(raw))
	if err!=nil { if isAuthConstraintError(err){return RoleDTO{},ErrConflict};return RoleDTO{},fmt.Errorf("create role: %w",err) }
	return r.roleSummary(ctx,name)
}

func (r *Repository) UpdateRolePermissions(ctx context.Context, name string, permissions []string) (RoleDTO, error) {
	if err:=r.check();err!=nil{return RoleDTO{},err}
	raw,err:=json.Marshal(permissions);if err!=nil{return RoleDTO{},fmt.Errorf("encode role permissions: %w",err)}
	result,err:=r.db.ExecContext(ctx,r.bind("UPDATE roles SET permissions=? WHERE name=?"),string(raw),name)
	if err!=nil{return RoleDTO{},fmt.Errorf("update role permissions: %w",err)}
	n,err:=result.RowsAffected();if err!=nil{return RoleDTO{},err};if n==0{return RoleDTO{},ErrNotFound}
	return r.roleSummary(ctx,name)
}

func (r *Repository) roleSummary(ctx context.Context, name string) (RoleDTO, error) {
	var item RoleDTO; var raw []byte
	err:=r.db.QueryRowContext(ctx,r.bind(`SELECT r.name,r.permissions,COUNT(ur.user_id)
		FROM roles r LEFT JOIN user_roles ur ON ur.role_id=r.id WHERE r.name=?
		GROUP BY r.id,r.name,r.permissions`),name).Scan(&item.Name,&raw,&item.UserCount)
	if errors.Is(err,sql.ErrNoRows){return RoleDTO{},ErrNotFound}
	if err!=nil{return RoleDTO{},fmt.Errorf("load role summary: %w",err)}
	if len(raw)>0{if err:=json.Unmarshal(raw,&item.Permissions);err!=nil{return RoleDTO{},fmt.Errorf("decode role permissions: %w",err)}}
	if item.Permissions==nil{item.Permissions=[]string{}}
	return item,nil
}

func (r *Repository) DeleteRole(ctx context.Context, name string) error {
	if err:=r.check();err!=nil{return err}
	if name=="Administrator"{return ErrProtectedRole}
	tx,err:=r.db.BeginTx(ctx,nil);if err!=nil{return fmt.Errorf("begin role deletion: %w",err)}
	defer tx.Rollback()
	var id int
	if err:=tx.QueryRowContext(ctx,r.bind("SELECT id FROM roles WHERE name=?"),name).Scan(&id);err!=nil{
		if errors.Is(err,sql.ErrNoRows){return ErrNotFound}
		return fmt.Errorf("find role: %w",err)
	}
	var count int
	if err:=tx.QueryRowContext(ctx,r.bind("SELECT COUNT(*) FROM user_roles WHERE role_id=?"),id).Scan(&count);err!=nil{return fmt.Errorf("check role assignments: %w",err)}
	if count>0{return ErrRoleInUse}
	if _,err:=tx.ExecContext(ctx,r.bind("DELETE FROM roles WHERE id=?"),id);err!=nil{return fmt.Errorf("delete role: %w",err)}
	if err:=tx.Commit();err!=nil{return fmt.Errorf("commit role deletion: %w",err)}
	return nil
}

func isAuthConstraintError(err error) bool {
	if err==nil{return false}
	value:=strings.ToLower(err.Error())
	return strings.Contains(value,"unique constraint") || strings.Contains(value,"duplicate key") || strings.Contains(value,"constraint failed")
}

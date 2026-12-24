package app

import (
	"context"
	"fmt"
	"strconv"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
)

func registerAuthMethods(resources *registry.Registry, methodsRegistry *methods.Registry, service *platformauth.Service) error {
	if resources == nil || methodsRegistry == nil || service == nil {
		return fmt.Errorf("authentication method dependencies are required")
	}
	if err := resources.Register(registry.Resource{
		Name:        "Auth",
		Description: "Authentication and user session management",
		Methods: []string{
			"Auth.login", "Auth.me", "Auth.logout", "Auth.change_password",
			"Auth.update_profile", "Auth.list_sessions", "Auth.revoke_session",
			"Auth.list_users", "Auth.create_user", "Auth.update_user",
			"Auth.list_roles", "Auth.create_role", "Auth.update_role", "Auth.delete_role",
		},
	}); err != nil {
		return fmt.Errorf("register Auth resource: %w", err)
	}

	register := func(name, description string, public bool, handler methods.Handler) error {
		return methodsRegistry.Register(methods.Method{
			Name: name, Resource: "Auth", Description: description, Public: public, Authenticated: !public, Handler: handler,
		})
	}
	stringValue := func(values map[string]any, key string) string {
		value, _ := values[key].(string)
		return value
	}
	if err := register("Auth.login", "Create a user session", true, func(ctx context.Context, call methods.Call) (any, error) {
		return service.Login(ctx, platformauth.LoginRequest{
			Email: stringValue(call.Values, "email"), Password: stringValue(call.Values, "password"),
		})
	}); err != nil {
		return err
	}
	if err := register("Auth.me", "Get the current session", false, func(ctx context.Context, call methods.Call) (any, error) {
		return service.CurrentSession(ctx, call.SessionToken)
	}); err != nil {
		return err
	}
	if err := register("Auth.logout", "Revoke the current session", false, func(ctx context.Context, call methods.Call) (any, error) {
		return nil, service.Logout(ctx, call.SessionToken)
	}); err != nil {
		return err
	}
	if err := register("Auth.change_password", "Change the authenticated user's password", false, func(ctx context.Context, call methods.Call) (any, error) {
		return nil, service.ChangePassword(ctx, call.ActorID, platformauth.ChangePasswordRequest{
			CurrentPassword: stringValue(call.Values, "current_password"),
			NewPassword:     stringValue(call.Values, "new_password"),
		})
	}); err != nil {
		return err
	}
	if err := register("Auth.update_profile", "Update the authenticated user's profile", false, func(ctx context.Context, call methods.Call) (any, error) {
		return service.UpdateProfile(ctx, call.ActorID, platformauth.UpdateProfileRequest{
			Name: stringValue(call.Values, "name"), Phone: stringValue(call.Values, "phone"),
			Timezone: stringValue(call.Values, "timezone"), Language: stringValue(call.Values, "language"),
			ProfileImage: stringValue(call.Values, "profile_image"),
		})
	}); err != nil {
		return err
	}
	if err := register("Auth.list_sessions", "List the authenticated user's sessions", false, func(ctx context.Context, call methods.Call) (any, error) {
		return service.ListSessions(ctx, call.SessionToken)
	}); err != nil {
		return err
	}
	if err := register("Auth.revoke_session", "Revoke one of the authenticated user's sessions", false, func(ctx context.Context, call methods.Call) (any, error) {
		raw := fmt.Sprint(call.Values["session_id"])
		sessionID, err := strconv.Atoi(raw)
		if err != nil || sessionID <= 0 {
			return nil, fmt.Errorf("valid session ID is required")
		}
		return nil, service.RevokeSession(ctx, call.SessionToken, sessionID)
	}); err != nil {
		return err
	}


	stringList := func(values map[string]any, key string) []string {
		result := []string{}
		switch items := values[key].(type) {
		case []string:
			return append(result, items...)
		case []any:
			for _, item := range items {
				if value, ok := item.(string); ok { result = append(result, value) }
			}
		}
		return result
	}
	intValue := func(values map[string]any, key string) int {
		switch value := values[key].(type) {
		case int: return value
		case int64: return int(value)
		case float64: return int(value)
		case string:
			parsed, _ := strconv.Atoi(value)
			return parsed
		default: return 0
		}
	}
	boolPointer := func(values map[string]any, key string) *bool {
		value, ok := values[key].(bool)
		if !ok { return nil }
		return &value
	}
	if err := register("Auth.list_users", "List users for administrators", false, func(ctx context.Context, call methods.Call) (any, error) {
		return service.ListUsers(ctx, call.SessionToken)
	}); err != nil { return err }
	if err := register("Auth.create_user", "Create a user account", false, func(ctx context.Context, call methods.Call) (any, error) {
		return service.CreateUser(ctx, call.SessionToken, platformauth.CreateUserRequest{
			Name: stringValue(call.Values, "name"), Email: stringValue(call.Values, "email"),
			Password: stringValue(call.Values, "password"), Phone: stringValue(call.Values, "phone"),
			Timezone: stringValue(call.Values, "timezone"), Language: stringValue(call.Values, "language"),
			Roles: stringList(call.Values, "roles"),
		})
	}); err != nil { return err }
	if err := register("Auth.update_user", "Update a user account and role assignments", false, func(ctx context.Context, call methods.Call) (any, error) {
		return service.UpdateUser(ctx, call.SessionToken, intValue(call.Values, "user_id"), platformauth.UpdateUserRequest{
			Name: stringValue(call.Values, "name"), Email: stringValue(call.Values, "email"),
			Phone: stringValue(call.Values, "phone"), Timezone: stringValue(call.Values, "timezone"),
			Language: stringValue(call.Values, "language"), ProfileImage: stringValue(call.Values, "profile_image"),
			Active: boolPointer(call.Values, "active"), Roles: stringList(call.Values, "roles"),
		})
	}); err != nil { return err }
	if err := register("Auth.list_roles", "List application roles and grants", false, func(ctx context.Context, call methods.Call) (any, error) {
		return service.ListRoles(ctx, call.SessionToken)
	}); err != nil { return err }
	if err := register("Auth.create_role", "Create an application role", false, func(ctx context.Context, call methods.Call) (any, error) {
		return service.CreateRole(ctx, call.SessionToken, platformauth.CreateRoleRequest{
			Name: stringValue(call.Values, "name"), Permissions: stringList(call.Values, "permissions"),
		})
	}); err != nil { return err }
	if err := register("Auth.update_role", "Update role permission grants", false, func(ctx context.Context, call methods.Call) (any, error) {
		return service.UpdateRole(ctx, call.SessionToken, stringValue(call.Values, "role_name"), platformauth.UpdateRoleRequest{
			Permissions: stringList(call.Values, "permissions"),
		})
	}); err != nil { return err }
	if err := register("Auth.delete_role", "Delete an unused application role", false, func(ctx context.Context, call methods.Call) (any, error) {
		return nil, service.DeleteRole(ctx, call.SessionToken, stringValue(call.Values, "role_name"))
	}); err != nil { return err }
	return nil
}

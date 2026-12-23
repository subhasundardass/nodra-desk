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
	return nil
}

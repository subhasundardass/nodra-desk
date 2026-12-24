package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAdminUserAndRoleRepositoryLifecycle(t *testing.T) {
	ctx := context.Background()
	repo, client := newSessionRepositoryTest(t)
	adminRole, err := repo.CreateRole(ctx, "Administrator", nil)
	if err != nil { t.Fatalf("create Administrator role: %v", err) }
	operatorRole, err := repo.CreateRole(ctx, "Operator", []string{"TestDocument:read"})
	if err != nil { t.Fatalf("create Operator role: %v", err) }
	if adminRole.Name != "Administrator" || operatorRole.Permissions[0] != "TestDocument:read" { t.Fatal("unexpected role DTO") }

	created, err := repo.CreateUser(ctx, CreateUserRequest{
		Name: "Operator One", Email: "operator@example.com", Timezone: "UTC", Language: "en", Roles: []string{"Operator"},
	}, "test-hash")
	if err != nil { t.Fatalf("create user: %v", err) }
	if created.Active != true || len(created.Roles) != 1 || created.Roles[0].Name != "Operator" { t.Fatalf("unexpected created user: %#v", created) }

	roles, err := repo.ListRoles(ctx)
	if err != nil { t.Fatalf("list roles: %v", err) }
	if len(roles) != 2 { t.Fatalf("expected two roles, got %d", len(roles)) }
	for _, role := range roles { if role.Name == "Operator" && role.UserCount != 1 { t.Fatalf("Operator user count = %d", role.UserCount) } }

	if err := repo.CreateSession(ctx, created.ID, "hashed-session", time.Now().Add(time.Hour)); err != nil { t.Fatalf("create session: %v", err) }
	inactive := false
	updated, err := repo.UpdateUser(ctx, created.ID, UpdateUserRequest{
		Name: "Operator One", Email: "operator@example.com", Timezone: "UTC", Language: "en", Active: &inactive, Roles: []string{"Operator"},
	})
	if err != nil { t.Fatalf("deactivate user: %v", err) }
	if updated.Active { t.Fatal("user should be inactive") }
	sessions, err := repo.ListActiveUserSessions(ctx, created.ID, time.Now())
	if err != nil { t.Fatalf("list sessions: %v", err) }
	if len(sessions) != 0 { t.Fatal("deactivating user must revoke sessions") }

	if _, err := repo.UpdateRolePermissions(ctx, "Operator", []string{"TestDocument:read", "TestDocument:create"}); err != nil {
		t.Fatalf("update role grants: %v", err)
	}
	if err := repo.DeleteRole(ctx, "Operator"); !errors.Is(err, ErrRoleInUse) { t.Fatalf("expected assigned role guard, got %v", err) }
	if err := repo.DeleteRole(ctx, "Administrator"); !errors.Is(err, ErrProtectedRole) { t.Fatalf("expected protected Administrator role, got %v", err) }

	_ = client
}

func TestValidateRolePermissions(t *testing.T) {
	valid, err := validateRolePermissions([]string{"SalesInvoice:read", "SalesInvoice:create"})
	if err != nil || len(valid) != 2 { t.Fatalf("valid grants rejected: %v", err) }
	for _, grants := range [][]string{
		{"SalesInvoice:approve"},
		{"SalesInvoice:read", "SalesInvoice:read"},
		{"bad resource!:read"},
		{"SalesInvoice"},
	} {
		if _, err := validateRolePermissions(grants); !errors.Is(err, ErrInvalidRole) {
			t.Fatalf("expected invalid role grants for %#v, got %v", grants, err)
		}
	}
}

func TestAdminRoleAssignmentRequiresExistingUniqueRoles(t *testing.T) {
	ctx := context.Background()
	repo, _ := newSessionRepositoryTest(t)
	_, err := repo.CreateRole(ctx, "Operator", nil)
	if err != nil { t.Fatalf("create role: %v", err) }
	if _, err := repo.resolveRoles(ctx, []string{"Operator", "Missing"}); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected missing role rejection, got %v", err)
	}
	if _, err := repo.resolveRoles(ctx, []string{"Operator", "Operator"}); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected duplicate role rejection, got %v", err)
	}
}

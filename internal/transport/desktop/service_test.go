package desktop

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
	platformregistry "github.com/incurl/nodra-desk/internal/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
	_ "modernc.org/sqlite"
)

func newTestDesktopService(
	t *testing.T,
	roleName string,
) (*Service, string) {
	t.Helper()

	ctx := context.Background()

	sqlDB, err := sql.Open(
		"sqlite",
		"file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)",
	)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	client := ent.NewClient(
		ent.Driver(entsql.OpenDB(dialect.SQLite, sqlDB)),
	)

	if err := client.Schema.Create(ctx); err != nil {
		_ = client.Close()
		_ = sqlDB.Close()
		t.Fatalf("create test schema: %v", err)
	}
	if _, err := sqlDB.ExecContext(ctx, `CREATE TABLE nodra_role_permissions (role_name TEXT NOT NULL, doctype TEXT NOT NULL, can_read BOOLEAN NOT NULL DEFAULT FALSE, can_create BOOLEAN NOT NULL DEFAULT FALSE, can_write BOOLEAN NOT NULL DEFAULT FALSE, can_delete BOOLEAN NOT NULL DEFAULT FALSE, can_submit BOOLEAN NOT NULL DEFAULT FALSE, can_cancel BOOLEAN NOT NULL DEFAULT FALSE, PRIMARY KEY(role_name, doctype))`); err != nil {
		t.Fatalf("create permission test table: %v", err)
	}

	t.Cleanup(func() {
		_ = client.Close()
		_ = sqlDB.Close()
	})

	role, err := client.Role.
		Create().
		SetName(roleName).
		Save(ctx)
	if err != nil {
		t.Fatalf("create role: %v", err)
	}

	password := "test-password-123"
	passwordHash, err := platformauth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	_, err = client.User.
		Create().
		SetEmail("desktop-test@example.com").
		SetPasswordHash(passwordHash).
		AddRoles(role).
		Save(ctx)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	authService := platformauth.NewService(
		platformauth.NewRepository(client),
	)

	login, err := authService.Login(ctx, platformauth.LoginRequest{
		Email:    "desktop-test@example.com",
		Password: password,
	})
	if err != nil {
		t.Fatalf("login test user: %v", err)
	}

	definition := metadata.Normalize(metadata.Definition{
		Name:   "TestDocument",
		Module: "Testing",
	})

	metadataRepository := metadata.NewRepository(client)

	if _, err := metadataRepository.EnsurePublished(ctx, definition); err != nil {
		t.Fatalf("publish test DocType: %v", err)
	}

	metadataService, err := metadata.NewService(ctx, metadataRepository)
	if err != nil {
		t.Fatalf("create metadata service: %v", err)
	}

	resources := platformregistry.NewRegistry()

	if err := resources.Register(platformregistry.Resource{
		Name:    "TestDocument",
		Methods: []string{"TestDocument.custom"},
	}); err != nil {
		t.Fatalf("register resource: %v", err)
	}

	methodRegistry := methods.NewRegistry()

	if err := methodRegistry.Register(methods.Method{
		Name:     "TestDocument.custom",
		Resource: "TestDocument",
		Action:   "read",
		Handler: func(ctx context.Context, call methods.Call) (any, error) {
			return call.Roles, nil
		},
	}); err != nil {
		t.Fatalf("register custom method: %v", err)
	}

	if roleName == "Administrator" {
		_, err := sqlDB.ExecContext(ctx, `INSERT INTO nodra_role_permissions (role_name, doctype, can_read, can_create, can_write, can_delete, can_submit, can_cancel) VALUES (?, ?, TRUE, TRUE, TRUE, TRUE, TRUE, TRUE)`, roleName, "TestDocument")
		if err != nil { t.Fatalf("seed role permissions: %v", err) }
	}

	runtimeService := platformruntime.New(
		resources,
		methodRegistry,
		metadataService,
		permissions.NewSQLService(permissions.NewSQLRepository(sqlDB, false)),
		nil,
		nil,
	)

	return NewService(nil, authService, runtimeService), login.Token
}

func TestDesktopCallRejectsInvalidSession(t *testing.T) {
	service, _ := newTestDesktopService(t, "Administrator")

	_, err := service.Call(
		context.Background(),
		"invalid-session-token",
		platformruntime.Request{
			Resource: "TestDocument",
			Method:   "TestDocument.custom",
		},
	)

	if !errors.Is(err, platformauth.ErrInvalidSession) {
		t.Fatalf("expected invalid session error, got %v", err)
	}
}

func TestDesktopCallUsesAuthenticatedUserRoles(t *testing.T) {
	service, token := newTestDesktopService(t, "Administrator")

	result, err := service.Call(
		context.Background(),
		token,
		platformruntime.Request{
			Resource: "TestDocument",
			Method:   "TestDocument.custom",
			Role:     "Guest",
			Roles:    []string{"Guest"},
		},
	)
	if err != nil {
		t.Fatalf("call custom method: %v", err)
	}

	roles, ok := result.([]string)
	if !ok {
		t.Fatalf("expected []string result, got %T", result)
	}

	if len(roles) != 1 || roles[0] != "Administrator" {
		t.Fatalf("expected authenticated Administrator role, got %v", roles)
	}
}

func TestDesktopCallRejectsFrontendRoleEscalation(t *testing.T) {
	service, token := newTestDesktopService(t, "Guest")

	_, err := service.Call(
		context.Background(),
		token,
		platformruntime.Request{
			Resource: "TestDocument",
			Method:   "TestDocument.custom",
			Role:     "Administrator",
			Roles:    []string{"Administrator"},
		},
	)

	if !errors.Is(err, platformruntime.ErrPermissionDenied) {
		t.Fatalf("expected permission denied error, got %v", err)
	}
}

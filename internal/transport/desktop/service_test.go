package desktop

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/methods"
	platformregistry "github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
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

	if err := database.MigrateFramework(ctx, sqlDB, "sqlite"); err != nil {
		_ = sqlDB.Close()
		t.Fatalf("migrate test schema: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	permissions := "[]"
	if roleName == "Administrator" { permissions = `["TestDocument:read"]` }
	roleResult, err := sqlDB.ExecContext(ctx, "INSERT INTO roles (name,permissions) VALUES (?,?)", roleName, permissions)
	if err != nil { t.Fatalf("create role: %v", err) }
	roleID, err := roleResult.LastInsertId()
	if err != nil { t.Fatal(err) }

	password := "test-password-123"
	passwordHash, err := platformauth.HashPassword(password)
	if err != nil { t.Fatalf("hash password: %v", err) }
	userResult, err := sqlDB.ExecContext(ctx, `INSERT INTO users
		(name,email,phone,timezone,language,profile_image,password_hash,active,created_at)
		VALUES ('Desktop Test','desktop-test@example.com','','UTC','en','',?,TRUE,CURRENT_TIMESTAMP)`, passwordHash)
	if err != nil { t.Fatalf("create user: %v", err) }
	userID, err := userResult.LastInsertId()
	if err != nil { t.Fatal(err) }
	if _, err := sqlDB.ExecContext(ctx, "INSERT INTO user_roles (user_id,role_id) VALUES (?,?)", userID, roleID); err != nil {
		t.Fatalf("assign role: %v", err)
	}

	authService := platformauth.NewService(
		platformauth.NewRepository(sqlDB, "sqlite"),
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

	metadataRepository := metadata.NewRepository(sqlDB, "sqlite")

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

	runtimeService := platformruntime.New(
		resources,
		methodRegistry,
		metadataService,
		nil,
		nil,
		nil,
	)

	return NewService(authService, runtimeService, metadataService), login.Token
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

func TestDesktopUpdateProfile(t *testing.T) {
	service, token := newTestDesktopService(t, "Administrator")

	updated, err := service.UpdateProfile(
		context.Background(),
		token,
		platformauth.UpdateProfileRequest{
			Name:     "Ada Lovelace",
			Phone:    "+919876543210",
			Timezone: "Asia/Kolkata",
			Language: "en-IN",
		},
	)
	if err != nil {
		t.Fatalf("update profile: %v", err)
	}
	if updated.Name != "Ada Lovelace" ||
		updated.Phone != "+919876543210" ||
		updated.Timezone != "Asia/Kolkata" ||
		updated.Language != "en-IN" {
		t.Fatalf("unexpected updated profile: %+v", updated)
	}
}

func TestDesktopUpdateProfileRejectsInvalidSession(t *testing.T) {
	service, _ := newTestDesktopService(t, "Administrator")

	_, err := service.UpdateProfile(
		context.Background(),
		"invalid-session-token",
		platformauth.UpdateProfileRequest{Name: "Ada"},
	)
	if !errors.Is(err, platformauth.ErrInvalidSession) {
		t.Fatalf("expected invalid session error, got %v", err)
	}
}

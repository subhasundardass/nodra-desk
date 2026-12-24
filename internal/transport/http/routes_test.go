package httptransport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/permissions"
	platformregistry "github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
	_ "modernc.org/sqlite"
)

func newMethodRouteTestServer(
	t *testing.T,
	roleName string,
) (*Server, string) {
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
	roleResult, err := sqlDB.ExecContext(ctx, "INSERT INTO roles (name,permissions) VALUES (?,?)", roleName, "[]")
	if err != nil { t.Fatalf("create test role: %v", err) }
	roleID, err := roleResult.LastInsertId()
	if err != nil { t.Fatal(err) }
	userResult, err := sqlDB.ExecContext(ctx, `INSERT INTO users
		(name,email,phone,timezone,language,profile_image,password_hash,active,created_at)
		VALUES ('Route Test','route-test@example.com','','UTC','en','',?,TRUE,?)`, "test-password-hash", time.Now().UTC())
	if err != nil { t.Fatalf("create test user: %v", err) }
	userID, err := userResult.LastInsertId()
	if err != nil { t.Fatal(err) }
	if _, err := sqlDB.ExecContext(ctx, "INSERT INTO user_roles (user_id,role_id) VALUES (?,?)", userID, roleID); err != nil {
		t.Fatalf("assign test role: %v", err)
	}

	token := "test-session-token"

	tokenHash, err := platformauth.HashSessionToken(token)
	if err != nil {
		t.Fatalf("hash session token: %v", err)
	}

	if err := platformauth.NewRepository(sqlDB, "sqlite").CreateSession(
		ctx,
		int(userID),
		tokenHash,
		platformauth.NewSessionExpiry(time.Now()),
	); err != nil {
		t.Fatalf("create test session: %v", err)
	}

	resources := platformregistry.NewRegistry()

	methodName := "TestDocument.echo"

	if err := resources.Register(platformregistry.Resource{
		Name:    "TestDocument",
		Methods: []string{methodName},
	}); err != nil {
		t.Fatalf("register test resource: %v", err)
	}

	methodRegistry := methods.NewRegistry()

	if err := methodRegistry.Register(methods.Method{
		Name:     methodName,
		Resource: "TestDocument",
		Action:   "read",
		Handler: func(
			ctx context.Context,
			call methods.Call,
		) (any, error) {
			return call.Values["message"], nil
		},
	}); err != nil {
		t.Fatalf("register test method: %v", err)
	}

	permissionService := permissions.NewService([]permissions.Permission{
		{
			Role:     "Administrator",
			Resource: "TestDocument",
			Read:     true,
		},
	})

	runtime := platformruntime.New(
		resources,
		methodRegistry,
		nil,
		permissionService,
		nil,
		nil,
	)

	server := New(
		nil,
		platformauth.NewService(platformauth.NewRepository(sqlDB, "sqlite")),
		runtime,
		nil,
		nil,
	)

	return server, token
}

func TestMethodRoute(t *testing.T) {
	t.Run("executes registered method", func(t *testing.T) {
		server, token := newMethodRouteTestServer(t, "Administrator")

		body := bytes.NewBufferString(`{
			"values": {
				"message": "hello from method"
			}
		}`)

		request := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/methods/TestDocument.echo",
			body,
		)
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Content-Type", "application/json")

		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf(
				"expected status %d, got %d: %s",
				http.StatusOK,
				response.Code,
				response.Body.String(),
			)
		}

		var result struct {
			Result string `json:"result"`
		}

		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode response: %v", err)
		}

		if result.Result != "hello from method" {
			t.Fatalf("unexpected result: %q", result.Result)
		}
	})

	t.Run("rejects unauthenticated request", func(t *testing.T) {
		server, _ := newMethodRouteTestServer(t, "Administrator")

		request := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/methods/TestDocument.echo",
			bytes.NewBufferString(`{"values":{"message":"hello"}}`),
		)

		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)

		if response.Code != http.StatusUnauthorized {
			t.Fatalf(
				"expected status %d, got %d",
				http.StatusUnauthorized,
				response.Code,
			)
		}
	})

	t.Run("rejects unregistered method", func(t *testing.T) {
		server, token := newMethodRouteTestServer(t, "Administrator")

		request := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/methods/TestDocument.unknown",
			bytes.NewBufferString(`{"values":{}}`),
		)
		request.Header.Set("Authorization", "Bearer "+token)

		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)

		if response.Code != http.StatusNotFound {
			t.Fatalf(
				"expected status %d, got %d: %s",
				http.StatusNotFound,
				response.Code,
				response.Body.String(),
			)
		}
	})

	t.Run("rejects insufficient permission", func(t *testing.T) {
		server, token := newMethodRouteTestServer(t, "Guest")

		request := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/methods/TestDocument.echo",
			bytes.NewBufferString(`{"values":{"message":"hello"}}`),
		)
		request.Header.Set("Authorization", "Bearer "+token)

		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)

		if response.Code != http.StatusForbidden {
			t.Fatalf(
				"expected status %d, got %d: %s",
				http.StatusForbidden,
				response.Code,
				response.Body.String(),
			)
		}
	})
}

func TestProfileUpdateRoute(t *testing.T) {
	t.Run("updates only editable profile fields", func(t *testing.T) {
		server, token := newMethodRouteTestServer(t, "Administrator")

		request := httptest.NewRequest(
			http.MethodPut,
			"/api/v1/auth/profile",
			bytes.NewBufferString(`{
				"name": "Ada Lovelace",
				"phone": "+919876543210",
				"timezone": "Asia/Kolkata",
				"language": "en-IN",
				"profile_image": "https://example.com/ada.png"
			}`),
		)
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Content-Type", "application/json")

		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
		}

		var updated platformauth.UserDTO
		if err := json.Unmarshal(response.Body.Bytes(), &updated); err != nil {
			t.Fatalf("decode profile response: %v", err)
		}

		if updated.Name != "Ada Lovelace" ||
			updated.Phone != "+919876543210" ||
			updated.Timezone != "Asia/Kolkata" ||
			updated.Language != "en-IN" ||
			updated.ProfileImage != "https://example.com/ada.png" {
			t.Fatalf("profile fields were not updated: %+v", updated)
		}
		if updated.Email != "route-test@example.com" {
			t.Fatalf("email should remain unchanged, got %q", updated.Email)
		}
		if len(updated.Roles) != 1 || updated.Roles[0] != "Administrator" {
			t.Fatalf("roles should remain unchanged, got %v", updated.Roles)
		}
	})

	t.Run("rejects unauthenticated requests", func(t *testing.T) {
		server, _ := newMethodRouteTestServer(t, "Administrator")
		request := httptest.NewRequest(
			http.MethodPut,
			"/api/v1/auth/profile",
			bytes.NewBufferString(`{"name":"Ada"}`),
		)

		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, response.Code)
		}
	})

	t.Run("rejects invalid profile values", func(t *testing.T) {
		server, token := newMethodRouteTestServer(t, "Administrator")
		request := httptest.NewRequest(
			http.MethodPut,
			"/api/v1/auth/profile",
			bytes.NewBufferString(`{"name":"Ada","timezone":"Not/A_Real_Zone"}`),
		)
		request.Header.Set("Authorization", "Bearer "+token)

		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, response.Code, response.Body.String())
		}
	})
}

func TestAllNonPublicHTTPRoutesRequireAuthentication(t *testing.T) {
	server := New(nil, nil, nil, nil)
	routes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/auth/me"},
		{http.MethodGet, "/api/v1/auth/sessions"},
		{http.MethodDelete, "/api/v1/auth/sessions/123"},
		{http.MethodPost, "/api/v1/auth/logout"},
		{http.MethodPost, "/api/v1/auth/change-password"},
		{http.MethodPut, "/api/v1/auth/profile"},
		{http.MethodGet, "/api/v1/background-jobs"},
		{http.MethodPost, "/api/v1/background-jobs"},
		{http.MethodGet, "/api/v1/background-jobs/job-1"},
		{http.MethodPost, "/api/v1/background-jobs/job-1/cancel"},
		{http.MethodPost, "/api/v1/background-schedules"},
		{http.MethodDelete, "/api/v1/background-schedules/schedule-1"},
		{http.MethodGet, "/api/v1/meta/doctypes"},
		{http.MethodGet, "/api/v1/meta/doctypes/catalog"},
		{http.MethodPost, "/api/v1/meta/doctypes/publish"},
		{http.MethodGet, "/api/v1/meta/doctypes/Example"},
		{http.MethodPost, "/api/v1/meta/doctypes/validate"},
		{http.MethodPost, "/api/v1/meta/doctypes/Example/migration-plan"},
		{http.MethodGet, "/api/v1/links/Example"},
		{http.MethodPost, "/api/v1/files"},
		{http.MethodGet, "/api/v1/files/file-1"},
		{http.MethodDelete, "/api/v1/files/file-1"},
		{http.MethodGet, "/api/v1/documents/Example"},
		{http.MethodGet, "/api/v1/documents/Example/DOC-1"},
		{http.MethodPost, "/api/v1/documents/Example"},
		{http.MethodPut, "/api/v1/documents/Example/DOC-1"},
		{http.MethodDelete, "/api/v1/documents/Example/DOC-1"},
		{http.MethodPost, "/api/v1/methods/Example.run"},
		{http.MethodPost, "/api/v1/documents/Example/DOC-1/submit"},
		{http.MethodPost, "/api/v1/documents/Example/DOC-1/cancel"},
	}
	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			request := httptest.NewRequest(route.method, route.path, nil)
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, request)
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("expected unauthenticated route to return %d, got %d: %s",
					http.StatusUnauthorized, response.Code, response.Body.String())
			}
		})
	}
}

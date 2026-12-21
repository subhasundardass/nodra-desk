package httptransport

import (
	"testing"
	"net/http"
	"net/http/httptest"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	platformfiles "github.com/incurl/nodra-desk/platform/files"
)

func TestFileAccess(t *testing.T) {
	file := platformfiles.File{Name: "file-1", Owner: "12", Private: true}
	owner := platformauth.User{ID: 12, Roles: []platformauth.Role{{Name: "Staff"}}}
	other := platformauth.User{ID: 13, Roles: []platformauth.Role{{Name: "Staff"}}}
	admin := platformauth.User{ID: 13, Roles: []platformauth.Role{{Name: "Administrator"}}}

	if !canAccessFile(owner, file) || !canManageFile(owner, file) {
		t.Fatal("file owner should be able to access and manage a private file")
	}
	if canAccessFile(other, file) || canManageFile(other, file) {
		t.Fatal("another ordinary user must not access or manage a private file")
	}
	if !canAccessFile(admin, file) || !canManageFile(admin, file) {
		t.Fatal("Administrator should be able to access and manage a private file")
	}

	file.Private = false
	if !canAccessFile(other, file) {
		t.Fatal("authenticated users should be able to access a public file")
	}
	if canManageFile(other, file) {
		t.Fatal("public visibility must not grant file management")
	}
}

func TestFileRoutesReturnUnavailableWithoutFileService(t *testing.T) {
	server, token := newMethodRouteTestServer(t, "Administrator")
	routes := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/files"},
		{http.MethodGet, "/api/v1/files/file-1"},
		{http.MethodDelete, "/api/v1/files/file-1"},
	}
	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			request := httptest.NewRequest(route.method, route.path, nil)
			request.Header.Set("Authorization", "Bearer "+token)
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, request)
			if response.Code != http.StatusServiceUnavailable {
				t.Fatalf("expected %d, got %d: %s", http.StatusServiceUnavailable, response.Code, response.Body.String())
			}
		})
	}
}

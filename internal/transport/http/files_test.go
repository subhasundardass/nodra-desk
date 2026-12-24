package httptransport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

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

func attachTestFileService(t *testing.T, server *Server) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "file-route.db"))
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	repository, err := platformfiles.NewRepository(db, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	storage, err := platformfiles.NewLocalStorage(filepath.Join(t.TempDir(), "uploads"))
	if err != nil {
		t.Fatal(err)
	}
	service, err := platformfiles.NewService(repository, storage, "local", 1024)
	if err != nil {
		t.Fatal(err)
	}
	server.runtime.SetFileService(service)
}

func TestFileUploadDownloadDeleteRoutes(t *testing.T) {
	server, token := newMethodRouteTestServer(t, "Administrator")
	attachTestFileService(t, server)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "notes.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, "file route integration test"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	upload := httptest.NewRequest(http.MethodPost, "/api/v1/files", &body)
	upload.Header.Set("Authorization", "Bearer "+token)
	upload.Header.Set("Content-Type", writer.FormDataContentType())
	uploadResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(uploadResponse, upload)
	if uploadResponse.Code != http.StatusCreated {
		t.Fatalf("upload status = %d: %s", uploadResponse.Code, uploadResponse.Body.String())
	}
	var uploaded fileResponse
	if err := json.Unmarshal(uploadResponse.Body.Bytes(), &uploaded); err != nil {
		t.Fatal(err)
	}
	if uploaded.Name == "" || uploaded.FileName != "notes.txt" || !uploaded.Private {
		t.Fatalf("unexpected upload response: %#v", uploaded)
	}
	if strings.Contains(uploadResponse.Body.String(), "storage_key") || strings.Contains(uploadResponse.Body.String(), "StorageKey") {
		t.Fatal("upload response must not expose the internal storage key")
	}

	download := httptest.NewRequest(http.MethodGet, "/api/v1/files/"+uploaded.Name, nil)
	download.Header.Set("Authorization", "Bearer "+token)
	downloadResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(downloadResponse, download)
	if downloadResponse.Code != http.StatusOK {
		t.Fatalf("download status = %d: %s", downloadResponse.Code, downloadResponse.Body.String())
	}
	if got := downloadResponse.Body.String(); got != "file route integration test" {
		t.Fatalf("download body = %q", got)
	}
	if downloadResponse.Header().Get("Content-Disposition") == "" {
		t.Fatal("download response is missing Content-Disposition")
	}

	remove := httptest.NewRequest(http.MethodDelete, "/api/v1/files/"+uploaded.Name, nil)
	remove.Header.Set("Authorization", "Bearer "+token)
	removeResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(removeResponse, remove)
	if removeResponse.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d: %s", removeResponse.Code, removeResponse.Body.String())
	}
}

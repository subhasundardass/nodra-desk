package httptransport

// import (
// 	"context"
// 	"net/http"
// 	"net/http/httptest"
// 	"testing"

// 	"github.com/incurl/nodra-desk/internal/config"
// 	"github.com/incurl/nodra-desk/internal/infrastructure/database"
// 	"github.com/incurl/nodra-desk/internal/infrastructure/database/entmetadata"
// 	"github.com/incurl/nodra-desk/internal/platform/metadata"
// )

// func TestPublishedDocTypeMetadataEndpoint(t *testing.T) {
// 	ctx := context.Background()
// 	cfg := config.Config{}
// 	cfg.Database.Driver = "sqlite"
// 	cfg.Database.DSN = t.TempDir() + "/api.db"
// 	cfg.Database.MaxOpenConnections = 1
// 	cfg.Database.MaxIdleConnections = 1
// 	cfg.Database.AutoMigrate = true
// 	cfg.Storage.Driver = "local"
// 	cfg.Storage.Path = t.TempDir()
// 	db, err := database.Open(ctx, cfg)
// 	if err != nil {
// 		t.Fatal(err)
// 	}
// 	defer db.Close()
// 	docTypes, err := metadata.NewService(ctx, entmetadata.New(db.Client()))
// 	if err != nil {
// 		t.Fatal(err)
// 	}
// 	server := New(nil, docTypes, "test-token", nil).Handler()

// 	unauthorized := httptest.NewRecorder()
// 	server.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/v1/meta/doctypes", nil))
// 	if unauthorized.Code != http.StatusUnauthorized {
// 		t.Fatalf("unauthorized status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
// 	}

// 	request := httptest.NewRequest(http.MethodGet, "/api/v1/meta/doctypes/SalesInvoice", nil)
// 	request.Header.Set("Authorization", "Bearer test-token")
// 	response := httptest.NewRecorder()
// 	server.ServeHTTP(response, request)
// 	if response.Code != http.StatusOK {
// 		t.Fatalf("metadata status = %d, body=%s", response.Code, response.Body.String())
// 	}
// 	if response.Header().Get("Content-Type") != "application/json" {
// 		t.Fatalf("content type = %q", response.Header().Get("Content-Type"))
// 	}
// }

package httptransport

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthSessionRoutes(t *testing.T) {
	server, token := newMethodRouteTestServer(t, "Administrator")
	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK { t.Fatalf("expected current session status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String()) }

	request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusNoContent { t.Fatalf("expected logout status %d, got %d: %s", http.StatusNoContent, response.Code, response.Body.String()) }

	request = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized { t.Fatalf("expected revoked session status %d, got %d", http.StatusUnauthorized, response.Code) }
}

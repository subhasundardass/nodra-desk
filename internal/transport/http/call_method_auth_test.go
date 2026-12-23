package httptransport

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallMethodRequiresSessionTokenExceptLogin(t *testing.T) {
	server := &Server{}
	handler := http.HandlerFunc(server.callMethod)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/methods/File.get", nil)
	request.SetPathValue("method", "File.get")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("protected method without token returned %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

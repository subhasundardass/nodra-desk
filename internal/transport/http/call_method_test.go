package httptransport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/permissions"
	"github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

func newMethodTestServer(t *testing.T) *Server {
	t.Helper()
	resources := registry.NewRegistry()
	if err := resources.Register(registry.Resource{Name: "TestResource", Methods: []string{"TestResource.echo"}}); err != nil {
		t.Fatal(err)
	}
	methodRegistry := methods.NewRegistry()
	if err := methodRegistry.Register(methods.Method{
		Name: "TestResource.echo", Resource: "TestResource", Action: "read",
		Handler: func(_ context.Context, call methods.Call) (any, error) { return call.Values["value"], nil },
	}); err != nil {
		t.Fatal(err)
	}
	permissionService := permissions.NewService([]permissions.Permission{{Role: "Administrator", Resource: "TestResource", Read: true}})
	runtime := platformruntime.New(resources, methodRegistry, nil, permissionService, nil, nil)
	return &Server{runtime: runtime}
}

func TestHTTPCallMethodUsesRuntimeContract(t *testing.T) {
	server := newMethodTestServer(t)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/methods/TestResource.echo", strings.NewReader(`{"values":{"value":"shared-runtime"}}`))
	request.SetPathValue("method", "TestResource.echo")
	request.Header.Set("Authorization", "Bearer trusted-test-token")
	user := platformauth.User{ID: 7, Roles: []platformauth.Role{{Name: "Administrator"}}}
	request = request.WithContext(context.WithValue(request.Context(), authenticatedUserKey, user))
	response := httptest.NewRecorder()
	server.callMethod(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var result struct {
		Result string `json:"result"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Result != "shared-runtime" {
		t.Fatalf("result = %q", result.Result)
	}
}

func TestHTTPCallMethodEnforcesRuntimePermissions(t *testing.T) {
	server := newMethodTestServer(t)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/methods/TestResource.echo", strings.NewReader(`{"values":{"value":"denied"}}`))
	request.SetPathValue("method", "TestResource.echo")
	request.Header.Set("Authorization", "Bearer trusted-test-token")
	user := platformauth.User{ID: 8, Roles: []platformauth.Role{{Name: "Guest"}}}
	request = request.WithContext(context.WithValue(request.Context(), authenticatedUserKey, user))
	response := httptest.NewRecorder()
	server.callMethod(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusForbidden, response.Body.String())
	}
}

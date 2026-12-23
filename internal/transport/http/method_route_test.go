package httptransport

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMethodCallRouteDelegatesAuthentication(t *testing.T) {
	tests := []struct {
		name string
		method string
		path string
		want bool
	}{
		{name:"registered method endpoint", method:http.MethodPost, path:"/api/v1/methods/File.upload", want:true},
		{name:"public login method endpoint", method:http.MethodPost, path:"/api/v1/methods/Auth.login", want:true},
		{name:"wrong HTTP method", method:http.MethodGet, path:"/api/v1/methods/File.get"},
		{name:"legacy endpoint", method:http.MethodPost, path:"/api/v1/files"},
		{name:"lookalike path", method:http.MethodPost, path:"/api/v1/methods"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			if got := isMethodCallRoute(request); got != test.want {
				t.Fatalf("isMethodCallRoute() = %v, want %v", got, test.want)
			}
		})
	}
}

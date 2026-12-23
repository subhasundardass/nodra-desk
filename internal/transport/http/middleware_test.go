package httptransport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
)

func TestLoginRateLimiter(t *testing.T) {
	limiter := newLoginRateLimiter()
	now := time.Now()

	for attempt := 0; attempt < loginRateLimitMax; attempt++ {
		if !limiter.allow("192.0.2.10", now) {
			t.Fatalf("attempt %d should be allowed", attempt+1)
		}
	}
	if limiter.allow("192.0.2.10", now) {
		t.Fatal("attempt beyond the configured limit should be rejected")
	}
	if !limiter.allow("192.0.2.10", now.Add(loginRateLimitWindow)) {
		t.Fatal("attempt should be allowed after the rate-limit window")
	}
	if !limiter.allow("192.0.2.11", now) {
		t.Fatal("a different source IP should have an independent limit")
	}
}

func TestPublicRouteAllowlist(t *testing.T) {
	tests := []struct {
		method string
		path   string
		want   bool
	}{
		{http.MethodGet, "/healthz", true},
		{http.MethodPost, "/api/v1/auth/login", true},
		{http.MethodPost, "/api/v1/methods/Auth.login", true},
		{http.MethodPost, "/api/v1/methods/Auth.logout", false},
		{http.MethodGet, "/api/v1/jobs", false},
		{http.MethodPost, "/api/v1/jobs", false},
		{http.MethodGet, "/api/v1/documents/TestDocument", false},
	}
	for _, test := range tests {
		request := httptest.NewRequest(test.method, test.path, nil)
		if got := isPublicRoute(request); got != test.want {
			t.Errorf("%s %s: got public=%v, want %v", test.method, test.path, got, test.want)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	server := &Server{}
	handler := server.securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	for name, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
		"Cache-Control":          "no-store",
		"Permissions-Policy":     "camera=(), microphone=(), geolocation=()",
	} {
		if got := response.Header().Get(name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}


func TestRequireAdministrator(t *testing.T) {
	tests := []struct {
		name       string
		user       platformauth.User
		withUser   bool
		wantOK     bool
		wantStatus int
	}{
		{name: "missing identity", wantStatus: http.StatusUnauthorized},
		{name: "ordinary user", user: platformauth.User{Roles: []platformauth.Role{{Name: "Staff"}}}, withUser: true, wantStatus: http.StatusForbidden},
		{name: "administrator", user: platformauth.User{Roles: []platformauth.Role{{Name: "Administrator"}}}, withUser: true, wantOK: true, wantStatus: http.StatusOK},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/v1/background-jobs", nil)
			if test.withUser {
				request = request.WithContext(context.WithValue(request.Context(), authenticatedUserKey, test.user))
			}
			response := httptest.NewRecorder()
			ok := requireAdministrator(response, request)
			if ok != test.wantOK {
				t.Fatalf("got ok=%v, want %v", ok, test.wantOK)
			}
			if test.wantOK && response.Code != http.StatusOK {
				t.Fatalf("administrator guard wrote unexpected status %d", response.Code)
			}
			if !test.wantOK && response.Code != test.wantStatus {
				t.Fatalf("got status %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}

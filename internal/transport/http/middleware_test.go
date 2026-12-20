package httptransport

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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

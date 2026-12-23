package httptransport

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
)

type contextKey string

const authenticatedUserKey contextKey = "authenticated_user"

const (
	loginRateLimitWindow  = time.Minute
	loginRateLimitMax     = 10
	loginRateLimitEntries = 10000
)

type loginAttempt struct {
	windowStarted time.Time
	count         int
}

type loginRateLimiter struct {
	mu      sync.Mutex
	entries map[string]loginAttempt
}

func newLoginRateLimiter() *loginRateLimiter {
	return &loginRateLimiter{entries: make(map[string]loginAttempt)}
}

func (l *loginRateLimiter) allow(ip string, now time.Time) bool {
	if l == nil || ip == "" {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	if attempt, ok := l.entries[ip]; ok {
		if now.Sub(attempt.windowStarted) >= loginRateLimitWindow {
			l.entries[ip] = loginAttempt{windowStarted: now, count: 1}
			return true
		}
		if attempt.count >= loginRateLimitMax {
			return false
		}
		attempt.count++
		l.entries[ip] = attempt
		return true
	}

	if len(l.entries) >= loginRateLimitEntries {
		for key, attempt := range l.entries {
			if now.Sub(attempt.windowStarted) >= loginRateLimitWindow {
				delete(l.entries, key)
			}
		}
		if len(l.entries) >= loginRateLimitEntries {
			return false
		}
	}

	l.entries[ip] = loginAttempt{windowStarted: now, count: 1}
	return true
}

func (s *Server) loginRateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/auth/login" && r.URL.Path != "/api/v1/methods/Auth.login" {
			next.ServeHTTP(w, r)
			return
		}

		ip := r.RemoteAddr
		if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			ip = host
		}
		if s.loginLimiter == nil || !s.loginLimiter.allow(ip, time.Now()) {
			w.Header().Set("Retry-After", "60")
			writeJSON(w, http.StatusTooManyRequests, map[string]string{
				"error": "too many login attempts; try again later",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublicRoute(r) || isMethodCallRoute(r) {
			next.ServeHTTP(w, r)
			return
		}

		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "unauthorized",
			})
			return
		}

		user, err := s.auth.Authenticate(r.Context(), parts[1])
		if err != nil {
			if errors.Is(err, platformauth.ErrInvalidSession) {
				writeJSON(w, http.StatusUnauthorized, map[string]string{
					"error": "invalid or expired session",
				})
				return
			}
			internalError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), authenticatedUserKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func authenticatedUser(ctx context.Context) (platformauth.User, bool) {
	user, ok := ctx.Value(authenticatedUserKey).(platformauth.User)
	return user, ok
}

func (s *Server) requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.logger.Info(
			"http request",
			"method", r.Method,
			"path", r.URL.Path,
		)
		next.ServeHTTP(w, r)
	})
}

func isMethodCallRoute(r *http.Request) bool {
	return r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/v1/methods/")
}

func isPublicRoute(r *http.Request) bool {
	switch r.Method + " " + r.URL.Path {
	case "GET /healthz", "POST /api/v1/auth/login", "POST /api/v1/methods/Auth.login":
		return true
	default:
		return false
	}
}


// requireAdministrator restricts platform-level administrative operations to
// users assigned the built-in Administrator role.
func requireAdministrator(w http.ResponseWriter, r *http.Request) bool {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return false
	}
	for _, role := range user.Roles {
		if role.Name == "Administrator" {
			return true
		}
	}
	writeJSON(w, http.StatusForbidden, map[string]string{"error": "Administrator role is required"})
	return false
}

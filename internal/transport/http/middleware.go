package httptransport

import (
	"context"
	"errors"
	"net/http"
	"strings"

	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
)

type contextKey string

const authenticatedUserKey contextKey = "authenticated_user"

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if isPublicRoute(r) {
			next.ServeHTTP(w, r)
			return
		}

		if r.URL.Path == "/healthz" ||
			(r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/login") ||
			(r.Method == http.MethodGet && r.URL.Path == "/api/v1/jobs") {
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

		token := parts[1]

		user, err := s.auth.Authenticate(r.Context(), token)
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

func isPublicRoute(r *http.Request) bool {
	switch r.Method + " " + r.URL.Path {
	case "GET /healthz",
		"POST /api/v1/auth/login",
		"GET /api/v1/jobs",
		"POST /api/v1/jobs":
		return true

	default:
		return false
	}
}

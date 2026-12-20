package httptransport

import (
	"context"
	"errors"
	"net/http"
	"strings"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
)

type contextKey string

const (
	authenticatedUserKey contextKey = "authenticated_user"
	authenticatedTokenKey contextKey = "authenticated_token"
)

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublicRoute(r) {
			next.ServeHTTP(w, r)
			return
		}
		if s.auth == nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "authentication service is not configured"})
			return
		}
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		token := parts[1]
		user, err := s.auth.Authenticate(r.Context(), token)
		if err != nil {
			if errors.Is(err, platformauth.ErrInvalidSession) {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"})
				return
			}
			internalError(w, err)
			return
		}
		ctx := context.WithValue(r.Context(), authenticatedUserKey, user)
		ctx = context.WithValue(ctx, authenticatedTokenKey, token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func authenticatedUser(ctx context.Context) (platformauth.User, bool) {
	user, ok := ctx.Value(authenticatedUserKey).(platformauth.User)
	return user, ok
}

func authenticatedToken(ctx context.Context) (string, bool) {
	token, ok := ctx.Value(authenticatedTokenKey).(string)
	return token, ok && token != ""
}

func (s *Server) requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.logger.Info("http request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func isPublicRoute(r *http.Request) bool {
	switch r.Method + " " + r.URL.Path {
	case "GET /healthz", "POST /api/v1/auth/login":
		return true
	default:
		return false
	}
}

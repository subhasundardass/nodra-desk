package httptransport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
)

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var request platformauth.LoginRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid login request",
		})
		return
	}

	response, err := s.auth.Login(r.Context(), request)
	if err != nil {
		switch {
		case errors.Is(err, platformauth.ErrInvalidCredentials):
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "invalid email or password",
			})
		case errors.Is(err, platformauth.ErrInactiveUser):
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "user account is inactive",
			})
		default:
			internalError(w, err)
		}
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) currentSession(w http.ResponseWriter, r *http.Request) {
	token, ok := authenticatedToken(r.Context())
	if !ok { writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"}); return }
	session, err := s.auth.CurrentSession(r.Context(), token)
	if err != nil {
		if errors.Is(err, platformauth.ErrInvalidSession) { writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"}); return }
		internalError(w, err); return
	}
	writeJSON(w, http.StatusOK, session)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	token, ok := authenticatedToken(r.Context())
	if !ok { writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"}); return }
	if err := s.auth.Logout(r.Context(), token); err != nil {
		if errors.Is(err, platformauth.ErrInvalidSession) { writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"}); return }
		internalError(w, err); return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	var request platformauth.ChangePasswordRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid password change request",
		})
		return
	}

	err := s.auth.ChangePassword(r.Context(), user.ID, request)
	if err != nil {
		switch {
		case errors.Is(err, platformauth.ErrInvalidCredentials):
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "current password is incorrect",
			})
		case errors.Is(err, platformauth.ErrInactiveUser):
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "user account is inactive",
			})
		default:
			if strings.Contains(err.Error(), "required") ||
				strings.Contains(err.Error(), "different") || strings.Contains(err.Error(), "at least 8 characters") {
				writeJSON(w, http.StatusBadRequest, map[string]string{
					"error": err.Error(),
				})
				return
			}
			internalError(w, err)
		}
		return
	}

	// Password change revokes all sessions, including the current one.
	w.WriteHeader(http.StatusNoContent)
}

package httptransport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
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
			s.internalError(w, err)
		}
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) currentSession(w http.ResponseWriter, r *http.Request) {
	token := bearerToken(r)
	session, err := s.auth.CurrentSession(r.Context(), token)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"})
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if err := s.auth.Logout(r.Context(), bearerToken(r)); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func bearerToken(r *http.Request) string {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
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
				strings.Contains(err.Error(), "different") {
				writeJSON(w, http.StatusBadRequest, map[string]string{
					"error": err.Error(),
				})
				return
			}
			s.internalError(w, err)
		}
		return
	}

	// Password change revokes all sessions, including the current one.
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	var request platformauth.UpdateProfileRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid profile update request"})
		return
	}

	updated, err := s.auth.UpdateProfile(r.Context(), user.ID, request)
	if err != nil {
		switch {
		case errors.Is(err, platformauth.ErrInvalidProfile):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		case errors.Is(err, platformauth.ErrNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user account not found"})
		case errors.Is(err, platformauth.ErrInactiveUser):
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "user account is inactive"})
		default:
			s.internalError(w, err)
		}
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) listSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := s.auth.ListSessions(r.Context(), bearerToken(r))
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"})
		return
	}
	writeJSON(w, http.StatusOK, sessions)
}

func (s *Server) revokeSession(w http.ResponseWriter, r *http.Request) {
	sessionID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || sessionID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid session ID"})
		return
	}
	if err := s.auth.RevokeSession(r.Context(), bearerToken(r), sessionID); err != nil {
		if errors.Is(err, platformauth.ErrInvalidSession) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"})
			return
		}
		if errors.Is(err, platformauth.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "session not found"})
			return
		}
		s.internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}


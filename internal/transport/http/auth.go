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
			internalError(w, err)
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
			internalError(w, err)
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
			internalError(w, err)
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
		internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}


func (s *Server) listAdminUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.auth.ListUsers(r.Context(), bearerToken(r))
	if err != nil { writeAdminError(w, err); return }
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) createAdminUser(w http.ResponseWriter, r *http.Request) {
	var request platformauth.CreateUserRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user request"})
		return
	}
	created, err := s.auth.CreateUser(r.Context(), bearerToken(r), request)
	if err != nil { writeAdminError(w, err); return }
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) updateAdminUser(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || userID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user ID"})
		return
	}
	var request platformauth.UpdateUserRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user update request"})
		return
	}
	updated, err := s.auth.UpdateUser(r.Context(), bearerToken(r), userID, request)
	if err != nil { writeAdminError(w, err); return }
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) listAdminRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := s.auth.ListRoles(r.Context(), bearerToken(r))
	if err != nil { writeAdminError(w, err); return }
	writeJSON(w, http.StatusOK, roles)
}

func (s *Server) createAdminRole(w http.ResponseWriter, r *http.Request) {
	var request platformauth.CreateRoleRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid role request"})
		return
	}
	created, err := s.auth.CreateRole(r.Context(), bearerToken(r), request)
	if err != nil { writeAdminError(w, err); return }
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) updateAdminRole(w http.ResponseWriter, r *http.Request) {
	var request platformauth.UpdateRoleRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid role update request"})
		return
	}
	updated, err := s.auth.UpdateRole(r.Context(), bearerToken(r), r.PathValue("name"), request)
	if err != nil { writeAdminError(w, err); return }
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) deleteAdminRole(w http.ResponseWriter, r *http.Request) {
	if err := s.auth.DeleteRole(r.Context(), bearerToken(r), r.PathValue("name")); err != nil {
		writeAdminError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeAdminError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, platformauth.ErrInvalidSession):
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"})
	case errors.Is(err, platformauth.ErrPermissionDenied):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Administrator role is required"})
	case errors.Is(err, platformauth.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user or role not found"})
	case errors.Is(err, platformauth.ErrInvalidRole), errors.Is(err, platformauth.ErrInvalidProfile):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, platformauth.ErrConflict), errors.Is(err, platformauth.ErrRoleInUse),
		errors.Is(err, platformauth.ErrProtectedRole), errors.Is(err, platformauth.ErrLastAdministrator):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		internalError(w, err)
	}
}

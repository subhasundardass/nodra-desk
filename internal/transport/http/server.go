package httptransport

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

type contextKey string

const authenticatedUserKey contextKey = "authenticated_user"

type Server struct {
	jobs     *jobs.Service
	metadata *metadata.Service
	auth     *platformauth.Service
	logger   *slog.Logger
}

func New(
	j *jobs.Service,
	m *metadata.Service,
	a *platformauth.Service,
	logger *slog.Logger,
) *Server {
	if logger == nil {
		logger = slog.Default()
	}

	return &Server{
		jobs:     j,
		metadata: m,
		auth:     a,
		logger:   logger,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Public routes.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/v1/auth/login", s.login)

	// Protected authentication routes.
	mux.HandleFunc("POST /api/v1/auth/change-password", s.changePassword)

	// Protected application routes.
	mux.HandleFunc("GET /api/v1/jobs", s.listJobs)
	mux.HandleFunc("POST /api/v1/jobs", s.createJob)
	mux.HandleFunc("GET /api/v1/jobs/{id}", s.getJob)
	mux.HandleFunc("POST /api/v1/jobs/{id}/cancel", s.cancelJob)

	mux.HandleFunc("GET /api/v1/meta/doctypes", s.listDocTypes)
	mux.HandleFunc("GET /api/v1/meta/doctypes/{name}", s.getDocType)
	mux.HandleFunc("POST /api/v1/meta/doctypes/validate", s.validateDocType)
	mux.HandleFunc("POST /api/v1/meta/doctypes/{name}/migration-plan", s.planDocTypeMigration)

	return s.requestLog(s.authenticate(mux))
}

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
			// Validation errors are returned as bad requests.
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

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" ||
			(r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/login") {
			next.ServeHTTP(w, r)
			return
		}

		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "unauthorized",
			})
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "unauthorized",
			})
			return
		}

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

func (s *Server) listDocTypes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.metadata.ListPublished())
}

func (s *Server) getDocType(w http.ResponseWriter, r *http.Request) {
	item, err := s.metadata.GetPublished(r.PathValue("name"))
	if errors.Is(err, metadata.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "doctype not found",
		})
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (s *Server) validateDocType(w http.ResponseWriter, r *http.Request) {
	var definition metadata.Definition

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&definition); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid DocType JSON",
		})
		return
	}

	validated, err := s.metadata.Validate(definition)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"valid":      true,
		"definition": validated,
	})
}

func (s *Server) planDocTypeMigration(w http.ResponseWriter, r *http.Request) {
	var definition metadata.Definition

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&definition); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid DocType JSON",
		})
		return
	}

	if definition.Name != r.PathValue("name") {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "path name must match definition name",
		})
		return
	}

	plan, err := s.metadata.Plan(r.Context(), definition)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, plan)
}

func (s *Server) listJobs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	rows, err := s.jobs.List(r.Context(), limit, offset)
	if err != nil {
		internalError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) createJob(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name  string         `json:"name"`
		Input map[string]any `json:"input"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request",
		})
		return
	}

	row, err := s.jobs.Create(r.Context(), request.Name, request.Input)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, row)
}

func (s *Server) getJob(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid id",
		})
		return
	}

	row, err := s.jobs.Get(r.Context(), id)
	if errors.Is(err, jobs.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "job not found",
		})
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, row)
}

func (s *Server) cancelJob(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid id",
		})
		return
	}

	if err := s.jobs.Cancel(r.Context(), id); errors.Is(err, jobs.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "job not found",
		})
		return
	} else if err != nil {
		internalError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func internalError(w http.ResponseWriter, err error) {
	slog.Error("request failed", "error", err)

	writeJSON(w, http.StatusInternalServerError, map[string]string{
		"error": "internal server error",
	})
}

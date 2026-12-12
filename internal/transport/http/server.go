package httptransport

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/incurl/nodra-desk/internal/modules/jobs"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

type Server struct {
	jobs     *jobs.Service
	metadata *metadata.Service
	token    string
	logger   *slog.Logger
}

func New(j *jobs.Service, m *metadata.Service, token string, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{jobs: j, metadata: m, token: token, logger: logger}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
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

func (s *Server) listDocTypes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.metadata.ListPublished())
}

func (s *Server) getDocType(w http.ResponseWriter, r *http.Request) {
	item, err := s.metadata.GetPublished(r.PathValue("name"))
	if errors.Is(err, metadata.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "doctype not found"})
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
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid DocType JSON"})
		return
	}
	validated, err := s.metadata.Validate(definition)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"valid": true, "definition": validated})
}

func (s *Server) planDocTypeMigration(w http.ResponseWriter, r *http.Request) {
	var definition metadata.Definition
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&definition); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid DocType JSON"})
		return
	}
	if definition.Name != r.PathValue("name") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path name must match definition name"})
		return
	}
	plan, err := s.metadata.Plan(r.Context(), definition)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, plan)
}
func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.token == "" {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") || strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") != s.token {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (s *Server) requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.logger.Info("http request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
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
	var req struct {
		Name  string         `json:"name"`
		Input map[string]any `json:"input"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	row, err := s.jobs.Create(r.Context(), req.Name, req.Input)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, row)
}
func (s *Server) getJob(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	row, err := s.jobs.Get(r.Context(), id)
	if errors.Is(err, jobs.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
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
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	if err := s.jobs.Cancel(r.Context(), id); errors.Is(err, jobs.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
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
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

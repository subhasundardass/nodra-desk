package httptransport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	platformjob "github.com/incurl/nodra-desk/platform/job"
)

func (s *Server) listBackgroundJobs(w http.ResponseWriter, r *http.Request) {
	if !requireAdministrator(w, r) {
		return
	}
	if s.backgroundJobs == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "background job engine is unavailable"})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	status := platformjob.Status(r.URL.Query().Get("status"))
	rows, err := s.backgroundJobs.List(r.Context(), limit, offset, status)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) enqueueBackgroundJob(w http.ResponseWriter, r *http.Request) {
	if !requireAdministrator(w, r) {
		return
	}
	if s.backgroundJobs == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "background job engine is unavailable"})
		return
	}
	var request struct {
		Name           string              `json:"name"`
		Payload        platformjob.Payload `json:"payload"`
		Queue          string              `json:"queue"`
		Priority       int                 `json:"priority"`
		RunAt          time.Time           `json:"run_at"`
		MaxAttempts    int                 `json:"max_attempts"`
		TimeoutSeconds int                 `json:"timeout_seconds"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	id, err := s.backgroundJobs.Enqueue(r.Context(), request.Name, request.Payload, platformjob.EnqueueOptions{
		Queue: request.Queue, Priority: request.Priority, RunAt: request.RunAt,
		MaxAttempts: request.MaxAttempts, Timeout: time.Duration(request.TimeoutSeconds) * time.Second,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	row, err := s.backgroundJobs.Get(r.Context(), id)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, row)
}

func (s *Server) getBackgroundJob(w http.ResponseWriter, r *http.Request) {
	if !requireAdministrator(w, r) {
		return
	}
	if s.backgroundJobs == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "background job engine is unavailable"})
		return
	}
	row, err := s.backgroundJobs.Get(r.Context(), r.PathValue("id"))
	if errors.Is(err, platformjob.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (s *Server) cancelBackgroundJob(w http.ResponseWriter, r *http.Request) {
	if !requireAdministrator(w, r) {
		return
	}
	if s.backgroundJobs == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "background job engine is unavailable"})
		return
	}
	err := s.backgroundJobs.Cancel(r.Context(), r.PathValue("id"))
	if errors.Is(err, platformjob.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) createBackgroundSchedule(w http.ResponseWriter, r *http.Request) {
	if !requireAdministrator(w, r) {
		return
	}
	if s.backgroundJobs == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "background job engine is unavailable"})
		return
	}
	var request struct {
		Name            string              `json:"name"`
		Payload         platformjob.Payload `json:"payload"`
		Queue           string              `json:"queue"`
		Priority        int                 `json:"priority"`
		IntervalSeconds int                 `json:"interval_seconds"`
		MaxAttempts     int                 `json:"max_attempts"`
		TimeoutSeconds  int                 `json:"timeout_seconds"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	id, err := s.backgroundJobs.ScheduleEvery(r.Context(), request.Name, request.Payload, time.Duration(request.IntervalSeconds)*time.Second, platformjob.EnqueueOptions{
		Queue: request.Queue, Priority: request.Priority, MaxAttempts: request.MaxAttempts,
		Timeout: time.Duration(request.TimeoutSeconds) * time.Second,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (s *Server) cancelBackgroundSchedule(w http.ResponseWriter, r *http.Request) {
	if !requireAdministrator(w, r) {
		return
	}
	if s.backgroundJobs == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "background job engine is unavailable"})
		return
	}
	err := s.backgroundJobs.CancelSchedule(r.Context(), r.PathValue("id"))
	if errors.Is(err, platformjob.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "schedule not found"})
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

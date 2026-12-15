package httptransport

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	platformquery "github.com/incurl/nodra-desk/internal/platform/query"
	platformreports "github.com/incurl/nodra-desk/internal/platform/reports"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

func reportAccess(r *http.Request) (string, []string, bool, bool) {
	user, ok := authenticatedUser(r.Context())
	if !ok { return "", nil, false, false }
	roles := make([]string, 0, len(user.Roles))
	canManage := false
	for _, role := range user.Roles {
		name := strings.TrimSpace(role.Name)
		if name == "" { continue }
		roles = append(roles, name)
		if strings.EqualFold(name, "Administrator") || strings.EqualFold(name, "System Manager") { canManage = true }
	}
	return strconv.Itoa(user.ID), roles, canManage, true
}

func (s *Server) reportRepository(w http.ResponseWriter) (*platformreports.Repository, bool) {
	repository := s.runtime.ReportRepository()
	if repository == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"report catalog is unavailable"})
		return nil, false
	}
	return repository, true
}

func decodeReportDefinition(w http.ResponseWriter, r *http.Request) (platformreports.Definition, bool) {
	var definition platformreports.Definition
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&definition); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid report definition"})
		return definition, false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid report definition"})
		return definition, false
	}
	return definition, true
}

func (s *Server) listReports(w http.ResponseWriter, r *http.Request) {
	owner, _, canManage, ok := reportAccess(r)
	if !ok { writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"unauthorized"}); return }
	repository, ok := s.reportRepository(w); if !ok { return }
	items, err := repository.List(r.Context(), owner, canManage)
	if err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not load reports"}); return }
	writeJSON(w, http.StatusOK, map[string]any{"items":items})
}

func (s *Server) getSavedReport(w http.ResponseWriter, r *http.Request) {
	owner, _, canManage, ok := reportAccess(r)
	if !ok { writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"unauthorized"}); return }
	repository, ok := s.reportRepository(w); if !ok { return }
	item, err := repository.Get(r.Context(), strings.TrimSpace(r.PathValue("name")), owner, canManage)
	if err != nil { writeReportError(w, err); return }
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) saveReport(w http.ResponseWriter, r *http.Request) {
	owner, roles, canManage, ok := reportAccess(r)
	if !ok { writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"unauthorized"}); return }
	definition, ok := decodeReportDefinition(w, r); if !ok { return }
	if r.Method == http.MethodPut {
		definition.Name = strings.TrimSpace(r.PathValue("name"))
		if definition.Name == "" { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"report name is required"}); return }
	}
	if err := s.runtime.ValidateQuery(r.Context(), platformruntime.Request{
		Resource: definition.DocType, Method: definition.DocType + ".query", Roles: roles,
	}, definition.Query); err != nil {
		writeDocumentError(w, err)
		return
	}
	repository, ok := s.reportRepository(w); if !ok { return }
	saved, err := repository.Save(r.Context(), owner, definition, canManage)
	if err != nil { writeReportError(w, err); return }
	status := http.StatusCreated
	if r.Method == http.MethodPut { status = http.StatusOK }
	writeJSON(w, status, saved)
}

func (s *Server) deleteReport(w http.ResponseWriter, r *http.Request) {
	owner, _, canManage, ok := reportAccess(r)
	if !ok { writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"unauthorized"}); return }
	repository, ok := s.reportRepository(w); if !ok { return }
	if err := repository.Delete(r.Context(), strings.TrimSpace(r.PathValue("name")), owner, canManage); err != nil {
		writeReportError(w, err); return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) runSavedReport(w http.ResponseWriter, r *http.Request) {
	owner, roles, canManage, ok := reportAccess(r)
	if !ok { writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"unauthorized"}); return }
	repository, ok := s.reportRepository(w); if !ok { return }
	definition, err := repository.Get(r.Context(), strings.TrimSpace(r.PathValue("name")), owner, canManage)
	if err != nil { writeReportError(w, err); return }
	result, err := s.runtime.Query(r.Context(), platformruntime.Request{
		Resource: definition.DocType, Method: definition.DocType + ".query", Roles: roles,
	}, definition.Query)
	if err != nil { writeDocumentError(w, err); return }
	writeJSON(w, http.StatusOK, result)
}

func writeReportError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, platformreports.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error":"report not found"})
	case errors.Is(err, platformreports.ErrForbidden):
		writeJSON(w, http.StatusForbidden, map[string]string{"error":"report access denied"})
	case errors.Is(err, platformreports.ErrConflict):
		writeJSON(w, http.StatusConflict, map[string]string{"error":"report already exists"})
	case errors.Is(err, platformreports.ErrInvalidDefinition):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"report operation failed"})
	}
}

// runReport executes an ad-hoc metadata-validated query. Callers cannot choose
// a physical table or provide SQL fragments.
func (s *Server) runReport(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"unauthorized"})
		return
	}
	doctype := strings.TrimSpace(r.PathValue("doctype"))
	if doctype == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"doctype is required"})
		return
	}
	var request platformquery.Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid report query"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid report query"})
		return
	}
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		if name := strings.TrimSpace(role.Name); name != "" { roles = append(roles, name) }
	}
	result, err := s.runtime.Query(r.Context(), platformruntime.Request{
		Resource: doctype, Method: doctype + ".query", Roles: roles,
	}, request)
	if err != nil {
		if errors.Is(err, platformquery.ErrInvalidQuery) || errors.Is(err, platformquery.ErrUnsupported) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid report query"})
			return
		}
		writeDocumentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) exportReportCSV(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"unauthorized"})
		return
	}
	doctype := strings.TrimSpace(r.PathValue("doctype"))
	if doctype == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"doctype is required"})
		return
	}
	var request platformquery.Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid report query"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid report query"})
		return
	}
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		if name := strings.TrimSpace(role.Name); name != "" { roles = append(roles, name) }
	}
	csvContent, truncated, err := s.runtime.ExportCSV(r.Context(), platformruntime.Request{
		Resource: doctype, Method: doctype + ".query", Roles: roles,
	}, request)
	if err != nil {
		if errors.Is(err, platformquery.ErrInvalidQuery) || errors.Is(err, platformquery.ErrUnsupported) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid report query"})
			return
		}
		writeDocumentError(w, err)
		return
	}
	filename := strings.Map(func(char rune) rune {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_' {
			return char
		}
		return '-'
	}, doctype)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"-report.csv\"")
	w.Header().Set("X-Export-Truncated", strconv.FormatBool(truncated))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(csvContent))
}

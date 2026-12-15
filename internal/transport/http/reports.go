package httptransport

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	platformquery "github.com/incurl/nodra-desk/internal/platform/query"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

// runReport executes a metadata-validated report query. The report's DocType
// comes from the URL; callers cannot choose a table or SQL fragment.
func (s *Server) runReport(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	doctype := strings.TrimSpace(r.PathValue("doctype"))
	if doctype == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "doctype is required"})
		return
	}

	var request platformquery.Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid report query"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid report query"})
		return
	}

	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		if name := strings.TrimSpace(role.Name); name != "" {
			roles = append(roles, name)
		}
	}
	result, err := s.runtime.Query(r.Context(), platformruntime.Request{
		Resource: doctype,
		Method: doctype + ".query",
		Roles: roles,
	}, request)
	if err != nil {
		if errors.Is(err, platformquery.ErrInvalidQuery) || errors.Is(err, platformquery.ErrUnsupported) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid report query"})
			return
		}
		writeDocumentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

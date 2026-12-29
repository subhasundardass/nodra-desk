package httptransport

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func (s *Server) listDocTypes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.metadata.ListPublished())
}

func (s *Server) listDocTypeCatalog(w http.ResponseWriter, r *http.Request) {
	items, err := s.catalog.List(r.Context(), s.metadata.ListPublished())
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) publishDocType(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	isAdministrator := false
	for _, role := range user.Roles {
		if role.Name == "Administrator" {
			isAdministrator = true
			break
		}
	}
	if !isAdministrator {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Administrator role is required to publish DocTypes"})
		return
	}

	var definition metadata.Definition
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&definition); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid DocType JSON"})
		return
	}
	published, err := s.metadata.Publish(r.Context(), definition)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, published)
}

func (s *Server) getDocType(w http.ResponseWriter, r *http.Request) {
	item, err := s.metadata.GetPublished(r.PathValue("name"))
	if errors.Is(err, metadata.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "doctype not found"})
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) validateDocType(w http.ResponseWriter, r *http.Request) {
	if !requireAdministrator(w, r) {
		return
	}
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
	if !requireAdministrator(w, r) {
		return
	}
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

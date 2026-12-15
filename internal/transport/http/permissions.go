package httptransport

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/permissions"
)

type rolePermissionsPayload struct { Permissions []permissions.RolePermission `json:"permissions"` }
type workflowPermissionsPayload struct { Permissions []permissions.WorkflowPermission `json:"permissions"` }

func (s *Server) isPermissionAdministrator(r *http.Request) bool {
	user, ok := authenticatedUser(r.Context())
	if !ok { return false }
	for _, role := range user.Roles {
		name := strings.ToLower(strings.TrimSpace(role.Name))
		if name == "administrator" || name == "system manager" { return true }
	}
	return false
}

func (s *Server) requirePermissionAdministrator(w http.ResponseWriter, r *http.Request) bool {
	if s.isPermissionAdministrator(r) { return true }
	writeJSON(w, http.StatusForbidden, map[string]string{"error":"administrator role required"})
	return false
}

func (s *Server) getRolePermissions(w http.ResponseWriter, r *http.Request) {
	if !s.requirePermissionAdministrator(w, r) { return }
	role := strings.TrimSpace(r.PathValue("role"))
	if role == "" { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"role is required"}); return }
	records, err := s.runtime.RolePermissions(r.Context(), role)
	if err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not load role permissions"}); return }
	writeJSON(w, http.StatusOK, rolePermissionsPayload{Permissions:records})
}

func (s *Server) saveRolePermissions(w http.ResponseWriter, r *http.Request) {
	if !s.requirePermissionAdministrator(w, r) { return }
	role := strings.TrimSpace(r.PathValue("role"))
	if role == "" { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"role is required"}); return }
	var body rolePermissionsPayload
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid permissions payload"}); return }
	if err := s.runtime.SaveRolePermissions(r.Context(), role, body.Permissions); err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":err.Error()}); return }
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getWorkflowPermissions(w http.ResponseWriter, r *http.Request) {
	if !s.requirePermissionAdministrator(w, r) { return }
	doctype := strings.TrimSpace(r.PathValue("doctype"))
	if doctype == "" { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"doctype is required"}); return }
	records, err := s.runtime.WorkflowPermissions(r.Context(), doctype)
	if err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not load workflow permissions"}); return }
	writeJSON(w, http.StatusOK, workflowPermissionsPayload{Permissions:records})
}

func (s *Server) saveWorkflowPermissions(w http.ResponseWriter, r *http.Request) {
	if !s.requirePermissionAdministrator(w, r) { return }
	doctype := strings.TrimSpace(r.PathValue("doctype"))
	if doctype == "" { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"doctype is required"}); return }
	var body workflowPermissionsPayload
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid workflow permissions payload"}); return }
	if err := s.runtime.SaveWorkflowPermissions(r.Context(), doctype, body.Permissions); err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":err.Error()}); return }
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) transitionDocument(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "transition")
	if err != nil { writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"unauthorized"}); return }
	if request.Document == "" { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"document name is required"}); return }
	action := strings.TrimSpace(r.PathValue("action"))
	if err := s.runtime.Transition(r.Context(), request, action); err != nil { writeDocumentError(w, err); return }
	w.WriteHeader(http.StatusNoContent)
}


func (s *Server) listPermissionRoles(w http.ResponseWriter, r *http.Request) {
	if !s.requirePermissionAdministrator(w, r) { return }
	roles, err := s.auth.ListRoles(r.Context())
	if err != nil { writeJSON(w, http.StatusInternalServerError, map[string]string{"error":"could not load roles"}); return }
	names := make([]string, 0, len(roles))
	for _, role := range roles { names = append(names, role.Name) }
	writeJSON(w, http.StatusOK, map[string]any{"roles": names})
}

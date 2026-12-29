package httptransport

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"log/slog"
	"strconv"
	"strings"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/incurl/nodra-desk/platform/documents"
	platformfiles "github.com/incurl/nodra-desk/platform/files"
	platformjob "github.com/incurl/nodra-desk/platform/job"
	platformmetadata "github.com/incurl/nodra-desk/platform/metadata"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

type documentRequest struct {
	Name   string         `json:"name"`
	Values map[string]any `json:"values"`
}

type methodCallRequest struct {
	Document string         `json:"document"`
	Values   map[string]any `json:"values"`
}

func (s *Server) documentRequest(
	r *http.Request,
	method string,
) (platformruntime.Request, error) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		return platformruntime.Request{}, errors.New("unauthorized")
	}

	doctype := strings.TrimSpace(r.PathValue("doctype"))
	if doctype == "" {
		return platformruntime.Request{}, errors.New("doctype is required")
	}

	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		if name := strings.TrimSpace(role.Name); name != "" {
			roles = append(roles, name)
		}
	}

	request := platformruntime.Request{
		Resource: doctype,
		Method: doctype + "." + method,
		Roles: roles,
		ActorID: user.ID,
		Document: strings.TrimSpace(r.PathValue("name")),
	}
	return platformruntime.WithRolePermissions(request, rolePermissionMap(user.Roles)), nil
}

func (s *Server) listDocuments(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "get")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	limit, offset := 20, 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, parseErr := strconv.Atoi(raw)
		if parseErr != nil || value < 1 || value > 100 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "limit must be between 1 and 100"})
			return
		}
		limit = value
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		value, parseErr := strconv.Atoi(raw)
		if parseErr != nil || value < 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "offset must be a non-negative integer"})
			return
		}
		offset = value
	}

	filters := map[string]string{}
	if raw := r.URL.Query().Get("filters"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &filters); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "filters must be a JSON object of string values"})
			return
		}
	}
	result, err := s.runtime.List(r.Context(), request, documents.ListOptions{
		Search:    r.URL.Query().Get("q"),
		Filters:   filters,
		SortBy:    r.URL.Query().Get("sort_by"),
		SortOrder: r.URL.Query().Get("sort_order"),
		Limit:     limit,
		Offset:    offset,
	})
	if err != nil {
		s.writeDocumentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) getDocument(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "get")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	document, err := s.runtime.Get(r.Context(), request)
	if err != nil {
		s.writeDocumentError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, document)
}

func (s *Server) createDocument(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "create")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	body, ok := decodeDocumentRequest(w, r)
	if !ok {
		return
	}

	if body.Values == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document values are required"})
		return
	}

	request.Document = strings.TrimSpace(body.Name)
	request.Values = body.Values

	generatedName, err := s.runtime.CreateWithResult(r.Context(), request)
	if err != nil {
		s.writeDocumentError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"doctype": request.Resource,
		"name":    generatedName,
	})
}

func (s *Server) updateDocument(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "update")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	if request.Document == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document name is required"})
		return
	}

	body, ok := decodeDocumentRequest(w, r)
	if !ok {
		return
	}

	if body.Values == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document values are required"})
		return
	}

	request.Values = body.Values

	if err := s.runtime.Update(r.Context(), request); err != nil {
		s.writeDocumentError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteDocument(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "delete")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	if request.Document == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document name is required"})
		return
	}

	if err := s.runtime.Delete(r.Context(), request); err != nil {
		s.writeDocumentError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) submitDocument(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "submit")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	if request.Document == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document name is required"})
		return
	}

	if err := s.runtime.Submit(r.Context(), request); err != nil {
		s.writeDocumentError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) cancelDocument(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "cancel")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	if request.Document == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document name is required"})
		return
	}

	if err := s.runtime.Cancel(r.Context(), request); err != nil {
		s.writeDocumentError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) writeDocumentError(w http.ResponseWriter, err error) {
	writeDocumentErrorWithOptions(w, err, s.developerErrors, s.logger)
}

func writeDocumentError(w http.ResponseWriter, err error) {
	writeDocumentErrorWithOptions(w, err, false, slog.Default())
}

func writeDocumentErrorWithOptions(w http.ResponseWriter, err error, developerErrors bool, logger *slog.Logger) {
	switch {
	case errors.Is(err, platformauth.ErrInvalidCredentials):
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid email or password"})
	case errors.Is(err, platformauth.ErrInvalidSession):
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"})
	case errors.Is(err, platformauth.ErrInactiveUser):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "user account is inactive"})
	case errors.Is(err, platformauth.ErrInvalidProfile):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, platformauth.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "authentication resource not found"})
	case errors.Is(err, platformruntime.ErrValidation):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "document validation failed",
		})

	case errors.Is(err, platformjob.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "background job or schedule not found"})
	case errors.Is(err, platformjob.ErrNoHandler):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, platformfiles.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "file not found"})
	case errors.Is(err, platformmetadata.ErrNotFound), errors.Is(err, documents.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "document not found"})

	case errors.Is(err, platformfiles.ErrInvalid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, platformruntime.ErrPermissionDenied):
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "permission denied",
		})

	case errors.Is(err, platformruntime.ErrResourceNotRegistered),
		errors.Is(err, platformruntime.ErrMethodNotRegistered):
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "resource or method not found",
		})

	case errors.Is(err, platformruntime.ErrInvalidRequest):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request",
		})

	default:
		writeInternalErrorWithOptions(w, err, developerErrors, logger)
	}
}

func decodeDocumentRequest(w http.ResponseWriter, r *http.Request) (documentRequest, bool) {
	var body documentRequest

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&body); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{
				"error": "request body too large",
			})
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "invalid document request",
			})
		}
		return documentRequest{}, false
	}

	// Reject trailing JSON or multiple JSON objects.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid document request",
		})
		return documentRequest{}, false
	}

	return body, true
}

// Call Method
func (s *Server) callMethod(w http.ResponseWriter, r *http.Request) {
	methodName := strings.TrimSpace(r.PathValue("method"))
	resource, operation, qualified := strings.Cut(methodName, ".")
	if !qualified || strings.TrimSpace(resource) == "" || strings.TrimSpace(operation) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "method must be qualified as Resource.method",
		})
		return
	}

	if methodName != "Auth.login" && bearerToken(r) == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	user, authenticated := authenticatedUser(r.Context())
	publicLogin := methodName == "Auth.login"
	if !publicLogin && !authenticated {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	var body methodCallRequest
	maxBodySize := int64(1 << 20)
	if methodName == "File.upload" {
		maxBodySize = 48 << 20
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodySize))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "method request is too large"})
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid method request"})
		}
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid method request"})
		return
	}

	var roles []string
	actorID := 0
	if authenticated {
		roles = make([]string, 0, len(user.Roles))
		for _, role := range user.Roles {
			if name := strings.TrimSpace(role.Name); name != "" {
				roles = append(roles, name)
			}
		}
		actorID = user.ID
	}

	request := platformruntime.Request{
		Resource: strings.TrimSpace(resource),
		Method: methodName,
		Roles: roles,
		ActorID: actorID,
		SessionToken: bearerToken(r),
		Document: strings.TrimSpace(body.Document),
		Values: body.Values,
	}
	if authenticated {
		request = platformruntime.WithRolePermissions(request, rolePermissionMap(user.Roles))
	}
	result, err := s.runtime.Call(r.Context(), request)
	if err != nil {
		s.writeDocumentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": result})
}

// searchLinks returns reference options visible to the authenticated user.
func (s *Server) searchLinks(w http.ResponseWriter, r *http.Request) {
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
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(query) > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "search query is too long"})
		return
	}
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "limit must be between 1 and 100"})
			return
		}
		limit = value
	}
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		if name := strings.TrimSpace(role.Name); name != "" {
			roles = append(roles, name)
		}
	}
	request := platformruntime.Request{Resource: doctype, Roles: roles, ActorID: user.ID}
	request = platformruntime.WithRolePermissions(request, rolePermissionMap(user.Roles))
	options, err := s.runtime.SearchLinks(r.Context(), request, query, limit)
	if err != nil {
		s.writeDocumentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, options)
}


func rolePermissionMap(roles []platformauth.Role) map[string][]string {
	result := make(map[string][]string, len(roles))
	for _, role := range roles { result[role.Name] = append([]string(nil), role.Permissions...) }
	return result
}

func humanizeInternalError(err error) string {
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "no such table") ||
		(strings.Contains(message, "does not exist") && strings.Contains(message, "relation")) {
		return "A required DocType database table is missing. Run `nodra db migrate` and try again."
	}
	return "Nodra could not complete this request because an unexpected error occurred. Expand Developer details to find the source location."
}

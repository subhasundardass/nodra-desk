package httptransport

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/documents"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

type documentRequest struct {
	Name             string         `json:"name"`
	Values           map[string]any `json:"values"`
	ExpectedRevision int            `json:"expected_revision,omitempty"`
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

	return platformruntime.Request{
		Resource: doctype,
		Method:   doctype + "." + method,
		Roles:    roles,
		Document: strings.TrimSpace(r.PathValue("name")),
	}, nil
}


func (s *Server) listDocuments(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "list")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	limit, err := queryInt(r, "limit", 50)
	if err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid limit"}); return }
	if limit == 0 { limit = 50 }
	offset, err := queryInt(r, "offset", 0)
	if err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid offset"}); return }
	descending := false
	if raw := r.URL.Query().Get("desc"); raw != "" {
		descending, err = strconv.ParseBool(raw)
		if err != nil { writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid desc value"}); return }
	}
	options := documents.ListOptions{
		Limit: limit, Offset: offset, Search: r.URL.Query().Get("search"),
		Owner: r.URL.Query().Get("owner"), SortBy: r.URL.Query().Get("sort_by"),
		Descending: descending,
	}
	if raw := r.URL.Query().Get("docstatus"); raw != "" {
		status, parseErr := strconv.Atoi(raw)
		if parseErr != nil || status < 0 || status > 99 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error":"invalid docstatus"})
			return
		}
		options.DocStatus = &status
	}
	request.ListOptions = options
	items, total, err := s.runtime.List(r.Context(), request)
	if err != nil { writeDocumentError(w, err); return }
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "limit": limit, "offset": offset,
	})
}

func queryInt(r *http.Request, key string, fallback int) (int, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" { return fallback, nil }
	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 { return 0, errors.New("invalid query integer") }
	return value, nil
}

func (s *Server) getDocument(w http.ResponseWriter, r *http.Request) {
	request, err := s.documentRequest(r, "get")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	document, err := s.runtime.Get(r.Context(), request)
	if err != nil {
		writeDocumentError(w, err)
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

	if strings.TrimSpace(body.Name) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document name is required"})
		return
	}

	if body.Values == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document values are required"})
		return
	}

	request.Document = strings.TrimSpace(body.Name)
	request.Values = body.Values

	if err := s.runtime.Create(r.Context(), request); err != nil {
		writeDocumentError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"doctype": request.Resource,
		"name":    request.Document,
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
	request.ExpectedRevision = body.ExpectedRevision

	if err := s.runtime.Update(r.Context(), request); err != nil {
		writeDocumentError(w, err)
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
		writeDocumentError(w, err)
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
		writeDocumentError(w, err)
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
		writeDocumentError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeDocumentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, platformruntime.ErrValidation):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "document validation failed",
		})

	case errors.Is(err, documents.ErrConflict), errors.Is(err, platformruntime.ErrDocumentNotEditable), errors.Is(err, platformruntime.ErrDocumentNotDeletable):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "document conflict"})

	case errors.Is(err, documents.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "document not found",
		})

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
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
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
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	methodName := strings.TrimSpace(r.PathValue("method"))
	if methodName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "method is required",
		})
		return
	}

	var body methodCallRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid method request",
		})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid method request",
		})
		return
	}

	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		if name := strings.TrimSpace(role.Name); name != "" {
			roles = append(roles, name)
		}
	}

	result, err := s.runtime.Call(r.Context(), platformruntime.Request{
		Method:   methodName,
		Roles:    roles,
		Document: strings.TrimSpace(body.Document),
		Values:   body.Values,
	})
	if err != nil {
		writeDocumentError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"result": result,
	})
}

package httptransport

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	platformfiles "github.com/incurl/nodra-desk/platform/files"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

const maxUploadRequestSize int64 = platformfiles.DefaultMaxSize + (1 << 20)

type fileResponse struct {
	Name              string    `json:"name"`
	FileName          string    `json:"file_name"`
	MIMEType          string    `json:"mime_type"`
	Size              int64     `json:"size"`
	Checksum          string    `json:"checksum"`
	Private           bool      `json:"private"`
	Owner             string    `json:"owner"`
	AttachedToDocType string    `json:"attached_to_doctype,omitempty"`
	AttachedToName    string    `json:"attached_to_name,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func toFileResponse(file platformfiles.File) fileResponse {
	return fileResponse{
		Name:              file.Name,
		FileName:          file.FileName,
		MIMEType:          file.MIMEType,
		Size:              file.Size,
		Checksum:          file.Checksum,
		Private:           file.Private,
		Owner:             file.Owner,
		AttachedToDocType: file.AttachedToDocType,
		AttachedToName:    file.AttachedToName,
		CreatedAt:         file.CreatedAt,
		UpdatedAt:         file.UpdatedAt,
	}
}

func (s *Server) uploadFile(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	if s.runtime == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "file service unavailable"})
		return
	}
	service := s.runtime.FileService()
	if service == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "file service unavailable"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadRequestSize)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "file upload is too large"})
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart file upload"})
		}
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	source, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file field is required"})
		return
	}
	defer source.Close()

	doctype := strings.TrimSpace(r.FormValue("attached_to_doctype"))
	documentName := strings.TrimSpace(r.FormValue("attached_to_name"))
	if (doctype == "") != (documentName == "") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "both attachment fields are required"})
		return
	}

	roles := userRoleNames(user)
	if doctype != "" {
		request := platformruntime.Request{
			Resource: doctype,
			Method:   doctype + ".update",
			Roles:    roles,
			ActorID:  user.ID,
			Document: documentName,
		}
		if err := s.runtime.Validate(request, "update"); err != nil {
			s.writeDocumentError(w, err)
			return
		}
		if _, err := s.runtime.Get(r.Context(), request); err != nil {
			s.writeDocumentError(w, err)
			return
		}
	}

	public := strings.EqualFold(strings.TrimSpace(r.FormValue("public")), "true")
	if public && !hasAdministratorRole(user) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "only an Administrator can upload public files"})
		return
	}

	created, err := service.Upload(r.Context(), platformfiles.UploadInput{
		FileName:          header.Filename,
		Owner:             strconv.Itoa(user.ID),
		Public:            public,
		AttachedToDocType: doctype,
		AttachedToName:    documentName,
		ContentType:       header.Header.Get("Content-Type"),
	}, source)
	if err != nil {
		if errors.Is(err, platformfiles.ErrInvalid) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		s.internalError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toFileResponse(created))
}

func (s *Server) downloadFile(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	if s.runtime == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "file service unavailable"})
		return
	}
	service := s.runtime.FileService()
	if service == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "file service unavailable"})
		return
	}

	name := strings.TrimSpace(r.PathValue("name"))
	file, err := service.Get(r.Context(), name)
	if err != nil {
		s.writeFileError(w, err)
		return
	}
	if !canAccessFile(user, file) {
		if file.AttachedToDocType == "" || !canReadAttachedDocument(s, r, user, file) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "permission denied"})
			return
		}
	}

	file, reader, err := service.Open(r.Context(), name)
	if err != nil {
		s.writeFileError(w, err)
		return
	}
	defer reader.Close()

	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": file.FileName})
	w.Header().Set("Content-Type", file.MIMEType)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", strconv.FormatInt(file.Size, 10))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if _, err := io.Copy(w, reader); err != nil {
		s.logger.Error("stream uploaded file", "file", name, "error", err)
	}
}

func (s *Server) deleteFile(w http.ResponseWriter, r *http.Request) {
	user, ok := authenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	if s.runtime == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "file service unavailable"})
		return
	}
	service := s.runtime.FileService()
	if service == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "file service unavailable"})
		return
	}

	name := strings.TrimSpace(r.PathValue("name"))
	file, err := service.Get(r.Context(), name)
	if err != nil {
		s.writeFileError(w, err)
		return
	}
	if !canManageFile(user, file) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "permission denied"})
		return
	}
	if err := service.Delete(r.Context(), name); err != nil {
		s.writeFileError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func canAccessFile(user platformauth.User, file platformfiles.File) bool {
	return !file.Private || canManageFile(user, file)
}

func canManageFile(user platformauth.User, file platformfiles.File) bool {
	return hasAdministratorRole(user) || file.Owner == strconv.Itoa(user.ID)
}

func hasAdministratorRole(user platformauth.User) bool {
	for _, role := range user.Roles {
		if role.Name == "Administrator" {
			return true
		}
	}
	return false
}

func userRoleNames(user platformauth.User) []string {
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		if name := strings.TrimSpace(role.Name); name != "" {
			roles = append(roles, name)
		}
	}
	return roles
}

func canReadAttachedDocument(s *Server, r *http.Request, user platformauth.User, file platformfiles.File) bool {
	request := platformruntime.Request{
		Resource: file.AttachedToDocType,
		Method:   file.AttachedToDocType + ".get",
		Roles:    userRoleNames(user),
		ActorID:  user.ID,
		Document: file.AttachedToName,
	}
	_, err := s.runtime.Get(r.Context(), request)
	return err == nil
}

func (s *Server) writeFileError(w http.ResponseWriter, err error) {
	if errors.Is(err, platformfiles.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "file not found"})
		return
	}
	s.writeDocumentError(w, fmt.Errorf("file operation: %w", err))
}

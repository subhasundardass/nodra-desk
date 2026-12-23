package desktop

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"strconv"
	"strings"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	platformfiles "github.com/incurl/nodra-desk/platform/files"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

type FileInfo struct {
	Name              string `json:"name"`
	FileName          string `json:"file_name"`
	MIMEType          string `json:"mime_type"`
	Size              int64  `json:"size"`
	Checksum          string `json:"checksum"`
	Private           bool   `json:"private"`
	Owner             string `json:"owner"`
	AttachedToDocType string `json:"attached_to_doctype,omitempty"`
	AttachedToName    string `json:"attached_to_name,omitempty"`
}

type FileUploadRequest struct {
	FileName          string `json:"file_name"`
	MIMEType          string `json:"mime_type"`
	ContentBase64     string `json:"content_base64"`
	Public            bool   `json:"public"`
	AttachedToDocType string `json:"attached_to_doctype,omitempty"`
	AttachedToName    string `json:"attached_to_name,omitempty"`
}

type FileContent struct {
	File          FileInfo `json:"file"`
	ContentBase64 string   `json:"content_base64"`
}

func fileInfo(file platformfiles.File) FileInfo {
	return FileInfo{Name: file.Name, FileName: file.FileName, MIMEType: file.MIMEType, Size: file.Size,
		Checksum: file.Checksum, Private: file.Private, Owner: file.Owner,
		AttachedToDocType: file.AttachedToDocType, AttachedToName: file.AttachedToName}
}

func (s *Service) UploadFile(ctx context.Context, token string, request FileUploadRequest) (FileInfo, error) {
	user, err := s.authenticatedUser(ctx, token)
	if err != nil {
		return FileInfo{}, err
	}
	service := s.runtime.FileService()
	if service == nil {
		return FileInfo{}, errors.New("file service is unavailable")
	}
	if request.Public && !isAdministrator(user) {
		return FileInfo{}, errors.New("only an Administrator can upload public files")
	}
	doctype, document := strings.TrimSpace(request.AttachedToDocType), strings.TrimSpace(request.AttachedToName)
	if (doctype == "") != (document == "") {
		return FileInfo{}, errors.New("both attachment fields are required")
	}
	if doctype != "" {
		attachmentRequest := platformruntime.Request{Resource: doctype, Method: doctype + ".update",
			Roles: roleNames(user), ActorID: user.ID, Document: document}
		if err := s.runtime.Validate(attachmentRequest, "update"); err != nil {
			return FileInfo{}, err
		}
		if _, err := s.runtime.Get(ctx, platformruntime.Request{Resource: doctype, Method: doctype + ".get",
			Roles: roleNames(user), ActorID: user.ID, Document: document}); err != nil {
			return FileInfo{}, err
		}
	}
	maxEncodedSize := ((platformfiles.DefaultMaxSize + 2) / 3) * 4
	if int64(len(request.ContentBase64)) > maxEncodedSize {
		return FileInfo{}, errors.New("file upload is too large")
	}
	content, err := base64.StdEncoding.DecodeString(request.ContentBase64)
	if err != nil {
		return FileInfo{}, errors.New("file content must be valid base64")
	}
	created, err := service.Upload(ctx, platformfiles.UploadInput{FileName: request.FileName,
		Owner: strconv.Itoa(user.ID), Public: request.Public, AttachedToDocType: doctype,
		AttachedToName: document, ContentType: request.MIMEType}, bytes.NewReader(content))
	if err != nil {
		return FileInfo{}, err
	}
	return fileInfo(created), nil
}

func (s *Service) GetFile(ctx context.Context, token, name string) (FileContent, error) {
	user, err := s.authenticatedUser(ctx, token)
	if err != nil {
		return FileContent{}, err
	}
	service := s.runtime.FileService()
	if service == nil {
		return FileContent{}, errors.New("file service is unavailable")
	}
	file, err := service.Get(ctx, strings.TrimSpace(name))
	if err != nil {
		return FileContent{}, err
	}
	if !canReadFile(user, file) {
		if file.AttachedToDocType == "" {
			return FileContent{}, errors.New("permission denied")
		}
		_, err = s.runtime.Get(ctx, platformruntime.Request{Resource: file.AttachedToDocType,
			Method: file.AttachedToDocType + ".get", Roles: roleNames(user), ActorID: user.ID, Document: file.AttachedToName})
		if err != nil {
			return FileContent{}, errors.New("permission denied")
		}
	}
	file, reader, err := service.Open(ctx, file.Name)
	if err != nil {
		return FileContent{}, err
	}
	defer reader.Close()
	content, err := io.ReadAll(reader)
	if err != nil {
		return FileContent{}, err
	}
	return FileContent{File: fileInfo(file), ContentBase64: base64.StdEncoding.EncodeToString(content)}, nil
}

func (s *Service) DeleteFile(ctx context.Context, token, name string) error {
	user, err := s.authenticatedUser(ctx, token)
	if err != nil {
		return err
	}
	service := s.runtime.FileService()
	if service == nil {
		return errors.New("file service is unavailable")
	}
	file, err := service.Get(ctx, strings.TrimSpace(name))
	if err != nil {
		return err
	}
	if !isAdministrator(user) && file.Owner != strconv.Itoa(user.ID) {
		return errors.New("permission denied")
	}
	return service.Delete(ctx, file.Name)
}

func (s *Service) authenticatedUser(ctx context.Context, token string) (platformauth.User, error) {
	if s.auth == nil {
		return platformauth.User{}, errors.New("authentication service is required")
	}
	if s.runtime == nil {
		return platformauth.User{}, errors.New("runtime is required")
	}
	return s.auth.Authenticate(ctx, token)
}

func roleNames(user platformauth.User) []string {
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}
	return roles
}

func isAdministrator(user platformauth.User) bool {
	for _, role := range user.Roles {
		if role.Name == "Administrator" {
			return true
		}
	}
	return false
}

func canReadFile(user platformauth.User, file platformfiles.File) bool {
	return !file.Private || isAdministrator(user) || file.Owner == strconv.Itoa(user.ID)
}

package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	platformfiles "github.com/incurl/nodra-desk/platform/files"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

type fileMethodInfo struct {
	Name string `json:"name"`
	FileName string `json:"file_name"`
	MIMEType string `json:"mime_type"`
	Size int64 `json:"size"`
	Checksum string `json:"checksum"`
	Private bool `json:"private"`
	Owner string `json:"owner"`
	AttachedToDocType string `json:"attached_to_doctype,omitempty"`
	AttachedToName string `json:"attached_to_name,omitempty"`
}

type fileMethodContent struct {
	File fileMethodInfo `json:"file"`
	ContentBase64 string `json:"content_base64"`
}

func toFileMethodInfo(file platformfiles.File) fileMethodInfo {
	return fileMethodInfo{Name:file.Name, FileName:file.FileName, MIMEType:file.MIMEType,
		Size:file.Size, Checksum:file.Checksum, Private:file.Private, Owner:file.Owner,
		AttachedToDocType:file.AttachedToDocType, AttachedToName:file.AttachedToName}
}

func registerFileMethods(resources *registry.Registry, methodRegistry *methods.Registry, service *platformfiles.Service) error {
	if resources == nil || methodRegistry == nil || service == nil {
		return errors.New("file method dependencies are required")
	}
	names := []string{"File.upload", "File.get", "File.delete"}
	if err := resources.Register(registry.Resource{Name:"File", Description:"Private and public file storage", Methods:names}); err != nil {
		return fmt.Errorf("register File resource: %w", err)
	}
	register := func(name, description, requiredRole string, handler methods.Handler) error {
		return methodRegistry.Register(methods.Method{Name:name, Resource:"File", Description:description,
			Authenticated:true, RequiredRole:requiredRole, Handler:handler})
	}
	if err := register("File.upload", "Upload a file", "", func(ctx context.Context, call methods.Call) (any, error) {
		fileName, _ := call.Values["file_name"].(string)
		mimeType, _ := call.Values["mime_type"].(string)
		contentBase64, _ := call.Values["content_base64"].(string)
		public, _ := call.Values["public"].(bool)
		doctype, _ := call.Values["attached_to_doctype"].(string)
		documentName, _ := call.Values["attached_to_name"].(string)
		if public && !hasRole(call.Roles, "Administrator") {
			return nil, platformruntime.ErrPermissionDenied
		}
		doctype, documentName = strings.TrimSpace(doctype), strings.TrimSpace(documentName)
		if (doctype == "") != (documentName == "") {
			return nil, fmt.Errorf("%w: both attachment fields are required", platformfiles.ErrInvalid)
		}
		if doctype != "" {
			if err := validateFileAttachment(ctx, doctype, documentName, call.Roles, call.ActorID); err != nil {
				return nil, err
			}
		}
		maxEncodedSize := ((platformfiles.DefaultMaxSize + 2) / 3) * 4
		if int64(len(contentBase64)) > maxEncodedSize {
			return nil, fmt.Errorf("%w: file upload is too large", platformfiles.ErrInvalid)
		}
		content, err := base64.StdEncoding.DecodeString(contentBase64)
		if err != nil {
			return nil, fmt.Errorf("%w: file content must be valid base64", platformfiles.ErrInvalid)
		}
		created, err := service.Upload(ctx, platformfiles.UploadInput{FileName:fileName, Owner:strconv.Itoa(call.ActorID),
			Public:public, AttachedToDocType:doctype, AttachedToName:documentName, ContentType:mimeType}, bytes.NewReader(content))
		if err != nil { return nil, err }
		return toFileMethodInfo(created), nil
	}); err != nil { return err }
	if err := register("File.get", "Get file metadata and content", "", func(ctx context.Context, call methods.Call) (any, error) {
		name, _ := call.Values["name"].(string)
		file, err := service.Get(ctx, strings.TrimSpace(name))
		if err != nil { return nil, err }
		if !canReadStoredFile(file, call.Roles, call.ActorID) {
			if file.AttachedToDocType == "" {
				return nil, platformruntime.ErrPermissionDenied
			}
			if _, err := runtimeDocumentGet(ctx, file.AttachedToDocType, file.AttachedToName, call.Roles, call.ActorID); err != nil {
				return nil, platformruntime.ErrPermissionDenied
			}
		}
		file, reader, err := service.Open(ctx, file.Name)
		if err != nil { return nil, err }
		defer reader.Close()
		content, err := io.ReadAll(io.LimitReader(reader, platformfiles.DefaultMaxSize+1))
		if err != nil { return nil, err }
		if int64(len(content)) > platformfiles.DefaultMaxSize {
			return nil, fmt.Errorf("%w: stored file exceeds the supported size", platformfiles.ErrInvalid)
		}
		return fileMethodContent{File:toFileMethodInfo(file), ContentBase64:base64.StdEncoding.EncodeToString(content)}, nil
	}); err != nil { return err }
	if err := register("File.delete", "Delete an owned file", "", func(ctx context.Context, call methods.Call) (any, error) {
		name, _ := call.Values["name"].(string)
		file, err := service.Get(ctx, strings.TrimSpace(name))
		if err != nil { return nil, err }
		if !hasRole(call.Roles, "Administrator") && file.Owner != strconv.Itoa(call.ActorID) {
			return nil, platformruntime.ErrPermissionDenied
		}
		return nil, service.Delete(ctx, file.Name)
	}); err != nil { return err }
	return nil
}

func hasRole(roles []string, expected string) bool {
	for _, role := range roles { if strings.TrimSpace(role) == expected { return true } }
	return false
}

func canReadStoredFile(file platformfiles.File, roles []string, actorID int) bool {
	return !file.Private || hasRole(roles, "Administrator") || file.Owner == strconv.Itoa(actorID)
}

func validateFileAttachment(ctx context.Context, doctype, name string, roles []string, actorID int) error {
	request := platformruntime.Request{Resource:doctype, Method:doctype+".update", Roles:roles, ActorID:actorID, Document:name}
	// Validate both update permission and record visibility before attaching.
	return validateAndGetFileAttachment(ctx, request)
}

var fileAttachmentRuntime *platformruntime.Runtime

func validateAndGetFileAttachment(ctx context.Context, request platformruntime.Request) error {
	if fileAttachmentRuntime == nil { return errors.New("file attachment runtime is unavailable") }
	if err := fileAttachmentRuntime.Validate(request, "update"); err != nil { return err }
	_, err := fileAttachmentRuntime.Get(ctx, platformruntime.Request{Resource:request.Resource, Method:request.Resource+".get",
		Roles:request.Roles, ActorID:request.ActorID, Document:request.Document})
	return err
}

func runtimeDocumentGet(ctx context.Context, doctype, name string, roles []string, actorID int) (any, error) {
	if fileAttachmentRuntime == nil { return nil, errors.New("file runtime is unavailable") }
	return fileAttachmentRuntime.Get(ctx, platformruntime.Request{Resource:doctype, Method:doctype+".get",
		Roles:roles, ActorID:actorID, Document:name})
}

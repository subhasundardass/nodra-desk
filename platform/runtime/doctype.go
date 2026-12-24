package runtime

import (
	"context"
	"errors"
	"strings"

	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/metadata"
)

func (r *Runtime) publishedDefinition(resource string) (metadata.Definition, error) {
	if r == nil || r.metadata == nil {
		return metadata.Definition{}, ErrInvalidRequest
	}
	published, err := r.metadata.GetPublished(resource)
	if err != nil {
		return metadata.Definition{}, ErrResourceNotRegistered
	}
	if published.Definition.IsChild || published.Definition.IsVirtual {
		return metadata.Definition{}, ErrResourceNotRegistered
	}
	return published.Definition, nil
}

// resolveNewDocumentName validates whether a new document name is caller-supplied
// or generated from its DocType naming rule.
func (r *Runtime) resolveNewDocumentName(resource, requested string) (metadata.Definition, string, error) {
	definition, err := r.publishedDefinition(resource)
	if err != nil {
		return metadata.Definition{}, "", err
	}
	if definition.IsSingle {
		return definition, definition.Name, nil
	}
	name := strings.TrimSpace(requested)
	switch definition.NamingRule {
	case "series", "field", "hash":
		if name != "" {
			return metadata.Definition{}, "", errors.New("document name is generated automatically for this DocType")
		}
		return definition, "", nil
	default:
		if name == "" {
			return metadata.Definition{}, "", errors.New("document name is required")
		}
		return definition, name, nil
	}
}

func (r *Runtime) resolveExistingDocumentName(resource, requested string) (metadata.Definition, string, error) {
	definition, err := r.publishedDefinition(resource)
	if err != nil {
		return metadata.Definition{}, "", err
	}
	if definition.IsSingle {
		return definition, definition.Name, nil
	}
	name := strings.TrimSpace(requested)
	if definition.NamingRule == "series" {
		if name != "" {
			return metadata.Definition{}, "", errors.New("document name is generated automatically for this DocType")
		}
		return definition, "", nil
	}
	if name == "" {
		return metadata.Definition{}, "", errors.New("document name is required")
	}
	return definition, name, nil
}

func (r *Runtime) getDocument(ctx context.Context, resource, name string) (documents.Document, error) {
	definition, err := r.publishedDefinition(resource)
	if err != nil {
		return documents.Document{}, err
	}
	if r.documents == nil {
		return documents.Document{}, errors.New("runtime document service is required")
	}
	if definition.IsSingle {
		name = definition.Name
	}
	return r.documents.GetForDefinition(ctx, definition, name)
}

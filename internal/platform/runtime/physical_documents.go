package runtime

import (
	"context"
	"errors"

	"github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

func (r *Runtime) physicalDefinition(resource string) (metadata.Definition, error) {
	if r == nil || r.metadata == nil { return metadata.Definition{}, ErrInvalidRequest }
	published, err := r.metadata.GetPublished(resource)
	if err != nil { return metadata.Definition{}, ErrResourceNotRegistered }
	if published.Definition.IsChild || published.Definition.IsVirtual {
		return metadata.Definition{}, ErrResourceNotRegistered
	}
	return published.Definition, nil
}

func (r *Runtime) getPhysicalDocument(ctx context.Context, resource, name string) (documents.Document, error) {
	definition, err := r.physicalDefinition(resource)
	if err != nil { return documents.Document{}, err }
	if r.documents == nil { return documents.Document{}, errors.New("runtime document service is required") }
	if hasTableFields(definition) {
		return r.documents.Get(ctx, resource, name)
	}
	return r.documents.GetPhysical(ctx, definition, name)
}

func hasTableFields(definition metadata.Definition) bool {
	if definition.IsSingle {
		return true
	}
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			return true
		}
	}
	return false
}

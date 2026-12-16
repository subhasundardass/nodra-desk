package runtime

import (
	"context"
	"errors"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/documents"
)

// Get retrieves a document after checking read permission.
func (r *Runtime) Get(
	ctx context.Context,
	request Request,
) (documents.Document, error) {
	if r == nil || r.documents == nil {
		return documents.Document{}, errors.New("runtime document service is required")
	}

	documentName := strings.TrimSpace(request.Document)
	if documentName == "" {
		return documents.Document{}, errors.New("document name is required")
	}

	if err := r.Validate(request, "read"); err != nil {
		return documents.Document{}, err
	}

	return r.getPhysicalDocument(ctx, request.Resource, documentName)
}


// SearchLinks checks target DocType read permission before returning references.
func (r *Runtime) SearchLinks(ctx context.Context, request Request, query string, limit int) ([]documents.LinkOption, error) {
	if r == nil || r.metadata == nil || r.documents == nil { return nil, errors.New("runtime link lookup is not configured") }
	doctype := strings.TrimSpace(request.Resource)
	if doctype == "" || len(query) > 100 || limit < 1 || limit > 100 { return nil, ErrInvalidRequest }
	published, err := r.metadata.GetPublished(doctype)
	if err != nil { return nil, ErrResourceNotRegistered }
	if published.Definition.IsChild || published.Definition.IsVirtual || published.Definition.IsSingle { return nil, ErrResourceNotRegistered }
	request.Method = doctype + ".get"
	if err := r.Validate(request, "read"); err != nil { return nil, err }
	if hasTableFields(published.Definition) {
		return r.documents.SearchLinkOptions(ctx, doctype, query, published.Definition.SearchFields, published.Definition.TitleField, limit)
	}
	return r.documents.SearchLinkOptionsPhysical(ctx, published.Definition, query, limit)
}

package runtime

import (
	"context"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/documents"
)

// List returns a permission-checked page from the physical table belonging
// to the published DocType definition.
func (r *Runtime) List(ctx context.Context, request Request, options documents.ListOptions) (documents.ListResult, error) {
	if r == nil || r.metadata == nil || r.documents == nil {
		return documents.ListResult{}, ErrInvalidRequest
	}
	doctype := strings.TrimSpace(request.Resource)
	if doctype == "" || len(options.Search) > 100 || options.Limit < 1 || options.Limit > 100 || options.Offset < 0 {
		return documents.ListResult{}, ErrInvalidRequest
	}
	published, err := r.metadata.GetPublished(doctype)
	if err != nil || published.Definition.IsChild || published.Definition.IsVirtual || published.Definition.IsSingle {
		return documents.ListResult{}, ErrResourceNotRegistered
	}

	allowedFields := make(map[string]bool, len(published.Definition.Fields))
	for _, field := range published.Definition.Fields {
		if field.Fieldtype != "Table" {
			allowedFields[field.Fieldname] = true
		}
	}
	if options.SortBy == "" {
		options.SortBy = "name"
	}
	switch options.SortBy {
	case "name", "owner", "created_at", "updated_at", "docstatus", "revision":
	default:
		if !allowedFields[options.SortBy] {
			return documents.ListResult{}, ErrInvalidRequest
		}
	}
	for field := range options.Filters {
		if !allowedFields[field] {
			return documents.ListResult{}, ErrInvalidRequest
		}
	}

	if request.Method == "" {
		request.Method = doctype + ".get"
	}
	if err := r.Validate(request, "read"); err != nil {
		return documents.ListResult{}, err
	}
	if hasTableFields(published.Definition) {
		options.SearchFields = published.Definition.SearchFields
		options.TitleField = published.Definition.TitleField
		return r.documents.ListGeneric(ctx, doctype, options)
	}
	return r.documents.ListPhysical(ctx, published.Definition, options)
}

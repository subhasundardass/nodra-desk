package runtime

import (
	"context"
	"strings"

	"github.com/incurl/nodra-desk/platform/diagnostics"
	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/metadata"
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
	allowedFields["name"] = true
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
	for key, value := range options.Filters {
		if strings.TrimSpace(value) == "" {
			continue
		}
		parts := strings.SplitN(key, "__", 2)
		field := strings.TrimSpace(parts[0])
		if !allowedFields[field] {
			return documents.ListResult{}, ErrInvalidRequest
		}
		definitionField, exists := findDefinitionField(published.Definition.Fields, field)
		if field == "name" {
			definitionField = metadata.Field{Fieldname: "name", Fieldtype: "Data"}
			exists = true
		}
		if !exists {
			return documents.ListResult{}, ErrInvalidRequest
		}
		if field != "name" {
			fieldType, registered := metadata.LookupFieldType(definitionField.Fieldtype)
			if !registered || !fieldType.Filterable {
				return documents.ListResult{}, ErrInvalidRequest
			}
		}
		if len(parts) == 2 {
			operator := parts[1]
			textField := definitionField.Fieldtype == "Data" || definitionField.Fieldtype == "SmallText" || definitionField.Fieldtype == "Text" || definitionField.Fieldtype == "Link" || definitionField.Fieldtype == "Select"
			orderedField := definitionField.Fieldtype == "Int" || definitionField.Fieldtype == "Float" || definitionField.Fieldtype == "Currency" || definitionField.Fieldtype == "Date" || definitionField.Fieldtype == "Datetime"
			supported := operator == "eq" || operator == "ne" ||
				((operator == "gt" || operator == "gte" || operator == "lt" || operator == "lte") && orderedField) ||
				((operator == "like" || operator == "ilike") && textField)
			if !supported {
				return documents.ListResult{}, ErrInvalidRequest
			}
		}
	}

	if request.Method == "" {
		request.Method = doctype + ".get"
	}
	if err := r.Validate(request, "read"); err != nil {
		return documents.ListResult{}, err
	}
	result, err := r.documents.ListForDefinition(ctx, published.Definition, options)
	if err != nil {
		return documents.ListResult{}, diagnostics.Capture(err)
	}
	return result, nil
}

func findDefinitionField(fields []metadata.Field, name string) (metadata.Field, bool) {
	for _, field := range fields {
		if field.Fieldname == name {
			return field, true
		}
	}
	return metadata.Field{}, false
}

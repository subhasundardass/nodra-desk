package runtime

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

// validateDocument checks document values against the published DocType.
func (r *Runtime) validateDocument(document documents.Document, creating bool) error {
	if r == nil || r.metadata == nil {
		return errors.New("runtime metadata service is required")
	}

	if err := documents.ValidateDocument(document); err != nil {
		return err
	}

	published, err := r.metadata.GetPublished(document.DocType)
	if err != nil {
		return err
	}

	definition := published.Definition
	fields := make(map[string]metadata.Field, len(definition.Fields))

	for _, field := range definition.Fields {
		fields[field.Fieldname] = field
	}

	for fieldName, value := range document.Values {
		field, exists := fields[fieldName]
		if !exists {
			return fmt.Errorf("unknown field %q for DocType %q", fieldName, document.DocType)
		}

		if creating && field.ReadOnly {
			return fmt.Errorf("field %q is read-only", fieldName)
		}

		if field.Required && isEmptyValue(value) {
			return fmt.Errorf("field %q is required", fieldName)
		}

		if field.Fieldtype == "Select" && !isEmptyValue(value) {
			if !selectOptionExists(field.Options, value) {
				return fmt.Errorf("invalid value for field %q", fieldName)
			}
		}
	}

	for _, field := range definition.Fields {
		if field.Required {
			if isEmptyValue(document.Values[field.Fieldname]) {
				return fmt.Errorf("field %q is required", field.Fieldname)
			}
		}
	}

	return nil
}

func isEmptyValue(value any) bool {
	if value == nil {
		return true
	}

	if text, ok := value.(string); ok {
		return strings.TrimSpace(text) == ""
	}

	return false
}

func selectOptionExists(options any, value any) bool {
	selected, ok := value.(string)
	if !ok {
		return false
	}

	choices, ok := options.([]string)
	if !ok {
		return false
	}

	for _, choice := range choices {
		if reflect.DeepEqual(choice, selected) {
			return true
		}
	}

	return false
}

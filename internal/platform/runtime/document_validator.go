package runtime

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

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
			return fmt.Errorf(
				"unknown field %q for DocType %q",
				fieldName,
				document.DocType,
			)
		}

		if creating && field.ReadOnly {
			return fmt.Errorf("field %q is read-only", fieldName)
		}

		if field.Required && isEmptyValue(value) {
			return fmt.Errorf("field %q is required", fieldName)
		}

		if isEmptyValue(value) {
			continue
		}

		if err := validateFieldValue(field, value); err != nil {
			return fmt.Errorf("field %q: %w", fieldName, err)
		}
	}

	for _, field := range definition.Fields {
		if field.Required && isEmptyValue(document.Values[field.Fieldname]) {
			return fmt.Errorf("field %q is required", field.Fieldname)
		}
	}

	return nil
}

// validateFieldValue checks whether a value matches its metadata field type.
func validateFieldValue(field metadata.Field, value any) error {
	switch field.Fieldtype {
	case "Data", "SmallText", "Text", "Link":
		if _, ok := value.(string); !ok {
			return errors.New("must be a string")
		}

	case "Select":
		selected, ok := value.(string)
		if !ok {
			return errors.New("must be a string")
		}

		if !selectOptionExists(field.Options, selected) {
			return errors.New("invalid option")
		}

	case "Date":
		switch v := value.(type) {
		case time.Time:
			return nil
		case string:
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return errors.New("must be a valid date in YYYY-MM-DD format")
			}
		default:
			return errors.New("must be a date string")
		}

	case "Datetime":
		switch v := value.(type) {
		case time.Time:
			return nil
		case string:
			if _, err := time.Parse(time.RFC3339, v); err != nil {
				return errors.New("must be a valid RFC3339 datetime")
			}
		default:
			return errors.New("must be a datetime string")
		}

	case "Int":
		if !isIntegerValue(value) {
			return errors.New("must be an integer")
		}

	case "Float", "Currency":
		if !isNumberValue(value) {
			return errors.New("must be a number")
		}

	case "Check":
		if _, ok := value.(bool); !ok {
			return errors.New("must be a boolean")
		}

	case "Table":
		if err := validateTableValue(value); err != nil {
			return err
		}

	case "JSON":
		// JSON fields accept any JSON-compatible value.
	}

	return nil
}

func isEmptyValue(value any) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)

	switch v.Kind() {
	case reflect.String:
		return strings.TrimSpace(v.String()) == ""
	case reflect.Slice, reflect.Array:
		return v.Len() == 0
	case reflect.Interface, reflect.Pointer:
		return v.IsNil()
	}

	return false
}

func isIntegerValue(value any) bool {
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return false
	}

	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	case reflect.Float32, reflect.Float64:
		f := v.Float()
		return f == float64(int64(f))
	default:
		return false
	}
}

func isNumberValue(value any) bool {
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return false
	}

	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func validateTableValue(value any) error {
	v := reflect.ValueOf(value)

	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return errors.New("must be a list of child documents")
	}

	for i := 0; i < v.Len(); i++ {
		row := v.Index(i)

		if row.Kind() == reflect.Interface {
			if row.IsNil() {
				return fmt.Errorf("row %d must be an object", i)
			}
			row = row.Elem()
		}

		if row.Kind() != reflect.Map || row.Type().Key().Kind() != reflect.String {
			return fmt.Errorf("row %d must be an object", i)
		}
	}

	return nil
}

func selectOptionExists(options any, value string) bool {
	switch choices := options.(type) {
	case []string:
		for _, choice := range choices {
			if choice == value {
				return true
			}
		}
	case []any:
		for _, choice := range choices {
			if option, ok := choice.(string); ok && option == value {
				return true
			}
		}
	}

	return false
}

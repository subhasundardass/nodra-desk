package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/metadata"
)

// validateDocument checks document values against the published DocType.
//
// submitted contains the original values supplied by the caller. Passing nil
// skips read-only input checks, allowing trusted hooks to populate those fields.
func (r *Runtime) validateDocument(
	ctx context.Context,
	document documents.Document,
	submitted map[string]any,
) error {
	if r == nil || r.metadata == nil {
		return errors.New("runtime metadata service is required")
	}

	if err := documents.ValidateDocument(document); err != nil {
		return fmt.Errorf("%w: %w", ErrValidation, err)
	}

	published, err := r.metadata.GetPublished(document.DocType)
	if err != nil {
		return err
	}

	if submitted != nil {
		if err := r.validateReadOnlyFields(published.Definition, submitted); err != nil {
			return fmt.Errorf("%w: %w", ErrValidation, err)
		}
	}

	if err := r.validateValues(ctx, document.DocType, published.Definition, document.Values, ""); err != nil {
		if errors.Is(err, ErrInfrastructure) {
			return err
		}

		return fmt.Errorf("%w: %w", ErrValidation, err)
	}

	if err := r.validateTreeRules(ctx, published.Definition, document); err != nil {
		if errors.Is(err, ErrInfrastructure) {
			return err
		}
		return fmt.Errorf("%w: %w", ErrValidation, err)
	}

	return nil
}

func (r *Runtime) validateReadOnlyFields(
	definition metadata.Definition,
	values map[string]any,
) error {
	fields := make(map[string]metadata.Field, len(definition.Fields))

	for _, field := range definition.Fields {
		fields[field.Fieldname] = field
	}

	for fieldName := range values {
		field, exists := fields[fieldName]
		if !exists {
			continue
		}

		if field.ReadOnly {
			return fmt.Errorf("field %q is read-only", fieldName)
		}
	}

	return nil
}

func (r *Runtime) validateValues(
	ctx context.Context,
	docType string,
	definition metadata.Definition,
	values map[string]any,
	prefix string,
) error {
	fields := make(map[string]metadata.Field, len(definition.Fields))

	for _, field := range definition.Fields {
		fields[field.Fieldname] = field
	}

	for fieldName := range values {
		if _, exists := fields[fieldName]; !exists {
			return fmt.Errorf(
				"%sunknown field %q for DocType %q",
				prefix,
				fieldName,
				docType,
			)
		}
	}

	for _, field := range definition.Fields {
		value, exists := values[field.Fieldname]
		path := joinFieldPath(prefix, field.Fieldname)
		if !fieldIsVisible(field, values) {
			continue
		}

		if field.Required && (!exists || isEmptyValue(value)) {
			return fmt.Errorf("%s: field is required", path)
		}

		if !exists || isEmptyValue(value) {
			continue
		}

		if err := r.validateFieldValue(ctx, field, value, path, values); err != nil {
			return err
		}
	}

	return nil
}

func (r *Runtime) validateFieldValue(
	ctx context.Context,
	field metadata.Field,
	value any,
	path string,
	values map[string]any,
) error {
	switch field.Fieldtype {
	case "Data", "SmallText", "Text":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("%s: must be a string", path)
		}

	case "Link":
		name, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s: must be a document name", path)
		}

		target, ok := field.Options.(string)
		if !ok || strings.TrimSpace(target) == "" {
			return fmt.Errorf("%s: Link field has no valid target DocType", path)
		}

		if r.documents == nil {
			return errors.New("runtime document service is required for Link validation")
		}

		if _, err := r.getDocument(ctx, target, name); err != nil {
			if errors.Is(err, documents.ErrNotFound) {
				return fmt.Errorf(
					"%s: referenced %s document %q: %w",
					path,
					target,
					name,
					err,
				)
			}

			return fmt.Errorf(
				"%w: %s: failed to validate linked %s document %q: %w",
				ErrInfrastructure,
				path,
				target,
				name,
				err,
			)
		}

	case "Dynamic Link":
		name, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s: must be a document name", path)
		}

		targetField, ok := field.Options.(string)
		if !ok || strings.TrimSpace(targetField) == "" {
			return fmt.Errorf("%s: Dynamic Link field has no valid target field", path)
		}
		target, ok := values[targetField].(string)
		if !ok || strings.TrimSpace(target) == "" {
			return fmt.Errorf("%s: target DocType field %q must be selected", path, targetField)
		}
		if r.metadata == nil {
			return errors.New("runtime metadata service is required for Dynamic Link validation")
		}
		published, err := r.metadata.GetPublished(target)
		if err != nil || published.Definition.IsChild || published.Definition.IsVirtual || published.Definition.IsSingle {
			return fmt.Errorf("%s: target DocType %q is not a linkable DocType", path, target)
		}
		if r.documents == nil {
			return errors.New("runtime document service is required for Dynamic Link validation")
		}
		if _, err := r.getDocument(ctx, target, name); err != nil {
			if errors.Is(err, documents.ErrNotFound) {
				return fmt.Errorf("%s: referenced %s document %q: %w", path, target, name, err)
			}
			return fmt.Errorf("%w: %s: failed to validate linked %s document %q: %w", ErrInfrastructure, path, target, name, err)
		}

	case "Select":
		selected, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s: must be a string", path)
		}

		if !selectOptionExists(field.Options, selected) {
			return fmt.Errorf("%s: invalid option %q", path, selected)
		}

	case "Date":
		switch v := value.(type) {
		case time.Time:
			return nil
		case string:
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return fmt.Errorf("%s: must be a valid date in YYYY-MM-DD format", path)
			}
		default:
			return fmt.Errorf("%s: must be a date string", path)
		}

	case "Datetime":
		switch v := value.(type) {
		case time.Time:
			return nil
		case string:
			if _, err := time.Parse(time.RFC3339, v); err != nil {
				return fmt.Errorf("%s: must be a valid RFC3339 datetime", path)
			}
		default:
			return fmt.Errorf("%s: must be a datetime string", path)
		}

	case "Int":
		if !isIntegerValue(value) {
			return fmt.Errorf("%s: must be an integer", path)
		}

	case "Float", "Currency":
		if !isNumberValue(value) {
			return fmt.Errorf("%s: must be a finite number", path)
		}

		if field.Precision != nil && !hasPrecision(value, *field.Precision) {
			return fmt.Errorf(
				"%s: must not have more than %d decimal places",
				path,
				*field.Precision,
			)
		}

	case "Check":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s: must be a boolean", path)
		}

	case "Table":
		if err := r.validateChildTable(ctx, field, value, path); err != nil {
			return err
		}

	case "JSON":
		if _, err := json.Marshal(value); err != nil {
			return fmt.Errorf("%s: must contain a JSON-compatible value", path)
		}
	default:
		info, ok := metadata.LookupFieldType(field.Fieldtype)
		if !ok || info.ValidateValue == nil {
			return fmt.Errorf("%s: field type %q has no value validator", path, field.Fieldtype)
		}
		if err := info.ValidateValue(field, value); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}

	return nil
}

func (r *Runtime) validateChildTable(
	ctx context.Context,
	field metadata.Field,
	value any,
	path string,
) error {
	target, ok := field.Options.(string)
	if !ok || strings.TrimSpace(target) == "" {
		return fmt.Errorf("%s: Table field has no valid child DocType", path)
	}

	published, err := r.metadata.GetPublished(target)
	if err != nil {
		return fmt.Errorf("%s: child DocType %q: %w", path, target, err)
	}

	if !published.Definition.IsChild {
		return fmt.Errorf("%s: DocType %q is not a child DocType", path, target)
	}

	rows, ok := sliceValues(value)
	if !ok {
		return fmt.Errorf("%s: must be a list of child documents", path)
	}

	for index, row := range rows {
		rowValues, ok := stringMap(row)
		if !ok {
			return fmt.Errorf("%s[%d]: must be an object", path, index)
		}

		rowPath := fmt.Sprintf("%s[%d]", path, index)

		if err := r.validateValues(
			ctx,
			target,
			published.Definition,
			rowValues,
			rowPath,
		); err != nil {
			return err
		}
	}

	return nil
}

func fieldIsVisible(field metadata.Field, values map[string]any) bool {
	if field.Hidden {
		return false
	}
	if field.DependsOn == "" {
		return true
	}
	value, exists := values[field.DependsOn]
	if !exists || value == nil {
		return false
	}
	if field.DependsOnValue != "" {
		return fmt.Sprint(value) == field.DependsOnValue
	}
	switch current := value.(type) {
	case bool:
		return current
	case string:
		return strings.TrimSpace(current) != ""
	case int:
		return current != 0
	case int64:
		return current != 0
	case float64:
		return current != 0
	case []any:
		return len(current) > 0
	case map[string]any:
		return len(current) > 0
	default:
		return true
	}
}

func joinFieldPath(prefix, field string) string {
	if prefix == "" {
		return field
	}

	return prefix + "." + field
}

func isEmptyValue(value any) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)

	switch v.Kind() {
	case reflect.String:
		return strings.TrimSpace(v.String()) == ""
	case reflect.Slice, reflect.Array, reflect.Map:
		return v.Len() == 0
	case reflect.Interface, reflect.Pointer:
		return v.IsNil()
	}

	return false
}

func isIntegerValue(value any) bool {
	switch v := value.(type) {
	case int, int8, int16, int32, int64:
		return true
	case uint, uint8, uint16, uint32, uint64:
		return true
	case float32:
		f := float64(v)
		return !math.IsNaN(f) && !math.IsInf(f, 0) && math.Trunc(f) == f
	case float64:
		return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Trunc(v) == v
	case json.Number:
		_, err := v.Int64()
		return err == nil
	default:
		return false
	}
}

func isNumberValue(value any) bool {
	switch v := value.(type) {
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return true
	case float32:
		f := float64(v)
		return !math.IsNaN(f) && !math.IsInf(f, 0)
	case float64:
		return !math.IsNaN(v) && !math.IsInf(v, 0)
	case json.Number:
		f, err := v.Float64()
		return err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
	default:
		return false
	}
}

func hasPrecision(value any, precision int) bool {
	if precision < 0 {
		return false
	}

	var number float64

	switch v := value.(type) {
	case json.Number:
		parsed, err := v.Float64()
		if err != nil {
			return false
		}
		number = parsed
	case float32:
		number = float64(v)
	case float64:
		number = v
	default:
		return true
	}

	if math.IsNaN(number) || math.IsInf(number, 0) {
		return false
	}

	text := strconv.FormatFloat(number, 'f', -1, 64)
	decimal := strings.IndexByte(text, '.')
	if decimal < 0 {
		return true
	}

	fraction := strings.TrimRight(text[decimal+1:], "0")
	return len(fraction) <= precision
}

func sliceValues(value any) ([]any, bool) {
	v := reflect.ValueOf(value)
	if !v.IsValid() || (v.Kind() != reflect.Slice && v.Kind() != reflect.Array) {
		return nil, false
	}

	result := make([]any, v.Len())
	for i := 0; i < v.Len(); i++ {
		result[i] = v.Index(i).Interface()
	}

	return result, true
}

func stringMap(value any) (map[string]any, bool) {
	v := reflect.ValueOf(value)
	if !v.IsValid() || v.Kind() != reflect.Map || v.Type().Key().Kind() != reflect.String {
		return nil, false
	}

	result := make(map[string]any, v.Len())
	iter := v.MapRange()

	for iter.Next() {
		result[iter.Key().String()] = iter.Value().Interface()
	}

	return result, true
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

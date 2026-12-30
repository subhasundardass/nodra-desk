package metadata

import (
	"errors"
	"fmt"
	"sync"
)

// FieldTypeKind describes how a field participates in document storage.
type FieldTypeKind string

const (
	FieldTypeScalar     FieldTypeKind = "scalar"
	FieldTypeRelation   FieldTypeKind = "relation"
	FieldTypeChildTable FieldTypeKind = "child_table"
)

// FieldTypeInfo describes a field type's validation and persistence behavior.
type FieldTypeInfo struct {
	Name          string
	Kind          FieldTypeKind
	SchemaType    string
	StorageType   string
	Searchable    bool
	Filterable    bool
	ValidateValue func(Field, any) error
	EncodeValue   func(Field, any) (any, error)
	DecodeValue   func(Field, any) (any, error)
}

var (
	fieldTypeMu       sync.RWMutex
	fieldTypeRegistry = map[string]FieldTypeInfo{}
	fieldTypeOrder    []string
)

func init() {
	builtins := []FieldTypeInfo{
		{Name: "Data", Kind: FieldTypeScalar, SchemaType: "text", StorageType: "text", Searchable: true, Filterable: true},
		{Name: "SmallText", Kind: FieldTypeScalar, SchemaType: "text", StorageType: "text", Searchable: true, Filterable: true},
		{Name: "Text", Kind: FieldTypeScalar, SchemaType: "text", StorageType: "text", Searchable: true, Filterable: true},
		{Name: "Link", Kind: FieldTypeRelation, SchemaType: "text", StorageType: "text", Searchable: true, Filterable: true},
		{Name: "Dynamic Link", Kind: FieldTypeRelation, SchemaType: "text", StorageType: "text", Searchable: true, Filterable: true},
		{Name: "Date", Kind: FieldTypeScalar, SchemaType: "date", StorageType: "date", Filterable: true},
		{Name: "Select", Kind: FieldTypeScalar, SchemaType: "text", StorageType: "text", Searchable: true, Filterable: true},
		{Name: "Table", Kind: FieldTypeChildTable, StorageType: "relation"},
		{Name: "Int", Kind: FieldTypeScalar, SchemaType: "integer", StorageType: "integer", Filterable: true},
		{Name: "Float", Kind: FieldTypeScalar, SchemaType: "real", StorageType: "real", Filterable: true},
		{Name: "Currency", Kind: FieldTypeScalar, SchemaType: "decimal", StorageType: "decimal", Filterable: true},
		{Name: "Check", Kind: FieldTypeScalar, SchemaType: "boolean", StorageType: "boolean", Filterable: true},
		{Name: "Datetime", Kind: FieldTypeScalar, SchemaType: "timestamp", StorageType: "timestamp", Filterable: true},
		{Name: "JSON", Kind: FieldTypeScalar, SchemaType: "json", StorageType: "json"},
	}
	for _, info := range builtins {
		fieldTypeRegistry[info.Name] = info
		fieldTypeOrder = append(fieldTypeOrder, info.Name)
	}
}

// RegisterFieldType registers a custom scalar or relation field type.
// Custom child-table storage remains owned by the framework's Table type.
func RegisterFieldType(info FieldTypeInfo) error {
	if info.Name == "" {
		return errors.New("field type name is required")
	}
	if info.Kind != FieldTypeScalar && info.Kind != FieldTypeRelation {
		return fmt.Errorf("custom field type %q must be scalar or relation", info.Name)
	}
	if info.SchemaType == "" || info.StorageType == "" || info.ValidateValue == nil {
		return fmt.Errorf("field type %q must define schema type, storage type, and value validator", info.Name)
	}
	switch info.SchemaType {
	case "integer", "real", "decimal", "boolean", "date", "timestamp", "text", "json":
	default:
		return fmt.Errorf("field type %q has unsupported schema type %q", info.Name, info.SchemaType)
	}
	fieldTypeMu.Lock()
	defer fieldTypeMu.Unlock()
	if _, exists := fieldTypeRegistry[info.Name]; exists {
		return fmt.Errorf("field type %q is already registered", info.Name)
	}
	fieldTypeRegistry[info.Name] = info
	fieldTypeOrder = append(fieldTypeOrder, info.Name)
	return nil
}

// LookupFieldType returns a registered field type descriptor.
func LookupFieldType(name string) (FieldTypeInfo, bool) {
	fieldTypeMu.RLock()
	defer fieldTypeMu.RUnlock()
	info, ok := fieldTypeRegistry[name]
	return info, ok
}

// SupportedFieldTypes returns an independent, stable list of registered types.
func SupportedFieldTypes() []FieldTypeInfo {
	fieldTypeMu.RLock()
	defer fieldTypeMu.RUnlock()
	result := make([]FieldTypeInfo, 0, len(fieldTypeOrder))
	for _, name := range fieldTypeOrder {
		result = append(result, fieldTypeRegistry[name])
	}
	return result
}

// IsSupportedFieldType reports whether name is registered; matching is case-sensitive.
func IsSupportedFieldType(name string) bool {
	_, ok := LookupFieldType(name)
	return ok
}

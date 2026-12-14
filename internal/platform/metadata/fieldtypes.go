package metadata

import "strings"

// FieldTypeKind describes how a field participates in document storage.
type FieldTypeKind string

const (
	FieldTypeScalar     FieldTypeKind = "scalar"
	FieldTypeRelation   FieldTypeKind = "relation"
	FieldTypeChildTable FieldTypeKind = "child_table"
)

// FieldTypeInfo is the canonical metadata for a supported field type.
type FieldTypeInfo struct {
	Name string
	Kind FieldTypeKind
}

// fieldTypes is the canonical list of field types accepted by DocType metadata.
// Names use PascalCase and are part of the persisted metadata contract.
var fieldTypes = []FieldTypeInfo{
	{Name: "Data", Kind: FieldTypeScalar},
	{Name: "SmallText", Kind: FieldTypeScalar},
	{Name: "Text", Kind: FieldTypeScalar},
	{Name: "Link", Kind: FieldTypeRelation},
	{Name: "Date", Kind: FieldTypeScalar},
	{Name: "Select", Kind: FieldTypeScalar},
	{Name: "Table", Kind: FieldTypeChildTable},
	{Name: "Int", Kind: FieldTypeScalar},
	{Name: "Float", Kind: FieldTypeScalar},
	{Name: "Currency", Kind: FieldTypeScalar},
	{Name: "Check", Kind: FieldTypeScalar},
	{Name: "Datetime", Kind: FieldTypeScalar},
	{Name: "JSON", Kind: FieldTypeScalar},
}

// SupportedFieldTypes returns a copy of the canonical supported field types.
func SupportedFieldTypes() []FieldTypeInfo {
	return append([]FieldTypeInfo(nil), fieldTypes...)
}

// IsSupportedFieldType reports whether name is a canonical field type.
// Matching is deliberately case-sensitive; aliases are not silently accepted.
func IsSupportedFieldType(name string) bool {
	for _, fieldType := range fieldTypes {
		if fieldType.Name == name {
			return true
		}
	}
	return false
}

// NormalizeFieldType trims surrounding whitespace without changing the
// canonical identifier's casing. Callers should still validate the result.
func NormalizeFieldType(name string) string {
	return strings.TrimSpace(name)
}

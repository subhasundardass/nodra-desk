package metadata

import (
	"errors"
	"strings"
	"testing"
)

func TestSupportedFieldTypesUseCanonicalIdentifiers(t *testing.T) {
	seen := make(map[string]bool)
	for _, fieldType := range SupportedFieldTypes() {
		if fieldType.Name == "" {
			t.Fatal("field type name must not be empty")
		}
		if strings.ContainsAny(fieldType.Name, " \t\r\n") {
			t.Errorf("field type %q contains whitespace", fieldType.Name)
		}
		if fieldType.Name[0] < 'A' || fieldType.Name[0] > 'Z' {
			t.Errorf("field type %q must use PascalCase", fieldType.Name)
		}
		if seen[fieldType.Name] {
			t.Errorf("duplicate field type %q", fieldType.Name)
		}
		seen[fieldType.Name] = true
		if !IsSupportedFieldType(fieldType.Name) {
			t.Errorf("registered field type %q is not recognized", fieldType.Name)
		}
	}

	for _, alias := range []string{"small text", "small_text", "smallText", "data", "date time", "Date Time"} {
		if IsSupportedFieldType(alias) {
			t.Errorf("non-canonical field type %q must not be accepted", alias)
		}
	}
}

func TestSupportedFieldTypesReturnsIndependentSlice(t *testing.T) {
	first := SupportedFieldTypes()
	first[0].Name = "Changed"
	if SupportedFieldTypes()[0].Name != "Data" {
		t.Fatal("mutating returned field types changed the canonical registry")
	}
}

func TestRegisterCustomFieldType(t *testing.T) {
	const name = "TestTag"
	err := RegisterFieldType(FieldTypeInfo{
		Name: name, Kind: FieldTypeScalar, SchemaType: "text", StorageType: "text",
		Searchable: true, Filterable: true,
		ValidateValue: func(_ Field, value any) error {
			if _, ok := value.(string); !ok {
				return errors.New("must be a string")
			}
			return nil
		},
	})
	if err != nil {
		t.Fatalf("register custom field type: %v", err)
	}
	if !IsSupportedFieldType(name) {
		t.Fatal("registered custom type was not recognized")
	}
	info, ok := LookupFieldType(name)
	if !ok || info.SchemaType != "text" || info.StorageType != "text" || !info.Searchable {
		t.Fatalf("unexpected custom descriptor: %#v", info)
	}
	if err := RegisterFieldType(info); err == nil {
		t.Fatal("duplicate registration should fail")
	}
	def := Definition{Name: "CustomRecord", Module: "Testing", Fields: []Field{
		{Fieldname: "tag", Label: "Tag", Fieldtype: name},
	}}
	if err := def.Validate(); err != nil {
		t.Fatalf("custom field type should validate: %v", err)
	}
	if got := storageType(name); got != "text" {
		t.Fatalf("migration storage type = %q, want text", got)
	}
	if err := info.ValidateValue(def.Fields[0], 42); err == nil {
		t.Fatal("custom validator should reject an integer")
	}
}

func TestRegisterCustomFieldTypeRejectsUnknownSchemaType(t *testing.T) {
	err := RegisterFieldType(FieldTypeInfo{
		Name: "InvalidSchemaType", Kind: FieldTypeScalar, SchemaType: "made_up",
		StorageType: "made_up", ValidateValue: func(Field, any) error { return nil },
	})
	if err == nil {
		t.Fatal("expected unsupported schema type error")
	}
}

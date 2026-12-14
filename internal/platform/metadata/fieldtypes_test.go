package metadata

import (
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

	if !IsSupportedFieldType("DynamicLink") {
		t.Error("DynamicLink must be a supported canonical field type")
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

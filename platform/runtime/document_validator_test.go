package runtime

import (
	"context"
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestValidateValuesHonorsHiddenAndConditionalFields(t *testing.T) {
	r := &Runtime{}
	definition := metadata.Definition{
		Name:   "ConditionalExample",
		Module: "Testing",
		Fields: []metadata.Field{
			{Fieldname: "show_extra", Label: "Show extra", Fieldtype: "Check"},
			{Fieldname: "extra", Label: "Extra", Fieldtype: "Data", Required: true, DependsOn: "show_extra"},
			{Fieldname: "internal", Label: "Internal", Fieldtype: "Data", Required: true, Hidden: true},
		},
	}

	if err := r.validateValues(context.Background(), definition.Name, definition, map[string]any{
		"show_extra": false,
	}, ""); err != nil {
		t.Fatalf("inactive and hidden required fields should not be validated: %v", err)
	}

	err := r.validateValues(context.Background(), definition.Name, definition, map[string]any{
		"show_extra": true,
	}, "")
	if err == nil || !strings.Contains(err.Error(), "extra") {
		t.Fatalf("active required field should fail validation, got %v", err)
	}
}

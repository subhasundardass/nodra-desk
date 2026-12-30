package runtime

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestRuntimeValidateDynamicLinkRequiresTargetDocType(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	field := metadata.Field{
		Fieldname: "party",
		Label: "Party",
		Fieldtype: "Dynamic Link",
		Options: "party_type",
	}
	err := runtime.validateFieldValue(
		context.Background(),
		field,
		"BUYER-001",
		"party",
		map[string]any{"party_type": "MissingDocType"},
	)
	if err == nil || !strings.Contains(err.Error(), "not a linkable DocType") {
		t.Fatalf("Dynamic Link validation error = %v, want unregistered target DocType error", err)
	}
}

func TestRuntimeValidateDynamicLinkRequiresSelectedTarget(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	field := metadata.Field{
		Fieldname: "party",
		Label: "Party",
		Fieldtype: "Dynamic Link",
		Options: "party_type",
	}
	err := runtime.validateFieldValue(
		context.Background(),
		field,
		"BUYER-001",
		"party",
		map[string]any{"party_type": ""},
	)
	if !errors.Is(err, ErrValidation) && (err == nil || !strings.Contains(err.Error(), "must be selected")) {
		t.Fatalf("Dynamic Link validation error = %v, want missing target field error", err)
	}
}

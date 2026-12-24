package documents

import (
	"strings"
	"testing"
)

func TestNameFromField(t *testing.T) {
	tests := []struct {
		name    string
		value   any
		want    string
		wantErr bool
	}{
		{"string", " CUST-001 ", "CUST-001", false},
		{"integer", 42, "42", false},
		{"empty", "  ", "", true},
		{"nil", nil, "", true},
		{"object", map[string]any{"code": "A"}, "", true},
		{"control", "bad\nname", "", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NameFromField(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("NameFromField() error = %v, wantErr %v", err, test.wantErr)
			}
			if got != test.want {
				t.Fatalf("NameFromField() = %q, want %q", got, test.want)
			}
		})
	}
	if _, err := NameFromField(strings.Repeat("x", 141)); err == nil {
		t.Fatal("expected overlong field name to fail")
	}
}

func TestGenerateHashName(t *testing.T) {
	first, err := GenerateHashName()
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateHashName()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 20 || len(second) != 20 {
		t.Fatalf("hash names should contain 20 hex characters, got %q and %q", first, second)
	}
	if first == second {
		t.Fatalf("generated hash names unexpectedly collided: %q", first)
	}
	for _, value := range first + second {
		if !strings.ContainsRune("0123456789abcdef", value) {
			t.Fatalf("hash name contains non-hex character %q", value)
		}
	}
}

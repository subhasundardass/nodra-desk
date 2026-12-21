package cli

import (
	"strings"
	"testing"
)

func TestNormalizeAdminEmail(t *testing.T) {
	got, err := normalizeAdminEmail(" Admin@Example.com ")
	if err != nil {
		t.Fatalf("normalizeAdminEmail returned error: %v", err)
	}
	if got != "admin@example.com" {
		t.Fatalf("normalizeAdminEmail() = %q, want %q", got, "admin@example.com")
	}

	for _, input := range []string{"", "not-an-email", "Admin <admin@example.com>", "admin@example.com\nother@example.com"} {
		if _, err := normalizeAdminEmail(input); err == nil {
			t.Errorf("normalizeAdminEmail(%q) expected an error", input)
		}
	}
}

func TestReadAdminPassword(t *testing.T) {
	got, err := readAdminPassword(strings.NewReader("  valid pass  \n"))
	if err != nil {
		t.Fatalf("readAdminPassword returned error: %v", err)
	}
	if got != "  valid pass  " {
		t.Fatalf("readAdminPassword() = %q; password whitespace should be preserved", got)
	}

	for _, input := range []string{"", "short\n", "valid-pass\nsecond-line\n"} {
		if _, err := readAdminPassword(strings.NewReader(input)); err == nil {
			t.Errorf("readAdminPassword(%q) expected an error", input)
		}
	}
}

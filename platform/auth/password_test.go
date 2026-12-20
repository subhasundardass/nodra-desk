package auth

import "testing"

func TestHashPasswordMinimumLength(t *testing.T) {
	if _, err := HashPassword("1234567"); err == nil { t.Fatal("expected passwords shorter than eight characters to be rejected") }
	if _, err := HashPassword("12345678"); err != nil { t.Fatalf("expected eight-character password to be accepted: %v", err) }
}

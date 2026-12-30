package runtime

import "testing"

func TestTreeValueHelpers(t *testing.T) {
	if got := treeString("  ACC-001  "); got != "ACC-001" {
		t.Fatalf("treeString() = %q, want trimmed account name", got)
	}
	if treeString(nil) != "" {
		t.Fatal("treeString(nil) should be empty")
	}

	for _, value := range []any{true, 1, int64(1), float64(1), "true", "1"} {
		if !treeBool(value) {
			t.Errorf("treeBool(%v) = false, want true", value)
		}
	}
	for _, value := range []any{false, 0, int64(0), float64(0), "false", nil} {
		if treeBool(value) {
			t.Errorf("treeBool(%v) = true, want false", value)
		}
	}
}

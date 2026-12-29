package diagnostics

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestCapturePreservesCauseAndSource(t *testing.T) {
	cause := errors.New("database query failed")
	err := Capture(cause)
	if !errors.Is(err, cause) {
		t.Fatalf("captured error does not preserve its cause: %v", err)
	}
	details := Describe(err)
	if details.Message != cause.Error() {
		t.Fatalf("message = %q, want %q", details.Message, cause.Error())
	}
	if !strings.HasSuffix(details.File, "error_test.go") || details.Line < 1 {
		t.Fatalf("source location = %q:%d", details.File, details.Line)
	}
	if len(details.Stack) == 0 {
		t.Fatal("expected a Nodra stack trace")
	}
}

func TestCapturePreservesExistingTrace(t *testing.T) {
	first := Capture(errors.New("original"))
	second := fmt.Errorf("outer: %w", first)
	if !strings.HasSuffix(Describe(second).File, "error_test.go") {
		t.Fatal("existing trace was not preserved")
	}
}

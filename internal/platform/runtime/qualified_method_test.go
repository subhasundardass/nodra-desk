package runtime

import (
	"context"
	"testing"
)

func TestQualifiedMethod(t *testing.T) {
	if got := QualifiedMethod(" TestDocument ", " echo "); got != "TestDocument.echo" {
		t.Fatalf("expected canonical method name, got %q", got)
	}
	if got := QualifiedMethod("", "echo"); got != "" {
		t.Fatalf("expected empty name for missing resource, got %q", got)
	}
	if got := QualifiedMethod("TestDocument", " "); got != "" {
		t.Fatalf("expected empty name for missing operation, got %q", got)
	}
}

func TestRuntimeCallQualifiesUnqualifiedMethod(t *testing.T) {
	runtime, _ := newTestRuntime(t)

	result, err := runtime.Call(context.Background(), Request{
		Resource: "TestDocument",
		Method:   "custom",
		Role:     "Administrator",
		Values: map[string]any{
			"message": "qualified by runtime",
		},
	})
	if err != nil {
		t.Fatalf("call unqualified method: %v", err)
	}
	if result != "qualified by runtime" {
		t.Fatalf("unexpected method result: %v", result)
	}
}

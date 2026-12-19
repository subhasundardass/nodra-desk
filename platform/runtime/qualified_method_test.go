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

func TestRuntimeCallResolvesQualifiedLegacyDocumentMethod(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	_, err := runtime.Call(context.Background(), Request{
		Resource: "TestDocument",
		Method:   "TestDocument.create",
		Role:     "Administrator",
		Document: "TEST-CALL-CREATE",
		Values: map[string]any{
			"title": "Created through qualified operation",
		},
	})
	if err != nil {
		t.Fatalf("call qualified legacy create method: %v", err)
	}

	document, err := repository.GetPhysical(context.Background(), testDocDefinition(), "TEST-CALL-CREATE")
	if err != nil {
		t.Fatalf("get created document: %v", err)
	}
	if document.Values["title"] != "Created through qualified operation" {
		t.Fatalf("unexpected document values: %#v", document.Values)
	}
}

func TestRuntimeCallRejectsMethodForAnotherResource(t *testing.T) {
	runtime, _ := newTestRuntime(t)

	_, err := runtime.Call(context.Background(), Request{
		Resource: "OtherDocument",
		Method:   "TestDocument.custom",
		Role:     "Administrator",
	})
	if err == nil {
		t.Fatal("expected cross-resource method call to be rejected")
	}
}

package runtime

import (
	"context"

	"errors"
	"github.com/incurl/nodra-desk/platform/documents"
	"testing"
)

func TestRuntimeCallSearchLinkOptions(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	result, err := runtime.Call(context.Background(), Request{
		Resource: "TestDocument",
		Method:   "search_link_options",
		Role:     "Administrator",
		Values:   map[string]any{"query": "test", "limit": float64(10)},
	})
	if err != nil {
		t.Fatalf("call link search: %v", err)
	}
	options, ok := result.([]documents.LinkOption)
	if !ok {
		t.Fatalf("link search returned %T, want []documents.LinkOption", result)
	}
	if len(options) != 0 {
		t.Fatalf("expected no options in empty test table, got %#v", options)
	}
}

func TestRuntimeCallSearchLinkOptionsRequiresReadPermission(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	_, err := runtime.Call(context.Background(), Request{
		Resource: "TestDocument",
		Method:   "TestDocument.search_link_options",
		Role:     "Guest",
		Values:   map[string]any{"query": "test", "limit": 10},
	})
	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("expected permission denied, got %v", err)
	}
}

func TestRuntimeCallSearchLinkOptionsRejectsInvalidLimit(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	_, err := runtime.Call(context.Background(), Request{
		Resource: "TestDocument",
		Method:   "search_link_options",
		Role:     "Administrator",
		Values:   map[string]any{"query": "test", "limit": "many"},
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected invalid request, got %v", err)
	}
}

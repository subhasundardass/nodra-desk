package runtime

import (
	"context"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/documents"
)

func TestRuntimeListUsesReadPermissionAndPagination(t *testing.T) {
	rt, repo := newTestRuntime(t)
	for _, name := range []string{"LIST-001", "LIST-002"} {
		doc := documents.NewDocument("TestDocument", map[string]any{"title": name})
		doc.Name = name
		saveTestDocument(t, repo, doc)
	}
	items, total, err := rt.List(context.Background(), Request{
		Resource: "TestDocument",
		Method: "TestDocument.list",
		Role: "Administrator",
		ListOptions: documents.ListOptions{Limit: 1, SortBy: "name"},
	})
	if err != nil { t.Fatalf("list documents: %v", err) }
	if total != 2 || len(items) != 1 || items[0].Name != "LIST-001" {
		t.Fatalf("unexpected list result: total=%d items=%#v", total, items)
	}
	_, _, err = rt.List(context.Background(), Request{
		Resource: "TestDocument", Method: "TestDocument.list", Role: "Guest",
	})
	if err == nil { t.Fatal("expected read permission to be enforced for list") }
}

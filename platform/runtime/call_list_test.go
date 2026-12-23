package runtime

import (
	"testing"
)

func TestDocumentListOptionsDefaults(t *testing.T) {
	options, err := documentListOptions(nil)
	if err != nil {
		t.Fatalf("documentListOptions returned error: %v", err)
	}
	if options.Limit != 20 || options.Offset != 0 || options.SortBy != "name" || options.SortOrder != "asc" {
		t.Fatalf("unexpected defaults: %#v", options)
	}
	if options.Filters == nil {
		t.Fatal("expected initialized filters")
	}
}

func TestDocumentListOptionsMapsFrontendArguments(t *testing.T) {
	options, err := documentListOptions(map[string]any{
		"search":    " tea ",
		"filters":   map[string]any{"status": "Open"},
		"sortBy":    "created_at",
		"sortOrder": "desc",
		"limit":     float64(50),
		"offset":    float64(25),
	})
	if err != nil {
		t.Fatalf("documentListOptions returned error: %v", err)
	}
	if options.Search != "tea" || options.SortBy != "created_at" || options.SortOrder != "desc" {
		t.Fatalf("unexpected query options: %#v", options)
	}
	if options.Limit != 50 || options.Offset != 25 {
		t.Fatalf("unexpected pagination: %#v", options)
	}
	if options.Filters["status"] != "Open" {
		t.Fatalf("unexpected filters: %#v", options.Filters)
	}
}

func TestDocumentListOptionsRejectsInvalidArguments(t *testing.T) {
	tests := []struct {
		name   string
		values map[string]any
	}{
		{name: "invalid limit", values: map[string]any{"limit": "many"}},
		{name: "invalid offset", values: map[string]any{"offset": "first"}},
		{name: "non-string filter", values: map[string]any{"filters": map[string]any{"status": 1}}},
		{name: "invalid filters shape", values: map[string]any{"filters": []string{"Open"}}},
		{name: "search too long", values: map[string]any{"search": string(make([]byte, 101))}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := documentListOptions(test.values); err == nil {
				t.Fatal("expected invalid arguments to be rejected")
			}
		})
	}
}

func TestIsDocumentListOperation(t *testing.T) {
	for _, method := range []string{"get_list", "Invoice.get_list"} {
		if !isDocumentListOperation(method, "Invoice") {
			t.Errorf("expected %q to be recognized", method)
		}
	}
	if isDocumentListOperation("get", "Invoice") {
		t.Fatal("get must not be treated as get_list")
	}
}

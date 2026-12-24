package seed

import (
	"context"
	"fmt"
	"testing"

	"github.com/incurl/nodra-desk/platform/documents"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

type fakeRuntime struct {
	records map[string]documents.Document
}

func newFakeRuntime() *fakeRuntime {
	return &fakeRuntime{records: make(map[string]documents.Document)}
}

func (f *fakeRuntime) Get(_ context.Context, request platformruntime.Request) (documents.Document, error) {
	document, ok := f.records[request.Document]
	if !ok {
		return documents.Document{}, documents.ErrNotFound
	}
	return document, nil
}

func (f *fakeRuntime) Create(_ context.Context, request platformruntime.Request) error {
	if _, exists := f.records[request.Document]; exists {
		return fmt.Errorf("duplicate document %s", request.Document)
	}
	f.records[request.Document] = documents.Document{
		Name: request.Document, DocType: request.Resource, Values: request.Values,
	}
	return nil
}


func (f *fakeRuntime) List(_ context.Context, request platformruntime.Request, options documents.ListOptions) (documents.ListResult, error) {
	items := make([]documents.Document, 0)
	for _, document := range f.records {
		if document.DocType != request.Resource {
			continue
		}
		matches := true
		for field, expected := range options.Filters {
			if fmt.Sprint(document.Values[field]) != expected {
				matches = false
				break
			}
		}
		if matches {
			items = append(items, document)
		}
	}
	total := len(items)
	if options.Limit > 0 && len(items) > options.Limit {
		items = items[:options.Limit]
	}
	return documents.ListResult{Items: items, Total: total, Limit: options.Limit, Offset: options.Offset}, nil
}

func (f *fakeRuntime) CreateWithResult(_ context.Context, request platformruntime.Request) (string, error) {
	name := fmt.Sprintf("%s-%04d", request.Resource, len(f.records)+1)
	request.Document = name
	if err := f.Create(context.Background(), request); err != nil {
		return "", err
	}
	return name, nil
}

func TestTestDocumentsCreatesAtLeastOneHundredAndIsIdempotent(t *testing.T) {
	runtime := newFakeRuntime()
	first, err := TestDocuments(context.Background(), runtime, 100)
	if err != nil {
		t.Fatalf("seed first run: %v", err)
	}
	if first.Created != 100 || first.Skipped != 0 || len(runtime.records) != 100 {
		t.Fatalf("unexpected first summary: %#v (records=%d)", first, len(runtime.records))
	}

	second, err := TestDocuments(context.Background(), runtime, 100)
	if err != nil {
		t.Fatalf("seed second run: %v", err)
	}
	if second.Created != 0 || second.Skipped != 100 || len(runtime.records) != 100 {
		t.Fatalf("unexpected second summary: %#v (records=%d)", second, len(runtime.records))
	}

	firstRecord := runtime.records["TD-DEMO-0001"]
	if firstRecord.Values["workflow_state"] != "Draft" {
		t.Fatalf("first record should be Draft, got %#v", firstRecord.Values["workflow_state"])
	}
	if runtime.records["TD-DEMO-0004"].Values["workflow_state"] != "Rejected" {
		t.Fatal("seed data should cover the Rejected workflow state")
	}
	if runtime.records["TD-DEMO-0003"].Values["priority"] == runtime.records["TD-DEMO-0004"].Values["priority"] {
		t.Fatal("seed data should vary field values")
	}
}

func TestTestDocumentsRejectsInvalidCount(t *testing.T) {
	for _, count := range []int{0, -1, 10001} {
		if _, err := TestDocuments(context.Background(), newFakeRuntime(), count); err == nil {
			t.Fatalf("expected count %d to be rejected", count)
		}
	}
}

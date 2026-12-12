package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	platformregistry "github.com/incurl/nodra-desk/internal/platform/registry"
)

type testCatalog struct {
	items map[string]metadata.VersionedDefinition
}

func newTestCatalog(definition metadata.Definition) *testCatalog {
	checksum, _ := metadata.Checksum(definition)

	return &testCatalog{
		items: map[string]metadata.VersionedDefinition{
			definition.Name: {
				Definition: definition,
				Version:    1,
				Checksum:   checksum,
			},
		},
	}
}

func (c *testCatalog) EnsurePublished(
	_ context.Context,
	definition metadata.Definition,
) (metadata.VersionedDefinition, error) {
	if item, ok := c.items[definition.Name]; ok {
		return item, nil
	}

	checksum, err := metadata.Checksum(definition)
	if err != nil {
		return metadata.VersionedDefinition{}, err
	}

	item := metadata.VersionedDefinition{
		Definition: definition,
		Version:    1,
		Checksum:   checksum,
	}

	c.items[definition.Name] = item
	return item, nil
}

func (c *testCatalog) ListPublished(
	_ context.Context,
) ([]metadata.VersionedDefinition, error) {
	result := make([]metadata.VersionedDefinition, 0, len(c.items))

	for _, item := range c.items {
		result = append(result, item)
	}

	return result, nil
}

func (c *testCatalog) GetPublished(
	_ context.Context,
	name string,
) (metadata.VersionedDefinition, error) {
	item, ok := c.items[name]
	if !ok {
		return metadata.VersionedDefinition{}, metadata.ErrNotFound
	}

	return item, nil
}

type testDocumentRepository struct {
	items map[string]documents.Document
}

func newTestDocumentRepository() *testDocumentRepository {
	return &testDocumentRepository{
		items: make(map[string]documents.Document),
	}
}

func (r *testDocumentRepository) Create(
	_ context.Context,
	document documents.Document,
) error {
	r.items[document.Name] = document
	return nil
}

func (r *testDocumentRepository) Get(
	_ context.Context,
	_, name string,
) (documents.Document, error) {
	document, ok := r.items[name]
	if !ok {
		return documents.Document{}, errors.New("document not found")
	}

	return document, nil
}

func (r *testDocumentRepository) Update(
	_ context.Context,
	document documents.Document,
) error {
	r.items[document.Name] = document
	return nil
}

func (r *testDocumentRepository) Delete(
	_ context.Context,
	_, name string,
) error {
	delete(r.items, name)
	return nil
}

func newTestRuntime(t *testing.T) (*Runtime, *testDocumentRepository) {
	t.Helper()

	definition := metadata.Normalize(metadata.Definition{
		Name:   "TestDocument",
		Module: "Testing",
		Fields: []metadata.Field{
			{
				Fieldname: "title",
				Label:     "Title",
				Fieldtype: "Data",
				Required:  true,
			},
			{
				Fieldname: "description",
				Label:     "Description",
				Fieldtype: "Data",
			},
		},
		Permissions: []metadata.Permission{
			{
				Role:   "Administrator",
				Read:   true,
				Write:  true,
				Create: true,
				Delete: true,
				Submit: true,
				Cancel: true,
			},
		},
	})

	catalog := newTestCatalog(definition)

	metadataService, err := metadata.NewService(context.Background(), catalog)
	if err != nil {
		t.Fatalf("create metadata service: %v", err)
	}

	resources := platformregistry.NewRegistry()
	if err := resources.Register(platformregistry.Resource{
		Name: "TestDocument",
		Methods: []string{
			"create",
			"get",
			"update",
			"delete",
			"submit",
			"cancel",
		},
	}); err != nil {
		t.Fatalf("register resource: %v", err)
	}

	methodRegistry := methods.NewRegistry()

	for _, methodName := range []string{
		"create",
		"get",
		"update",
		"delete",
		"submit",
		"cancel",
	} {
		if err := methodRegistry.Register(methods.Method{
			Name:     methodName,
			Resource: "TestDocument",
		}); err != nil {
			t.Fatalf("register method %q: %v", methodName, err)
		}
	}

	repository := newTestDocumentRepository()
	documentService := documents.NewService(repository)
	hookRegistry := hooks.NewRegistry()

	runtime := New(
		resources,
		methodRegistry,
		metadataService,
		nil,
		documentService,
		hookRegistry,
	)

	return runtime, repository
}

func TestRuntimeGet(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	repository.items["TEST-GET"] = documents.NewDocument(
		"TestDocument",
		map[string]any{
			"title": "Existing document",
		},
	)
	document := repository.items["TEST-GET"]
	document.Name = "TEST-GET"
	repository.items["TEST-GET"] = document

	request := Request{
		Resource: "TestDocument",
		Method:   "get",
		Role:     "Administrator",
		Document: "TEST-GET",
	}

	result, err := runtime.Get(context.Background(), request)
	if err != nil {
		t.Fatalf("get document: %v", err)
	}

	if result.Name != "TEST-GET" {
		t.Fatalf("expected TEST-GET, got %q", result.Name)
	}

	if result.Values["title"] != "Existing document" {
		t.Fatal("document title was not retrieved correctly")
	}
}

func TestRuntimeUpdatePreservesUnchangedFields(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	document := documents.NewDocument(
		"TestDocument",
		map[string]any{
			"title":       "Original title",
			"description": "Keep this description",
		},
	)
	document.Name = "TEST-UPDATE"
	repository.items[document.Name] = document

	request := Request{
		Resource: "TestDocument",
		Method:   "update",
		Role:     "Administrator",
		Document: "TEST-UPDATE",
		Values: map[string]any{
			"title": "Updated title",
		},
	}

	if err := runtime.Update(context.Background(), request); err != nil {
		t.Fatalf("update document: %v", err)
	}

	updated := repository.items["TEST-UPDATE"]

	if updated.Values["title"] != "Updated title" {
		t.Fatal("title was not updated")
	}

	if updated.Values["description"] != "Keep this description" {
		t.Fatal("unchanged description was not preserved")
	}
}

func TestRuntimeUpdateRejectsUnknownField(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	document := documents.NewDocument(
		"TestDocument",
		map[string]any{
			"title": "Original title",
		},
	)
	document.Name = "TEST-INVALID"
	repository.items[document.Name] = document

	request := Request{
		Resource: "TestDocument",
		Method:   "update",
		Role:     "Administrator",
		Document: "TEST-INVALID",
		Values: map[string]any{
			"unknown_field": "invalid",
		},
	}

	if err := runtime.Update(context.Background(), request); err == nil {
		t.Fatal("expected unknown field error")
	}

	if repository.items["TEST-INVALID"].Values["title"] != "Original title" {
		t.Fatal("invalid update changed the document")
	}
}

func TestRuntimeCreate(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	request := Request{
		Resource: "TestDocument",
		Method:   "create",
		Role:     "Administrator",
		Document: "TEST-001",
		Values: map[string]any{
			"title": "Test document",
		},
	}

	if err := runtime.Create(context.Background(), request); err != nil {
		t.Fatalf("create document: %v", err)
	}

	if len(repository.items) != 1 {
		t.Fatalf("expected one saved document, got %d", len(repository.items))
	}

	document, ok := repository.items["TEST-001"]
	if !ok {
		t.Fatal("document was not saved with the expected name")
	}

	if document.Values["title"] != "Test document" {
		t.Fatal("document title was not saved correctly")
	}
}

func TestRuntimeCreatePermissionDenied(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	request := Request{
		Resource: "TestDocument",
		Method:   "create",
		Role:     "Guest",
		Document: "TEST-002",
		Values: map[string]any{
			"title": "Test document",
		},
	}

	if err := runtime.Create(context.Background(), request); err == nil {
		t.Fatal("expected permission error")
	}

	if len(repository.items) != 0 {
		t.Fatal("document should not have been saved")
	}
}

func TestRuntimeCreateRejectsUnknownField(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	request := Request{
		Resource: "TestDocument",
		Method:   "create",
		Role:     "Administrator",
		Document: "TEST-003",
		Values: map[string]any{
			"title":       "Test document",
			"unknown_key": "invalid",
		},
	}

	if err := runtime.Create(context.Background(), request); err == nil {
		t.Fatal("expected unknown field error")
	}

	if len(repository.items) != 0 {
		t.Fatal("invalid document should not have been saved")
	}
}

func TestRuntimeCreateRunsHooks(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	var hookCalled bool

	err := runtime.hooks.Register("before_create", func(value any) error {
		document, ok := value.(*documents.Document)
		if !ok {
			t.Fatal("hook received unexpected document type")
		}

		hookCalled = true
		document.Values["title"] = "Changed by hook"

		return nil
	})
	if err != nil {
		t.Fatalf("register hook: %v", err)
	}

	request := Request{
		Resource: "TestDocument",
		Method:   "create",
		Role:     "Administrator",
		Document: "TEST-004",
		Values: map[string]any{
			"title": "Original title",
		},
	}

	if err := runtime.Create(context.Background(), request); err != nil {
		t.Fatalf("create document: %v", err)
	}

	if !hookCalled {
		t.Fatal("before_create hook was not called")
	}

	document, ok := repository.items["TEST-004"]
	if !ok {
		t.Fatal("document was not saved")
	}

	if document.Values["title"] != "Changed by hook" {
		t.Fatal("hook modification was not persisted")
	}
}

func TestRuntimeDelete(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	document := documents.NewDocument(
		"TestDocument",
		map[string]any{"title": "Delete me"},
	)
	document.Name = "TEST-DELETE"
	repository.items[document.Name] = document

	request := Request{
		Resource: "TestDocument",
		Method:   "delete",
		Role:     "Administrator",
		Document: "TEST-DELETE",
	}

	if err := runtime.Delete(context.Background(), request); err != nil {
		t.Fatalf("delete document: %v", err)
	}

	if _, exists := repository.items["TEST-DELETE"]; exists {
		t.Fatal("document was not deleted")
	}
}

func TestRuntimeDeleteRunsHooks(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	document := documents.NewDocument(
		"TestDocument",
		map[string]any{"title": "Delete me"},
	)
	document.Name = "TEST-DELETE-HOOK"
	repository.items[document.Name] = document

	beforeCalled := false
	afterCalled := false

	if err := runtime.hooks.Register("before_delete", func(value any) error {
		beforeCalled = true
		return nil
	}); err != nil {
		t.Fatalf("register before_delete hook: %v", err)
	}

	if err := runtime.hooks.Register("after_delete", func(value any) error {
		afterCalled = true

		deleted, ok := value.(*documents.Document)
		if !ok {
			t.Fatal("after_delete received unexpected document type")
		}
		if deleted.Name != "TEST-DELETE-HOOK" {
			t.Fatal("after_delete received the wrong document")
		}

		return nil
	}); err != nil {
		t.Fatalf("register after_delete hook: %v", err)
	}

	request := Request{
		Resource: "TestDocument",
		Method:   "delete",
		Role:     "Administrator",
		Document: "TEST-DELETE-HOOK",
	}

	if err := runtime.Delete(context.Background(), request); err != nil {
		t.Fatalf("delete document: %v", err)
	}

	if !beforeCalled || !afterCalled {
		t.Fatal("delete hooks were not both called")
	}
}

func TestRuntimeSubmit(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	document := documents.NewDocument(
		"TestDocument",
		map[string]any{"title": "Submit me"},
	)
	document.Name = "TEST-SUBMIT"
	repository.items[document.Name] = document

	request := Request{
		Resource: "TestDocument",
		Method:   "submit",
		Role:     "Administrator",
		Document: "TEST-SUBMIT",
	}

	if err := runtime.Submit(context.Background(), request); err != nil {
		t.Fatalf("submit document: %v", err)
	}

	if repository.items["TEST-SUBMIT"].DocStatus != documents.DocStatusSubmitted {
		t.Fatal("document was not submitted")
	}
}

func TestRuntimeSubmitRunsHooks(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	document := documents.NewDocument(
		"TestDocument",
		map[string]any{"title": "Submit me"},
	)
	document.Name = "TEST-SUBMIT-HOOK"
	repository.items[document.Name] = document

	beforeCalled := false
	afterCalled := false

	if err := runtime.hooks.Register("before_submit", func(value any) error {
		beforeCalled = true
		return nil
	}); err != nil {
		t.Fatalf("register before_submit hook: %v", err)
	}

	if err := runtime.hooks.Register("after_submit", func(value any) error {
		afterCalled = true
		return nil
	}); err != nil {
		t.Fatalf("register after_submit hook: %v", err)
	}

	request := Request{
		Resource: "TestDocument",
		Method:   "submit",
		Role:     "Administrator",
		Document: "TEST-SUBMIT-HOOK",
	}

	if err := runtime.Submit(context.Background(), request); err != nil {
		t.Fatalf("submit document: %v", err)
	}

	if !beforeCalled || !afterCalled {
		t.Fatal("submit hooks were not both called")
	}
}

func TestRuntimeCancel(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	document := documents.NewDocument(
		"TestDocument",
		map[string]any{"title": "Cancel me"},
	)
	document.Name = "TEST-CANCEL"
	document.DocStatus = documents.DocStatusSubmitted
	repository.items[document.Name] = document

	request := Request{
		Resource: "TestDocument",
		Method:   "cancel",
		Role:     "Administrator",
		Document: "TEST-CANCEL",
	}

	if err := runtime.Cancel(context.Background(), request); err != nil {
		t.Fatalf("cancel document: %v", err)
	}

	if repository.items["TEST-CANCEL"].DocStatus != documents.DocStatusCancelled {
		t.Fatal("document was not cancelled")
	}
}

func TestRuntimeCancelRunsHooks(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	document := documents.NewDocument(
		"TestDocument",
		map[string]any{"title": "Cancel me"},
	)
	document.Name = "TEST-CANCEL-HOOK"
	document.DocStatus = documents.DocStatusSubmitted
	repository.items[document.Name] = document

	beforeCalled := false
	afterCalled := false

	if err := runtime.hooks.Register("before_cancel", func(value any) error {
		beforeCalled = true
		return nil
	}); err != nil {
		t.Fatalf("register before_cancel hook: %v", err)
	}

	if err := runtime.hooks.Register("after_cancel", func(value any) error {
		afterCalled = true
		return nil
	}); err != nil {
		t.Fatalf("register after_cancel hook: %v", err)
	}

	request := Request{
		Resource: "TestDocument",
		Method:   "cancel",
		Role:     "Administrator",
		Document: "TEST-CANCEL-HOOK",
	}

	if err := runtime.Cancel(context.Background(), request); err != nil {
		t.Fatalf("cancel document: %v", err)
	}

	if !beforeCalled || !afterCalled {
		t.Fatal("cancel hooks were not both called")
	}
}

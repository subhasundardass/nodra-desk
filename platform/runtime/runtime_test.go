package runtime

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/hooks"
	"github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/permissions"
	platformregistry "github.com/incurl/nodra-desk/platform/registry"
	_ "modernc.org/sqlite"
)

func newTestRuntime(
	t *testing.T,
) (*Runtime, *documents.Repository) {
	t.Helper()

	ctx := context.Background()

	sqlDB, err := sql.Open(
		"sqlite",
		"file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)",
	)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	if err := database.MigrateFramework(ctx, sqlDB, "sqlite"); err != nil {
		_ = sqlDB.Close()
		t.Fatalf("migrate framework schema: %v", err)
	}

	_, err = sqlDB.Exec(`CREATE TABLE tbl_testdocument (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		revision INTEGER NOT NULL DEFAULT 1,
		docstatus INTEGER NOT NULL DEFAULT 0,
		title TEXT NOT NULL,
		description TEXT
	)`)
	if err != nil {
		t.Fatalf("create physical test DocType table: %v", err)
	}

	t.Cleanup(func() { _ = sqlDB.Close() })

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
	})

	metadataRepository := metadata.NewRepository(sqlDB, "sqlite")

	if _, err := metadataRepository.EnsurePublished(ctx, definition); err != nil {
		t.Fatalf("publish test DocType: %v", err)
	}

	metadataService, err := metadata.NewService(ctx, metadataRepository)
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
			"TestDocument.custom",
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
			t.Fatalf("register method %s: %v", methodName, err)
		}
	}

	if err := methodRegistry.Register(methods.Method{
		Name:     "TestDocument.custom",
		Resource: "TestDocument",
		Action:   "read",
		Handler: func(ctx context.Context, call methods.Call) (any, error) {
			return call.Values["message"], nil
		},
	}); err != nil {
		t.Fatalf("register custom method: %v", err)
	}

	documentRepository := documents.NewRepository(sqlDB, "sqlite")
	documentService := documents.NewService(documentRepository)
	hookRegistry := hooks.NewRegistry()

	runtime := New(
		resources,
		methodRegistry,
		metadataService,
		permissions.NewService([]permissions.Permission{{Role: "Administrator", Resource: "TestDocument", Read: true, Create: true, Update: true, Delete: true, Submit: true, Cancel: true}}),
		documentService,
		hookRegistry,
	)

	return runtime, documentRepository
}

func TestRuntimeCallGetMethodRequiresDocument(t *testing.T) {
	runtime, _ := newTestRuntime(t)

	request := Request{
		Resource: "TestDocument",
		Method:   "get",
		Role:     "Administrator",
	}

	_, err := runtime.Call(context.Background(), request)
	if err == nil {
		t.Fatal("expected error when document is missing")
	}
}

func TestRuntimeCallCustomMethod(t *testing.T) {
	runtime, _ := newTestRuntime(t)

	request := Request{
		Resource: "TestDocument",
		Method:   "TestDocument.custom",
		Role:     "Administrator",
		Values: map[string]any{
			"message": "Hello from custom method",
		},
	}

	result, err := runtime.Call(context.Background(), request)
	if err != nil {
		t.Fatalf("call custom method: %v", err)
	}

	if result != "Hello from custom method" {
		t.Fatalf("unexpected result: %v", result)
	}
}

func testDocDefinition() metadata.Definition {
	return metadata.Normalize(metadata.Definition{
		Name:   "TestDocument",
		Module: "Testing",
		Fields: []metadata.Field{
			{Fieldname: "title", Label: "Title", Fieldtype: "Data", Required: true},
			{Fieldname: "description", Label: "Description", Fieldtype: "Data"},
		},
	})
}

func saveTestDocument(
	t *testing.T,
	repository *documents.Repository,
	document documents.Document,
) {
	t.Helper()

	if err := repository.Create(context.Background(), testDocDefinition(), document); err != nil {
		t.Fatalf("save test document: %v", err)
	}
}

func getTestDocument(
	t *testing.T,
	repository *documents.Repository,
	name string,
) documents.Document {
	t.Helper()

	document, err := repository.Get(
		context.Background(),
		testDocDefinition(),
		name,
	)
	if err != nil {
		t.Fatalf("get test document %q: %v", name, err)
	}

	return document
}

func TestRuntimeGet(t *testing.T) {
	runtime, repository := newTestRuntime(t)

	document := documents.NewDocument(
		"TestDocument",
		map[string]any{
			"title": "Existing document",
		},
	)
	document.Name = "TEST-GET"
	saveTestDocument(t, repository, document)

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
	saveTestDocument(t, repository, document)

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

	updated := getTestDocument(t, repository, "TEST-UPDATE")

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
	saveTestDocument(t, repository, document)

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

	if getTestDocument(t, repository, "TEST-INVALID").Values["title"] != "Original title" {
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

	document := getTestDocument(t, repository, "TEST-001")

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

	_, err := repository.Get(context.Background(), testDocDefinition(), "TEST-002")
	if err == nil {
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

	_, err := repository.Get(context.Background(), testDocDefinition(), "TEST-003")
	if err == nil {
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

	document := getTestDocument(t, repository, "TEST-004")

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
	saveTestDocument(t, repository, document)

	request := Request{
		Resource: "TestDocument",
		Method:   "delete",
		Role:     "Administrator",
		Document: "TEST-DELETE",
	}

	if err := runtime.Delete(context.Background(), request); err != nil {
		t.Fatalf("delete document: %v", err)
	}

	_, err := repository.Get(context.Background(), testDocDefinition(), "TEST-DELETE")
	if err == nil {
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
	saveTestDocument(t, repository, document)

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
	saveTestDocument(t, repository, document)

	request := Request{
		Resource: "TestDocument",
		Method:   "submit",
		Role:     "Administrator",
		Document: "TEST-SUBMIT",
	}

	if err := runtime.Submit(context.Background(), request); err != nil {
		t.Fatalf("submit document: %v", err)
	}

	if getTestDocument(t, repository, "TEST-SUBMIT").DocStatus != documents.DocStatusSubmitted {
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
	saveTestDocument(t, repository, document)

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
	saveTestDocument(t, repository, document)

	request := Request{
		Resource: "TestDocument",
		Method:   "cancel",
		Role:     "Administrator",
		Document: "TEST-CANCEL",
	}

	if err := runtime.Cancel(context.Background(), request); err != nil {
		t.Fatalf("cancel document: %v", err)
	}

	if getTestDocument(t, repository, "TEST-CANCEL").DocStatus != documents.DocStatusCancelled {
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
	saveTestDocument(t, repository, document)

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

func TestRuntimeListFiltersSortsAndPaginates(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	for _, item := range []struct {
		name, title, description string
	}{
		{"TEST-LIST-1", "Alpha", "north"},
		{"TEST-LIST-2", "Zulu", "north"},
		{"TEST-LIST-3", "Beta", "south"},
	} {
		document := documents.NewDocument("TestDocument", map[string]any{
			"title": item.title, "description": item.description,
		})
		document.Name = item.name
		saveTestDocument(t, repository, document)
	}

	result, err := runtime.List(context.Background(), Request{
		Resource: "TestDocument",
		Method:   "get",
		Role:     "Administrator",
	}, documents.ListOptions{
		Filters:   map[string]string{"description": "north"},
		SortBy:    "title",
		SortOrder: "DESC",
		Limit:     1,
		Offset:    0,
	})
	if err != nil {
		t.Fatalf("list documents: %v", err)
	}
	if result.Total != 2 || len(result.Items) != 1 {
		t.Fatalf("unexpected page result: %#v", result)
	}
	if result.Items[0].Name != "TEST-LIST-2" {
		t.Fatalf("expected Zulu first when sorting descending, got %q", result.Items[0].Name)
	}
}

func TestRuntimeSubmitReturnsPostCommitHookError(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	document := documents.NewDocument("TestDocument", map[string]any{"title": "Submit me"})
	document.Name = "TEST-SUBMIT-AFTER-FAIL"
	saveTestDocument(t, repository, document)
	if err := runtime.hooks.Register("after_submit", func(any) error { return errors.New("external notification failed") }); err != nil {
		t.Fatalf("register after_submit: %v", err)
	}
	err := runtime.Submit(context.Background(), Request{Resource: "TestDocument", Method: "submit", Role: "Administrator", Document: document.Name})
	if !errors.Is(err, ErrPostCommitHook) {
		t.Fatalf("expected post-commit hook error, got %v", err)
	}
	var postCommit *PostCommitHookError
	if !errors.As(err, &postCommit) {
		t.Fatalf("expected PostCommitHookError, got %T", err)
	}
	if postCommit.Event != "after_submit" || postCommit.DocType != "TestDocument" || postCommit.Document != document.Name {
		t.Fatalf("unexpected post-commit context: %#v", postCommit)
	}
	if saved := getTestDocument(t, repository, document.Name); saved.DocStatus != documents.DocStatusSubmitted {
		t.Fatal("submit was not persisted despite after hook failure")
	}
}

func TestRuntimeCancelReturnsPostCommitHookError(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	document := documents.NewDocument("TestDocument", map[string]any{"title": "Cancel me"})
	document.Name = "TEST-CANCEL-AFTER-FAIL"
	document.DocStatus = documents.DocStatusSubmitted
	saveTestDocument(t, repository, document)
	if err := runtime.hooks.Register("after_cancel", func(any) error { return errors.New("external notification failed") }); err != nil {
		t.Fatalf("register after_cancel: %v", err)
	}
	err := runtime.Cancel(context.Background(), Request{Resource: "TestDocument", Method: "cancel", Role: "Administrator", Document: document.Name})
	if !errors.Is(err, ErrPostCommitHook) {
		t.Fatalf("expected post-commit hook error, got %v", err)
	}
	if saved := getTestDocument(t, repository, document.Name); saved.DocStatus != documents.DocStatusCancelled {
		t.Fatal("cancel was not persisted despite after hook failure")
	}
}

func assertPostCommitHookError(t *testing.T, err error, event, name string) {
	t.Helper()
	if !errors.Is(err, ErrPostCommitHook) {
		t.Fatalf("expected post-commit hook error, got %v", err)
	}
	var postCommit *PostCommitHookError
	if !errors.As(err, &postCommit) {
		t.Fatalf("expected PostCommitHookError, got %T", err)
	}
	if postCommit.Event != event || postCommit.DocType != "TestDocument" || postCommit.Document != name {
		t.Fatalf("unexpected post-commit context: %#v", postCommit)
	}
}

func TestRuntimeCreateReturnsPostCommitHookError(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	name := "TEST-CREATE-AFTER-FAIL"
	if err := runtime.hooks.Register("after_create", func(any) error { return errors.New("after create failed") }); err != nil {
		t.Fatalf("register after_create: %v", err)
	}
	err := runtime.Create(context.Background(), Request{Resource: "TestDocument", Method: "create", Role: "Administrator", Document: name, Values: map[string]any{"title": "Created"}})
	assertPostCommitHookError(t, err, "after_create", name)
	if saved := getTestDocument(t, repository, name); saved.Values["title"] != "Created" {
		t.Fatal("create was not persisted despite after hook failure")
	}
}

func TestRuntimeUpdateReturnsPostCommitHookError(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	name := "TEST-UPDATE-AFTER-FAIL"
	document := documents.NewDocument("TestDocument", map[string]any{"title": "Before"})
	document.Name = name
	saveTestDocument(t, repository, document)
	if err := runtime.hooks.Register("after_update", func(any) error { return errors.New("after update failed") }); err != nil {
		t.Fatalf("register after_update: %v", err)
	}
	err := runtime.Update(context.Background(), Request{Resource: "TestDocument", Method: "update", Role: "Administrator", Document: name, Values: map[string]any{"title": "After"}})
	assertPostCommitHookError(t, err, "after_update", name)
	if saved := getTestDocument(t, repository, name); saved.Values["title"] != "After" {
		t.Fatal("update was not persisted despite after hook failure")
	}
}

func TestRuntimeDeleteReturnsPostCommitHookError(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	name := "TEST-DELETE-AFTER-FAIL"
	document := documents.NewDocument("TestDocument", map[string]any{"title": "Delete"})
	document.Name = name
	saveTestDocument(t, repository, document)
	if err := runtime.hooks.Register("after_delete", func(any) error { return errors.New("after delete failed") }); err != nil {
		t.Fatalf("register after_delete: %v", err)
	}
	err := runtime.Delete(context.Background(), Request{Resource: "TestDocument", Method: "delete", Role: "Administrator", Document: name})
	assertPostCommitHookError(t, err, "after_delete", name)
	if _, err := repository.Get(context.Background(), testDocDefinition(), name); err == nil {
		t.Fatal("delete was not persisted despite after hook failure")
	}
}

func TestRuntimeResolvesPublishedDocTypeWithoutStartupRegistrations(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	ctx := context.Background()

	definition := metadata.Normalize(metadata.Definition{
		Name:   "DynamicDocument",
		Module: "Testing",
		Fields: []metadata.Field{
			{Fieldname: "title", Label: "Title", Fieldtype: "Data"},
		},
	})
	if _, err := runtime.metadata.Publish(ctx, definition); err != nil {
		t.Fatalf("publish dynamic DocType: %v", err)
	}

	if _, ok := runtime.resources.Get("DynamicDocument"); ok {
		t.Fatal("published DocType should not be copied into the application resource registry")
	}
	if _, ok := runtime.methods.Get("DynamicDocument.get"); ok {
		t.Fatal("standard DocType operation should not be copied into the application method registry")
	}

	request := WithRolePermissions(Request{
		Resource: "DynamicDocument",
		Method:   "DynamicDocument.get",
		Role:     "Guest",
		Document: "DOES-NOT-EXIST",
	}, map[string][]string{"Guest": {"DynamicDocument:read"}})
	if err := runtime.Validate(request, "read"); err != nil {
		t.Fatalf("validate standard operation for newly published DocType: %v", err)
	}

	// A module can add a custom method to the DocType without registering a
	// duplicate Resource. Its method registration becomes available immediately.
	if err := runtime.methods.Register(methods.Method{
		Name:     "DynamicDocument.preview",
		Resource: "DynamicDocument",
		Action:   "read",
		Handler: func(context.Context, methods.Call) (any, error) {
			return "preview-ready", nil
		},
	}); err != nil {
		t.Fatalf("register custom DocType method: %v", err)
	}

	customRequest := WithRolePermissions(Request{
		Resource: "DynamicDocument",
		Method:   "DynamicDocument.preview",
		Role:     "Guest",
	}, map[string][]string{"Guest": {"DynamicDocument:read"}})
	if err := runtime.Validate(customRequest, "read"); err != nil {
		t.Fatalf("validate custom method on published DocType: %v", err)
	}
	result, err := runtime.Call(ctx, customRequest)
	if err != nil {
		t.Fatalf("call custom method on published DocType: %v", err)
	}
	if result != "preview-ready" {
		t.Fatalf("unexpected custom method result: %v", result)
	}

	_, err = runtime.Call(ctx, request)
	if errors.Is(err, ErrMethodNotRegistered) {
		t.Fatal("standard operation was not resolved from live metadata")
	}
}

func TestRuntimeCustomHandlerTakesPrecedenceOverStandardOperationSuffix(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	ctx := context.Background()
	definition := metadata.Normalize(metadata.Definition{
		Name:        "HandlerDocument",
		Module:      "Testing",
	})
	if _, err := runtime.metadata.Publish(ctx, definition); err != nil {
		t.Fatalf("publish DocType: %v", err)
	}
	if err := runtime.methods.Register(methods.Method{
		Name:     "HandlerDocument.get",
		Resource: "HandlerDocument",
		Action:   "read",
		Handler: func(context.Context, methods.Call) (any, error) {
			return "custom-handler", nil
		},
	}); err != nil {
		t.Fatalf("register custom handler: %v", err)
	}
	result, err := runtime.Call(ctx, WithRolePermissions(Request{
		Resource: "HandlerDocument",
		Method:   "HandlerDocument.get",
		Role:     "Guest",
	}, map[string][]string{"Guest": {"HandlerDocument:read"}}))
	if err != nil {
		t.Fatalf("call custom handler: %v", err)
	}
	if result != "custom-handler" {
		t.Fatalf("expected custom handler result, got %#v", result)
	}
}

func TestRuntimeRefreshMetadataUpdatesDocTypes(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	ctx := context.Background()

	definition := metadata.Normalize(metadata.Definition{
		Name:   "DynamicDocument",
		Module: "Testing",
		Fields: []metadata.Field{
			{Fieldname: "title", Label: "Title", Fieldtype: "Data"},
		},
	})

	if _, err := runtime.metadata.Publish(ctx, definition); err != nil {
		t.Fatalf("publish dynamic DocType: %v", err)
	}

	request := WithRolePermissions(Request{
		Resource: "DynamicDocument",
		Method:   "DynamicDocument.get",
		Role:     "Guest",
	}, map[string][]string{"Guest": {"DynamicDocument:read"}})
	if err := runtime.Validate(request, "read"); err != nil {
		t.Fatalf("newly published DocType should be available immediately: %v", err)
	}

	// Refresh is also available for definitions written outside Service.Publish.
	if err := runtime.RefreshMetadata(ctx); err != nil {
		t.Fatalf("refresh runtime metadata: %v", err)
	}

	// Metadata refresh does not change access; persisted Role.Permissions is authoritative.
	if err := runtime.Validate(request, "read"); err != nil {
		t.Fatalf("metadata refresh must not change role grants: %v", err)
	}
}

// TestRuntimeDoesNotDispatchApplicationResourceAsDocTypeOperation verifies
// standard-looking method names on application resources are not sent to the
// published DocType lifecycle.
func TestRuntimeDoesNotDispatchApplicationResourceAsDocTypeOperation(t *testing.T) {
	resources := platformregistry.NewRegistry()
	if err := resources.Register(platformregistry.Resource{
		Name:    "LegacyResource",
		Methods: []string{"get"},
	}); err != nil {
		t.Fatalf("register resource: %v", err)
	}
	methodRegistry := methods.NewRegistry()
	if err := methodRegistry.Register(methods.Method{
		Name:     "get",
		Resource: "LegacyResource",
	}); err != nil {
		t.Fatalf("register method: %v", err)
	}
	runtime := New(
		resources,
		methodRegistry,
		nil,
		nil,
		nil,
		nil,
	)

	_, err := runtime.Call(context.Background(), Request{
		Resource: "LegacyResource",
		Method:   "get",
	})
	if err == nil || err.Error() != "method handler is not registered" {
		t.Fatalf("Call() error = %v, want missing application handler error", err)
	}
}

// TestRuntimeListRejectsNonFilterableFields verifies filter capabilities are
// enforced consistently before selecting a storage backend.
func TestRuntimeListRejectsNonFilterableFields(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	definition := metadata.Definition{
		Name:   "UnfilterableDocument",
		Module: "Testing",
		Fields: []metadata.Field{
			{Fieldname: "payload", Label: "Payload", Fieldtype: "JSON"},
		},
	}
	if _, err := runtime.metadata.Publish(context.Background(), definition); err != nil {
		t.Fatalf("publish DocType: %v", err)
	}
	_, err := runtime.List(context.Background(), WithRolePermissions(Request{
		Resource: "UnfilterableDocument",
		Method:   "get",
		Role:     "Administrator",
	}, map[string][]string{"Administrator": {"UnfilterableDocument:read"}}), documents.ListOptions{
		Filters: map[string]string{"payload": "value"},
		Limit:   10,
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("List() error = %v, want ErrInvalidRequest for non-filterable field", err)
	}
}

func TestRuntimeAuthorizationDeniesEveryDocumentActionWithoutGrant(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	actions := []struct {
		method string
		action string
	}{
		{method: "get", action: "read"},
		{method: "create", action: "create"},
		{method: "update", action: "update"},
		{method: "delete", action: "delete"},
		{method: "submit", action: "submit"},
		{method: "cancel", action: "cancel"},
	}
	for _, item := range actions {
		t.Run(item.action, func(t *testing.T) {
			err := runtime.Validate(Request{
				Resource: "TestDocument",
				Method:   item.method,
				Roles:    []string{"Guest"},
			}, item.action)
			if !errors.Is(err, ErrPermissionDenied) {
				t.Fatalf("Validate(%q) error = %v, want ErrPermissionDenied", item.action, err)
			}
		})
	}
}

func TestRuntimeAuthorizationUsesAnyAssignedRoleButNeverCallerRole(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	request := Request{
		Resource: "TestDocument",
		Method:   "get",
		Role:     "Administrator",
		Roles:    []string{"Guest"},
	}
	if err := runtime.Validate(request, "read"); !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("caller-supplied Role must not override authenticated Roles: %v", err)
	}
	request.Roles = []string{"Guest", "Administrator"}
	if err := runtime.Validate(request, "read"); err != nil {
		t.Fatalf("expected permission when one assigned role grants access, got %v", err)
	}
}

func TestRuntimeCreateAssignsOwnerFromAuthenticatedActor(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	_, err := runtime.CreateWithResult(context.Background(), Request{
		Resource: "TestDocument",
		Method:   "create",
		Role:     "Administrator",
		ActorID:  37,
		Document: "TEST-ACTOR-OWNER",
		Values:   map[string]any{"title": "Created by actor"},
	})
	if err != nil {
		t.Fatalf("create document: %v", err)
	}

	document := getTestDocument(t, repository, "TEST-ACTOR-OWNER")
	if document.Owner != "37" {
		t.Fatalf("document owner = %q, want authenticated user ID %q", document.Owner, "37")
	}
}

func TestRuntimePassesActorIDToRegisteredMethod(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	if err := runtime.methods.Register(methods.Method{
		Name:     "TestDocument.actor",
		Resource: "TestDocument",
		Action:   "read",
		Handler: func(_ context.Context, call methods.Call) (any, error) {
			return call.ActorID, nil
		},
	}); err != nil {
		t.Fatalf("register actor method: %v", err)
	}

	result, err := runtime.Call(context.Background(), Request{
		Resource: "TestDocument",
		Method:   "TestDocument.actor",
		Role:     "Administrator",
		ActorID:  42,
	})
	if err != nil {
		t.Fatalf("call actor method: %v", err)
	}
	if result != 42 {
		t.Fatalf("handler actor ID = %#v, want 42", result)
	}
}


func TestRuntimeAuthorizationUsesPersistedRolePermissions(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	request := Request{
		Resource: "TestDocument",
		Method:   "get",
		Roles:    []string{"Operator"},
		rolePermissions: map[string][]string{
			"Operator": {"TestDocument:read"},
		},
	}
	if err := runtime.Validate(request, "read"); err != nil {
		t.Fatalf("persisted read grant should allow access: %v", err)
	}
	if err := runtime.Validate(request, "create"); !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("ungranted create should be denied, got %v", err)
	}
	request.rolePermissions["Operator"] = []string{"OtherDocument:read"}
	if err := runtime.Validate(request, "read"); !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("grant for another resource should be denied, got %v", err)
	}
}

func TestRuntimePassesPersistedRolePermissionsToMethodHandler(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	if err := runtime.methods.Register(methods.Method{
		Name: "TestDocument.permissions",
		Resource: "TestDocument",
		Action: "read",
		Handler: func(_ context.Context, call methods.Call) (any, error) {
			return call.RolePermissions["Operator"][0], nil
		},
	}); err != nil {
		t.Fatalf("register permission handler: %v", err)
	}
	result, err := runtime.Call(context.Background(), Request{
		Resource: "TestDocument",
		Method: "TestDocument.permissions",
		Roles: []string{"Operator"},
		rolePermissions: map[string][]string{"Operator": {"TestDocument:read"}},
	})
	if err != nil {
		t.Fatalf("call permission handler: %v", err)
	}
	if result != "TestDocument:read" {
		t.Fatalf("handler permission grant = %#v", result)
	}
}


func TestRuntimeSubmitRollsBackWhenTransactionalHookFails(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	document := documents.NewDocument("TestDocument", map[string]any{"title": "Atomic submit"})
	document.Name = "TEST-SUBMIT-ROLLBACK"
	saveTestDocument(t, repository, document)

	if err := runtime.hooks.RegisterTransactional("before_submit", func(ctx context.Context, tx *sql.Tx, value any) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO table_that_does_not_exist(value) VALUES (?)", "force rollback")
		return err
	}); err != nil {
		t.Fatalf("register transactional hook: %v", err)
	}

	err := runtime.Submit(context.Background(), Request{
		Resource: "TestDocument", Method: "submit", Role: "Administrator", Document: document.Name,
	})
	if err == nil {
		t.Fatal("expected transactional hook failure")
	}
	if got := getTestDocument(t, repository, document.Name).DocStatus; got != documents.DocStatusDraft {
		t.Fatalf("document status = %d, want draft after rollback", got)
	}
}

func TestRuntimeCancelRollsBackWhenTransactionalHookFails(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	document := documents.NewDocument("TestDocument", map[string]any{"title": "Atomic cancel"})
	document.Name = "TEST-CANCEL-ROLLBACK"
	document.DocStatus = documents.DocStatusSubmitted
	saveTestDocument(t, repository, document)

	if err := runtime.hooks.RegisterTransactional("before_cancel", func(ctx context.Context, tx *sql.Tx, value any) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO table_that_does_not_exist(value) VALUES (?)", "force rollback")
		return err
	}); err != nil {
		t.Fatalf("register transactional hook: %v", err)
	}

	err := runtime.Cancel(context.Background(), Request{
		Resource: "TestDocument", Method: "cancel", Role: "Administrator", Document: document.Name,
	})
	if err == nil {
		t.Fatal("expected transactional hook failure")
	}
	if got := getTestDocument(t, repository, document.Name).DocStatus; got != documents.DocStatusSubmitted {
		t.Fatalf("document status = %d, want submitted after rollback", got)
	}
}

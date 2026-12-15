package runtime

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
	platformquery "github.com/incurl/nodra-desk/internal/platform/query"
	platformregistry "github.com/incurl/nodra-desk/internal/platform/registry"
	platformschema "github.com/incurl/nodra-desk/internal/platform/schema"
	_ "modernc.org/sqlite"
)

func newTestRuntimeWithDB(
	t *testing.T,
) (*Runtime, *documents.Repository, *sql.DB) {
	t.Helper()

	ctx := context.Background()

	sqlDB, err := sql.Open(
		"sqlite",
		"file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)",
	)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	client := ent.NewClient(
		ent.Driver(entsql.OpenDB(dialect.SQLite, sqlDB)),
	)

	if err := client.Schema.Create(ctx); err != nil {
		_ = client.Close()
		_ = sqlDB.Close()
		t.Fatalf("create test schema: %v", err)
	}
	for _, statement := range []string{
		`CREATE TABLE role_permissions (role_name TEXT NOT NULL, doctype TEXT NOT NULL, can_read BOOLEAN NOT NULL DEFAULT FALSE, can_create BOOLEAN NOT NULL DEFAULT FALSE, can_write BOOLEAN NOT NULL DEFAULT FALSE, can_delete BOOLEAN NOT NULL DEFAULT FALSE, can_submit BOOLEAN NOT NULL DEFAULT FALSE, can_cancel BOOLEAN NOT NULL DEFAULT FALSE, PRIMARY KEY(role_name, doctype))`,
		`CREATE TABLE workflow_permissions (role_name TEXT NOT NULL, doctype TEXT NOT NULL, transition TEXT NOT NULL, PRIMARY KEY(role_name, doctype, transition))`,
		`INSERT INTO role_permissions (role_name, doctype, can_read, can_create, can_write, can_delete, can_submit, can_cancel) VALUES ('Administrator', 'TestDocument', TRUE, TRUE, TRUE, TRUE, TRUE, TRUE)`,
	} {
		if _, err := sqlDB.ExecContext(ctx, statement); err != nil { t.Fatalf("prepare permission test data: %v", err) }
	}

	t.Cleanup(func() {
		_ = client.Close()
		_ = sqlDB.Close()
	})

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
			{
				Fieldname: "state",
				Label:     "State",
				Fieldtype: "Select",
				Options:  []string{"Draft", "Approved"},
			},
			{
				Fieldname: "related",
				Label:     "Related document",
				Fieldtype: "Link",
				Options:   "TestDocument",
			},
		},
		Workflow: &metadata.Workflow{
			StateField: "state",
			States: []metadata.WorkflowState{
				{State: "Draft", DocStatus: 0, IsInitial: true},
				{State: "Approved", DocStatus: 51},
			},
			Transitions: []metadata.WorkflowTransition{
				{From: "Draft", Action: "approve", To: "Approved"},
			},
		},
	})
	if _, err := sqlDB.ExecContext(ctx, "INSERT INTO workflow_permissions (role_name, doctype, transition) VALUES (?, ?, ?)", "Administrator", "TestDocument", definition.Workflow.Transitions[0].ID); err != nil {
		t.Fatalf("seed workflow permission: %v", err)
	}

	metadataRepository := metadata.NewRepository(client)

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
			"list",
			"create",
			"get",
			"update",
			"delete",
			"submit",
			"cancel",
			"transition",
			"query",
			"TestDocument.custom",
		},
	}); err != nil {
		t.Fatalf("register resource: %v", err)
	}

	methodRegistry := methods.NewRegistry()

	for _, methodName := range []string{
		"list",
		"create",
		"get",
		"update",
		"delete",
		"submit",
		"cancel",
		"transition",
		"query",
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

	sqlDialect, err := platformschema.NewDialect(platformschema.DialectSQLite)
	if err != nil { t.Fatalf("create SQL dialect: %v", err) }
	if err := platformschema.EnsurePublishedTables(ctx, sqlDB, sqlDialect, metadataService.ListPublished()); err != nil { t.Fatalf("create DocType tables: %v", err) }
	documentRepository := documents.NewRepository(sqlDB, metadataService, sqlDialect)
	documentService := documents.NewService(documentRepository)
	hookRegistry := hooks.NewRegistry()

	queryCompiler, err := platformquery.NewCompiler(platformquery.SQLite)
	if err != nil { t.Fatalf("create query compiler: %v", err) }
	queryExecutor, err := platformquery.NewExecutor(sqlDB, queryCompiler)
	if err != nil { t.Fatalf("create query executor: %v", err) }

	runtime := New(
		resources,
		methodRegistry,
		metadataService,
		permissions.NewSQLService(permissions.NewSQLRepository(sqlDB, false)),
		documentService,
		hookRegistry,
	)
	runtime.SetQueryExecutor(queryExecutor)

	return runtime, documentRepository, sqlDB
}

func newTestRuntime(t *testing.T) (*Runtime, *documents.Repository) {
	runtime, repository, _ := newTestRuntimeWithDB(t)
	return runtime, repository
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

func saveTestDocument(
	t *testing.T,
	repository *documents.Repository,
	document documents.Document,
) {
	t.Helper()

	if err := repository.Create(context.Background(), document); err != nil {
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
		"TestDocument",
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

	_, err := repository.Get(context.Background(), "TestDocument", "TEST-002")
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

	_, err := repository.Get(context.Background(), "TestDocument", "TEST-003")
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

	_, err := repository.Get(context.Background(), "TestDocument", "TEST-DELETE")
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

func TestRuntimeWorkflowTransitionRequiresExactGrantAndPersistsState(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	document := documents.NewDocument("TestDocument", map[string]any{"title":"Needs approval", "state":"Draft"})
	document.Name = "TEST-WORKFLOW"
	saveTestDocument(t, repository, document)

	request := Request{Resource:"TestDocument", Method:"transition", Role:"Administrator", Document:"TEST-WORKFLOW"}
	if err := runtime.Transition(context.Background(), request, "approve"); err != nil { t.Fatalf("approve document: %v", err) }
	updated := getTestDocument(t, repository, "TEST-WORKFLOW")
	if updated.Values["state"] != "Approved" { t.Fatalf("expected Approved state, got %v", updated.Values["state"]) }
	if updated.DocStatus != documents.DocStatusSubmitted { t.Fatalf("expected submitted DocStatus, got %d", updated.DocStatus) }
}

func TestRuntimeWorkflowTransitionDeniedWithoutGrant(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	document := documents.NewDocument("TestDocument", map[string]any{"title":"Needs approval", "state":"Draft"})
	document.Name = "TEST-WORKFLOW-DENIED"
	saveTestDocument(t, repository, document)

	request := Request{Resource:"TestDocument", Method:"transition", Role:"Guest", Document:"TEST-WORKFLOW-DENIED"}
	if err := runtime.Transition(context.Background(), request, "approve"); err != ErrPermissionDenied { t.Fatalf("expected permission denied, got %v", err) }
	if getTestDocument(t, repository, "TEST-WORKFLOW-DENIED").Values["state"] != "Draft" { t.Fatal("denied transition changed the document") }
}

func TestRuntimeDefaultsToDenyWithoutExplicitPermissionService(t *testing.T) {
	configured, _ := newTestRuntime(t)
	runtime := New(configured.resources, configured.methods, configured.metadata, nil, configured.documents, configured.hooks)
	err := runtime.Validate(Request{
		Resource: "TestDocument", Method: "get", Role: "Administrator",
	}, "read")
	if err != ErrPermissionDenied { t.Fatalf("expected default deny, got %v", err) }
}


func TestRuntimeLinkValidationRequiresReadPermissionOnTarget(t *testing.T) {
	runtime, repository, sqlDB := newTestRuntimeWithDB(t)
	ctx := context.Background()
	target := documents.NewDocument("TestDocument", map[string]any{"title":"Private target"})
	target.Name = "LINK-TARGET"
	saveTestDocument(t, repository, target)
	if _, err := sqlDB.ExecContext(ctx,
		"INSERT INTO role_permissions (role_name, doctype, can_read, can_create, can_write, can_delete, can_submit, can_cancel) VALUES (?, ?, FALSE, TRUE, FALSE, FALSE, FALSE, FALSE)",
		"Creator", "TestDocument",
	); err != nil { t.Fatal(err) }
	err := runtime.Create(ctx, Request{
		Resource:"TestDocument", Method:"create", Role:"Creator", Document:"LINK-SOURCE",
		Values:map[string]any{"title":"Source","related":"LINK-TARGET"},
	})
	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("expected linked target read permission denial, got %v", err)
	}
	if _, err := repository.Get(ctx, "TestDocument", "LINK-SOURCE"); !errors.Is(err, documents.ErrNotFound) {
		t.Fatalf("source document should not have been created, got %v", err)
	}
}


func TestRuntimeQueryUsesReadPermissionAndMetadata(t *testing.T) {
	runtime, repository := newTestRuntime(t)
	for _, item := range []struct{name, title string}{
		{"QUERY-1", "Alpha"}, {"QUERY-2", "Beta"}, {"QUERY-3", "Alpine"},
	} {
		doc := documents.NewDocument("TestDocument", map[string]any{"title": item.title})
		doc.Name = item.name
		saveTestDocument(t, repository, doc)
	}
	result, err := runtime.Query(context.Background(), Request{
		Resource:"TestDocument", Method:"query", Role:"Administrator",
	}, platformquery.Request{
		Fields: []string{"name", "title"},
		Filters: []platformquery.Filter{{Field:"title", Operator:platformquery.OpStartsWith, Value:"Al"}},
		Sort: []platformquery.Sort{{Field:"name"}},
	})
	if err != nil { t.Fatalf("query runtime: %v", err) }
	if result.Total != 2 || len(result.Rows) != 2 { t.Fatalf("expected two matching rows, got total=%d rows=%d", result.Total, len(result.Rows)) }
	if result.Rows[0]["title"] != "Alpha" { t.Fatalf("unexpected first row: %#v", result.Rows[0]) }
}

func TestRuntimeQueryDeniesWithoutReadPermission(t *testing.T) {
	runtime, _ := newTestRuntime(t)
	_, err := runtime.Query(context.Background(), Request{
		Resource:"TestDocument", Method:"query", Role:"Guest",
	}, platformquery.Request{Fields:[]string{"name"}})
	if err != ErrPermissionDenied { t.Fatalf("expected permission denied, got %v", err) }
}

func TestRuntimeExportCSVUsesReadPermissionAndSanitizesCells(t *testing.T) {
	runtime, repository, _ := newTestRuntimeWithDB(t)
	ctx := context.Background()
	for _, doc := range []documents.Document{
		{DocType: "TestDocument", Name: "DOC-1", Owner: "admin", Values: map[string]any{"title": "=HYPERLINK(\"https://example.com\")"}},
		{DocType: "TestDocument", Name: "DOC-2", Owner: "admin", Values: map[string]any{"title": "Ordinary record"}},
	} {
		if err := repository.Create(ctx, doc); err != nil { t.Fatal(err) }
	}
	request := Request{Resource: "TestDocument", Method: "TestDocument.query", Roles: []string{"Administrator"}}
	content, truncated, err := runtime.ExportCSV(ctx, request, platformquery.Request{
		Fields: []string{"name", "title"},
		Sort: []platformquery.Sort{{Field: "name"}},
	})
	if err != nil { t.Fatal(err) }
	if truncated { t.Fatal("two-row export must not be truncated") }
	if !strings.HasPrefix(content, "\\uFEFF") { t.Fatalf("CSV should include a UTF-8 BOM: %q", content[:min(len(content), 12)]) }
	if !strings.Contains(content, "'=HYPERLINK") { t.Fatalf("formula-like cell was not neutralized: %s", content) }
	if !strings.Contains(content, "DOC-2") { t.Fatalf("expected all records in export: %s", content) }
}

func TestRuntimeExportCSVRequiresReadPermission(t *testing.T) {
	runtime, _, _ := newTestRuntimeWithDB(t)
	_, _, err := runtime.ExportCSV(context.Background(), Request{
		Resource: "TestDocument", Method: "TestDocument.query", Roles: []string{"Guest"},
	}, platformquery.Request{Fields: []string{"name"}})
	if err == nil { t.Fatal("expected export to enforce DocType read permission") }
}

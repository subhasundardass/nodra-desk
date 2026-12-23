package migrations

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/schema"
	_ "modernc.org/sqlite"
)

type mockIntrospector struct {
	exists       bool
	table        schema.TableSchema
	existsErr    error
	inspectErr   error
	inspectCalls int
}

func (m *mockIntrospector) TableExists(
	_ context.Context,
	_ string,
) (bool, error) {
	return m.exists, m.existsErr
}

func (m *mockIntrospector) InspectTable(
	_ context.Context,
	_ string,
) (schema.TableSchema, error) {
	m.inspectCalls++
	return m.table, m.inspectErr
}


type mockChildDefinitionResolver struct {
	definitions map[string]metadata.VersionedDefinition
}

func (m mockChildDefinitionResolver) GetPublished(_ context.Context, name string) (metadata.VersionedDefinition, error) {
	item, ok := m.definitions[name]
	if !ok {
		return metadata.VersionedDefinition{}, metadata.ErrNotFound
	}
	return item, nil
}

type mockExecutor struct {
	called        bool
	approved      bool
	allowBreaking bool
	plan          schema.MigrationPlan
	err           error
}

func (m *mockExecutor) Execute(
	_ context.Context,
	plan schema.MigrationPlan,
	approved bool,
	allowBreaking bool,
) error {
	m.called = true
	m.plan = plan
	m.approved = approved
	m.allowBreaking = allowBreaking
	return m.err
}

func newTestRepository(t *testing.T) *Repository {
	t.Helper()

	ctx := context.Background()

	db, err := sql.Open(
		"sqlite",
		"file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)",
	)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	client := ent.NewClient(
		ent.Driver(entsql.OpenDB(dialect.SQLite, db)),
	)

	if err := client.Schema.Create(ctx); err != nil {
		_ = client.Close()
		_ = db.Close()
		t.Fatalf("create test schema: %v", err)
	}

	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})

	return NewRepository(client)
}

func validDefinition() metadata.Definition {
	return metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				Fieldname: "customer_name",
				Label:     "Customer Name",
				Fieldtype: "Data",
				Required:  true,
			},
		},
	}
}

func validPreview() MigrationPreview {
	return MigrationPreview{
		ID:      "migration-001",
		DocType: "Customer",
		DesiredSchema: schema.DocTypeSchema{
			DocType: "Customer",
			Table: schema.TableSchema{
				Name: "tbl_customer",
			},
		},
		Plan: schema.MigrationPlan{
			DocType: "Customer",
			Table:   "tbl_customer",
		},
	}
}

func newTestService(
	introspector schema.DatabaseIntrospector,
	executor SchemaExecutor,
	repository *Repository,
) *Service {
	return NewService(introspector, executor, repository)
}

func savePreview(
	t *testing.T,
	repository *Repository,
	preview MigrationPreview,
) {
	t.Helper()

	err := repository.Save(context.Background(), MigrationRecord{
		ID:        preview.ID,
		Scope:     MigrationScopeDocType,
		DocType:   preview.DocType,
		Table:     preview.Plan.Table,
		Status:    MigrationStatusPreview,
		Plan:      preview.Plan,
		CreatedAt: time.Now(),
	})
	if err != nil {
		t.Fatalf("save preview: %v", err)
	}
}

func breakingPreview() MigrationPreview {
	preview := validPreview()
	preview.Plan.Breaking = true
	return preview
}

func TestValidateApproval(t *testing.T) {
	tests := []struct {
		name     string
		preview  MigrationPreview
		approval MigrationApproval
		wantErr  bool
	}{
		{
			name:     "approval required",
			preview:  validPreview(),
			approval: MigrationApproval{Approved: false},
			wantErr:  true,
		},
		{
			name:     "approved migration",
			preview:  validPreview(),
			approval: MigrationApproval{Approved: true},
			wantErr:  false,
		},
		{
			name:     "breaking migration requires additional approval",
			preview:  breakingPreview(),
			approval: MigrationApproval{Approved: true},
			wantErr:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateApproval(test.preview, test.approval)
			if (err != nil) != test.wantErr {
				t.Fatalf(
					"ValidateApproval() error = %v, wantErr %v",
					err,
					test.wantErr,
				)
			}
		})
	}
}

func TestValidateApprovalAllowsBreakingMigration(t *testing.T) {
	err := ValidateApproval(breakingPreview(), MigrationApproval{
		Approved:      true,
		AllowBreaking: true,
	})
	if err != nil {
		t.Fatalf("ValidateApproval() error = %v", err)
	}
}

func TestValidateApprovalRejectsInvalidPreview(t *testing.T) {
	preview := validPreview()
	preview.Plan.DocType = "Supplier"

	err := ValidateApproval(preview, MigrationApproval{
		Approved: true,
	})
	if err == nil {
		t.Fatal("expected invalid preview error")
	}
}


func TestServicePreviewIncludesPublishedChildDocTypeTable(t *testing.T) {
	repository := newTestRepository(t)
	parent := validDefinition()
	parent.Name = "Order"
	parent.Fields = append(parent.Fields, metadata.Field{
		Fieldname: "items",
		Label: "Items",
		Fieldtype: "Table",
		Options: "OrderItem",
	})
	child := metadata.Definition{
		Name: "OrderItem",
		Module: "Sales",
		IsChild: true,
		Fields: []metadata.Field{{
			Fieldname: "item_code",
			Label: "Item Code",
			Fieldtype: "Data",
			Required: true,
		}},
	}
	service := NewService(
		&mockIntrospector{exists: false},
		&mockExecutor{},
		repository,
		mockChildDefinitionResolver{definitions: map[string]metadata.VersionedDefinition{
			"OrderItem": {Definition: child, Version: 1},
		}},
	)

	preview, err := service.Preview(context.Background(), parent)
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	if len(preview.Plan.Tables) != 2 {
		t.Fatalf("migration tables = %d, want parent and child", len(preview.Plan.Tables))
	}
	if preview.Plan.Tables[0].Name != "tbl_order" || preview.Plan.Tables[1].Name != "tbl_orderitem" {
		t.Fatalf("migration tables = %q, %q", preview.Plan.Tables[0].Name, preview.Plan.Tables[1].Name)
	}
	created := map[string]bool{}
	for _, operation := range preview.Plan.Operations {
		if operation.Kind == schema.OperationCreateTable {
			created[operation.Table] = true
		}
	}
	if !created["tbl_order"] || !created["tbl_orderitem"] {
		t.Fatalf("create-table operations do not cover both tables: %#v", created)
	}
	record, err := repository.Get(context.Background(), preview.ID)
	if err != nil {
		t.Fatalf("load persisted preview: %v", err)
	}
	if len(record.Plan.Tables) != 2 {
		t.Fatalf("persisted migration tables = %d, want 2", len(record.Plan.Tables))
	}
}

func TestServicePreviewCreatesNewTable(t *testing.T) {
	repository := newTestRepository(t)
	executor := &mockExecutor{}

	service := newTestService(
		&mockIntrospector{exists: false},
		executor,
		repository,
	)

	preview, err := service.Preview(context.Background(), validDefinition())
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}

	if preview.ID == "" {
		t.Fatal("expected generated migration ID")
	}
	if preview.DocType != "Customer" {
		t.Fatalf("DocType = %q, want Customer", preview.DocType)
	}
	if preview.Plan.Table != "tbl_customer" {
		t.Fatalf("table = %q, want tbl_customer", preview.Plan.Table)
	}
	if executor.called {
		t.Fatal("Preview() must not execute the migration")
	}

	record, err := repository.Get(context.Background(), preview.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if record.Scope != MigrationScopeDocType {
		t.Fatalf("scope = %q, want doctype", record.Scope)
	}
	if record.Status != MigrationStatusPreview {
		t.Fatalf("status = %q, want preview", record.Status)
	}
	if record.DocType != "Customer" {
		t.Fatalf("saved DocType = %q, want Customer", record.DocType)
	}
}

func TestServicePreviewDoesNotPersistNoOpMigration(t *testing.T) {
	repository := newTestRepository(t)
	desired, err := schema.NewMapper().Map(validDefinition())
	if err != nil {
		t.Fatalf("map test DocType: %v", err)
	}

	service := newTestService(
		&mockIntrospector{
			exists: true,
			table:  desired.Table,
		},
		nil,
		repository,
	)

	preview, err := service.Preview(context.Background(), validDefinition())
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	if len(preview.Plan.Operations) != 0 {
		t.Fatalf("operations = %d, want 0", len(preview.Plan.Operations))
	}

	records, err := repository.ListByDocType(context.Background(), "Customer")
	if err != nil {
		t.Fatalf("ListByDocType() error = %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("no-op preview saved %d migration records, want 0", len(records))
	}
}

func TestServicePreviewInspectsExistingTable(t *testing.T) {
	repository := newTestRepository(t)
	introspector := &mockIntrospector{
		exists: true,
		table: schema.TableSchema{
			Name: "tbl_customer",
		},
	}

	service := newTestService(introspector, nil, repository)

	preview, err := service.Preview(context.Background(), validDefinition())
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}

	if introspector.inspectCalls != 1 {
		t.Fatalf("InspectTable() calls = %d, want 1", introspector.inspectCalls)
	}
	if preview.ExistingSchema == nil {
		t.Fatal("expected existing schema in preview")
	}
	if preview.ExistingSchema.Name != "tbl_customer" {
		t.Fatalf("existing table = %q, want tbl_customer", preview.ExistingSchema.Name)
	}
}

func TestServicePreviewPropagatesInspectionError(t *testing.T) {
	expectedErr := errors.New("inspection failed")
	repository := newTestRepository(t)

	service := newTestService(
		&mockIntrospector{
			exists:     true,
			inspectErr: expectedErr,
		},
		nil,
		repository,
	)

	_, err := service.Preview(context.Background(), validDefinition())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("Preview() error = %v, want %v", err, expectedErr)
	}

	records, err := repository.ListByDocType(context.Background(), "Customer")
	if err != nil {
		t.Fatalf("ListByDocType() error = %v", err)
	}
	if len(records) != 0 {
		t.Fatal("Preview() must not save a record when inspection fails")
	}
}

func TestServicePreviewPropagatesRepositoryError(t *testing.T) {
	t.Skip("requires an injectable repository failure")
}

func TestServiceExecuteRequiresApproval(t *testing.T) {
	repository := newTestRepository(t)
	executor := &mockExecutor{}
	preview := validPreview()

	service := newTestService(nil, executor, repository)

	err := service.Execute(context.Background(), preview, MigrationApproval{
		Approved: false,
	})
	if err == nil {
		t.Fatal("expected approval error")
	}
	if executor.called {
		t.Fatal("executor must not be called without approval")
	}
}

func TestServiceExecuteAllowsApprovedMigration(t *testing.T) {
	repository := newTestRepository(t)
	executor := &mockExecutor{}
	preview := validPreview()
	savePreview(t, repository, preview)

	service := newTestService(nil, executor, repository)

	err := service.Execute(context.Background(), preview, MigrationApproval{
		Approved: true,
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !executor.called {
		t.Fatal("expected executor to be called")
	}
	if !executor.approved {
		t.Fatal("expected executor approval flag to be true")
	}
	if executor.allowBreaking {
		t.Fatal("expected breaking approval flag to be false")
	}

	record, err := repository.Get(context.Background(), preview.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if record.Status != MigrationStatusExecuted {
		t.Fatalf("status = %q, want executed", record.Status)
	}
	if record.ApprovedAt == nil {
		t.Fatal("expected approval timestamp")
	}
	if record.ExecutedAt == nil {
		t.Fatal("expected execution timestamp")
	}
	if record.Error != "" {
		t.Fatalf("unexpected migration error: %q", record.Error)
	}
}

func TestServiceExecuteRequiresBreakingApproval(t *testing.T) {
	repository := newTestRepository(t)
	executor := &mockExecutor{}
	preview := breakingPreview()
	savePreview(t, repository, preview)

	service := newTestService(nil, executor, repository)

	err := service.Execute(context.Background(), preview, MigrationApproval{
		Approved: true,
	})
	if err == nil {
		t.Fatal("expected breaking approval error")
	}
	if executor.called {
		t.Fatal("executor must not run without breaking approval")
	}
}

func TestServiceExecuteAllowsBreakingMigration(t *testing.T) {
	repository := newTestRepository(t)
	executor := &mockExecutor{}
	preview := breakingPreview()
	savePreview(t, repository, preview)

	service := newTestService(nil, executor, repository)

	err := service.Execute(context.Background(), preview, MigrationApproval{
		Approved:      true,
		AllowBreaking: true,
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !executor.called {
		t.Fatal("expected executor to be called")
	}
	if !executor.allowBreaking {
		t.Fatal("expected breaking approval flag to be true")
	}
}

func TestServiceExecuteRecordsFailure(t *testing.T) {
	expectedErr := errors.New("database execution failed")
	repository := newTestRepository(t)
	executor := &mockExecutor{err: expectedErr}
	preview := validPreview()
	savePreview(t, repository, preview)

	service := newTestService(nil, executor, repository)

	err := service.Execute(context.Background(), preview, MigrationApproval{
		Approved: true,
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("Execute() error = %v, want %v", err, expectedErr)
	}

	record, err := repository.Get(context.Background(), preview.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if record.Status != MigrationStatusFailed {
		t.Fatalf("status = %q, want failed", record.Status)
	}
	if record.Error != expectedErr.Error() {
		t.Fatalf("record error = %q, want %q", record.Error, expectedErr.Error())
	}
	if record.ApprovedAt == nil {
		t.Fatal("expected approval timestamp to be retained")
	}
	if record.ExecutedAt != nil {
		t.Fatal("failed migration must not have an execution timestamp")
	}
}

func TestServiceExecuteRejectsModifiedPreview(t *testing.T) {
	repository := newTestRepository(t)
	executor := &mockExecutor{}
	preview := validPreview()
	savePreview(t, repository, preview)

	preview.Plan.Table = "tbl_supplier"

	service := newTestService(nil, executor, repository)

	err := service.Execute(context.Background(), preview, MigrationApproval{
		Approved: true,
	})
	if err == nil {
		t.Fatal("expected modified preview to be rejected")
	}
	if executor.called {
		t.Fatal("executor must not run with a modified preview")
	}
}

func TestServiceExecuteRejectsAlreadyExecutedMigration(t *testing.T) {
	repository := newTestRepository(t)
	executor := &mockExecutor{}
	preview := validPreview()
	savePreview(t, repository, preview)

	record, err := repository.Get(context.Background(), preview.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	record.Status = MigrationStatusExecuted

	if err := repository.Update(context.Background(), record); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	service := newTestService(nil, executor, repository)

	err = service.Execute(context.Background(), preview, MigrationApproval{
		Approved: true,
	})
	if err == nil {
		t.Fatal("expected already executed migration to be rejected")
	}
	if executor.called {
		t.Fatal("executor must not run an already executed migration")
	}
}

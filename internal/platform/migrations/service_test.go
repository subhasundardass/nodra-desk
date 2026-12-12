package migrations

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/schema"
)

// mockIntrospector provides controlled database schema information for tests.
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

// mockExecutor records execution arguments and allows execution failures.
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

// mockRepository stores migration records in memory for service tests.
type mockRepository struct {
	records     map[string]MigrationRecord
	saveErr     error
	getErr      error
	updateErr   error
	saveCalls   int
	getCalls    int
	updateCalls int
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		records: make(map[string]MigrationRecord),
	}
}

func (m *mockRepository) Save(
	_ context.Context,
	record MigrationRecord,
) error {
	m.saveCalls++
	if m.saveErr != nil {
		return m.saveErr
	}
	if _, exists := m.records[record.ID]; exists {
		return errors.New("migration already exists")
	}
	m.records[record.ID] = record
	return nil
}

func (m *mockRepository) Get(
	_ context.Context,
	id string,
) (MigrationRecord, error) {
	m.getCalls++
	if m.getErr != nil {
		return MigrationRecord{}, m.getErr
	}

	record, exists := m.records[id]
	if !exists {
		return MigrationRecord{}, errors.New("migration not found")
	}
	return record, nil
}

func (m *mockRepository) Update(
	_ context.Context,
	record MigrationRecord,
) error {
	m.updateCalls++
	if m.updateErr != nil {
		return m.updateErr
	}
	if _, exists := m.records[record.ID]; !exists {
		return errors.New("migration not found")
	}
	m.records[record.ID] = record
	return nil
}

func (m *mockRepository) ListByDocType(
	_ context.Context,
	docType string,
) ([]MigrationRecord, error) {
	var records []MigrationRecord
	for _, record := range m.records {
		if record.DocType == docType {
			records = append(records, record)
		}
	}
	return records, nil
}

// validDefinition returns a minimal valid Customer DocType definition.
func validDefinition() metadata.Definition {
	return metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				FieldID:   "fld_customer_name",
				Fieldname: "customer_name",
				Label:     "Customer Name",
				Fieldtype: "Data",
				Required:  true,
			},
		},
	}
}

// validPreview returns a minimal valid migration preview for approval tests.
func validPreview() MigrationPreview {
	return MigrationPreview{
		ID:      "migration-001",
		DocType: "Customer",
		DesiredSchema: schema.DocTypeSchema{
			DocType: "Customer",
			Table: schema.TableSchema{
				Name: "dt_customer",
			},
		},
		Plan: schema.MigrationPlan{
			DocType: "Customer",
			Table:   "dt_customer",
		},
	}
}

// newTestService creates a service with in-memory test dependencies.
func newTestService(
	introspector schema.DatabaseIntrospector,
	executor SchemaExecutor,
	repository Repository,
) *Service {
	return NewService(introspector, executor, repository)
}

// savePreview creates the persisted preview record required by Execute.
func savePreview(
	t *testing.T,
	repository *mockRepository,
	preview MigrationPreview,
) {
	t.Helper()

	err := repository.Save(context.Background(), MigrationRecord{
		ID:        preview.ID,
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

func TestValidateApproval(t *testing.T) {
	tests := []struct {
		name     string
		preview  MigrationPreview
		approval MigrationApproval
		wantErr  bool
	}{
		{
			name:    "approval required",
			preview: validPreview(),
			approval: MigrationApproval{
				Approved: false,
			},
			wantErr: true,
		},
		{
			name:    "approved migration",
			preview: validPreview(),
			approval: MigrationApproval{
				Approved: true,
			},
			wantErr: false,
		},
		{
			name:    "breaking migration requires additional approval",
			preview: breakingPreview(),
			approval: MigrationApproval{
				Approved: true,
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateApproval(test.preview, test.approval)
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidateApproval() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestValidateApprovalAllowsBreakingMigration(t *testing.T) {
	preview := breakingPreview()

	err := ValidateApproval(preview, MigrationApproval{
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

// breakingPreview returns a preview containing a breaking schema operation.
func breakingPreview() MigrationPreview {
	preview := validPreview()
	preview.Plan.Breaking = true
	return preview
}

func TestServicePreviewCreatesNewTable(t *testing.T) {
	introspector := &mockIntrospector{
		exists: false,
	}
	executor := &mockExecutor{}
	repository := newMockRepository()

	service := newTestService(introspector, executor, repository)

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
	if preview.Plan.Table != "dt_customer" {
		t.Fatalf("table = %q, want dt_customer", preview.Plan.Table)
	}
	if executor.called {
		t.Fatal("Preview() must not execute the migration")
	}
	if repository.saveCalls != 1 {
		t.Fatalf("Save() calls = %d, want 1", repository.saveCalls)
	}

	record, err := repository.Get(context.Background(), preview.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if record.Status != MigrationStatusPreview {
		t.Fatalf("status = %q, want preview", record.Status)
	}
	if record.DocType != "Customer" {
		t.Fatalf("saved DocType = %q, want Customer", record.DocType)
	}
}

func TestServicePreviewInspectsExistingTable(t *testing.T) {
	introspector := &mockIntrospector{
		exists: true,
		table: schema.TableSchema{
			Name: "dt_customer",
		},
	}
	repository := newMockRepository()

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
	if preview.ExistingSchema.Name != "dt_customer" {
		t.Fatalf(
			"existing table = %q, want dt_customer",
			preview.ExistingSchema.Name,
		)
	}
}

func TestServicePreviewPropagatesInspectionError(t *testing.T) {
	expectedErr := errors.New("inspection failed")

	introspector := &mockIntrospector{
		exists:     true,
		inspectErr: expectedErr,
	}
	repository := newMockRepository()

	service := newTestService(introspector, nil, repository)

	_, err := service.Preview(context.Background(), validDefinition())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("Preview() error = %v, want %v", err, expectedErr)
	}

	if repository.saveCalls != 0 {
		t.Fatal("Preview() must not save a record when inspection fails")
	}
}

func TestServicePreviewPropagatesRepositoryError(t *testing.T) {
	expectedErr := errors.New("repository unavailable")

	repository := newMockRepository()
	repository.saveErr = expectedErr

	service := newTestService(
		&mockIntrospector{},
		nil,
		repository,
	)

	_, err := service.Preview(context.Background(), validDefinition())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("Preview() error = %v, want %v", err, expectedErr)
	}
}

func TestServiceExecuteRequiresApproval(t *testing.T) {
	preview := validPreview()
	executor := &mockExecutor{}
	repository := newMockRepository()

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
	if repository.getCalls != 0 {
		t.Fatal("repository must not be accessed before approval validation")
	}
}

func TestServiceExecuteAllowsApprovedMigration(t *testing.T) {
	preview := validPreview()
	executor := &mockExecutor{}
	repository := newMockRepository()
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

	record := repository.records[preview.ID]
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
	preview := breakingPreview()
	executor := &mockExecutor{}
	repository := newMockRepository()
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
	preview := breakingPreview()
	executor := &mockExecutor{}
	repository := newMockRepository()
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

	preview := validPreview()
	executor := &mockExecutor{
		err: expectedErr,
	}
	repository := newMockRepository()
	savePreview(t, repository, preview)

	service := newTestService(nil, executor, repository)

	err := service.Execute(context.Background(), preview, MigrationApproval{
		Approved: true,
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("Execute() error = %v, want %v", err, expectedErr)
	}

	record := repository.records[preview.ID]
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
	preview := validPreview()
	executor := &mockExecutor{}
	repository := newMockRepository()
	savePreview(t, repository, preview)

	preview.Plan.Table = "dt_supplier"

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
	preview := validPreview()
	executor := &mockExecutor{}
	repository := newMockRepository()
	savePreview(t, repository, preview)

	record := repository.records[preview.ID]
	record.Status = MigrationStatusExecuted
	repository.records[preview.ID] = record

	service := newTestService(nil, executor, repository)

	err := service.Execute(context.Background(), preview, MigrationApproval{
		Approved: true,
	})
	if err == nil {
		t.Fatal("expected already executed migration to be rejected")
	}
	if executor.called {
		t.Fatal("executor must not run an already executed migration")
	}
}

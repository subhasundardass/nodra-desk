package metadata

import (
	"context"
	"database/sql"
	"encoding/json"
	_ "embed"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	_ "modernc.org/sqlite"
)

//go:embed examples/SalesInvoice.json
var salesInvoiceExample []byte

func loadExampleDefinition() (Definition, error) {
	var definition Definition
	if err := json.Unmarshal(salesInvoiceExample, &definition); err != nil {
		return Definition{}, err
	}
	definition = Normalize(definition)
	if err := definition.Validate(); err != nil {
		return Definition{}, err
	}
	return definition, nil
}

func TestBundledSalesInvoiceDefinitionValidates(t *testing.T) {
	definition, err := loadExampleDefinition()
	if err != nil {
		t.Fatal(err)
	}
	if definition.Name != "SalesInvoice" || len(definition.Fields) != 24 {
		t.Fatalf("unexpected bundled definition: name=%q fields=%d", definition.Name, len(definition.Fields))
	}
	if definition.Workflow == nil || len(definition.Workflow.Transitions) != 3 {
		t.Fatalf("workflow metadata was not loaded: %#v", definition.Workflow)
	}
	for _, field := range definition.Fields {
		if field.FieldID == "" {
			t.Fatalf("field %q has no normalized stable ID", field.Fieldname)
		}
	}
}

func TestValidateRejectsInvalidWorkflowAndDuplicateFields(t *testing.T) {
	definition := Definition{Name: "Example", Module: "Test", Fields: []Field{
		{Fieldname: "state", Label: "State", Fieldtype: "Select", Options: []string{"Open"}},
		{Fieldname: "state", Label: "Duplicate", Fieldtype: "Data"},
	}, Workflow: &Workflow{StateField: "missing", States: []WorkflowState{{State: "Open", DocStatus: 0, IsInitial: true}}}}
	err := definition.Validate()
	if err == nil || !strings.Contains(err.Error(), "must be unique") || !strings.Contains(err.Error(), "workflow.state_field") {
		t.Fatalf("Validate() error = %v, want duplicate-field and invalid-workflow errors", err)
	}
}

func TestSnapshotReturnsIndependentDefinitions(t *testing.T) {
	definition, err := loadExampleDefinition()
	if err != nil {
		t.Fatal(err)
	}
	checksum, err := Checksum(definition)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := NewSnapshot([]VersionedDefinition{{Definition: definition, Version: 1, Checksum: checksum}})
	if err != nil {
		t.Fatal(err)
	}
	first, _ := snapshot.Get(definition.Name)
	first.Definition.Fields[0].Label = "Changed"
	selectOptions := first.Definition.Fields[8].Options.([]string)
	selectOptions[0] = "Changed"
	second, _ := snapshot.Get(definition.Name)
	if second.Definition.Fields[0].Label == "Changed" || second.Definition.Fields[8].Options.([]string)[0] == "Changed" {
		t.Fatal("mutating a returned definition changed the registry snapshot")
	}
}

func TestMigrationPlanIsPreviewOnly(t *testing.T) {
	definition, err := loadExampleDefinition()
	if err != nil {
		t.Fatal(err)
	}
	plan, err := Plan(nil, definition)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Executable || plan.FromVersion != 0 || plan.ToVersion != 1 || plan.Checksum == "" {
		t.Fatalf("unexpected migration plan header: %#v", plan)
	}
	if len(plan.Operations) != 1+len(definition.Fields) {
		t.Fatalf("operation count = %d, want %d", len(plan.Operations), 1+len(definition.Fields))
	}

	updated := Normalize(definition)

	// Test a field type conversion.
	updated.Fields[0].Fieldtype = "Date"

	// Test removing a different field.
	for i, field := range updated.Fields {
		if field.Fieldname == "remarks" {
			updated.Fields = append(updated.Fields[:i], updated.Fields[i+1:]...)
			break
		}
	}

	current := VersionedDefinition{
		Definition: definition,
		Version:    1,
	}

	plan, err = Plan(&current, updated)
	if err != nil {
		t.Fatal(err)
	}

	if !plan.Breaking || plan.Executable {
		t.Fatalf(
			"type conversion and removal should be breaking and non-executable: %#v",
			plan,
		)
	}
}

func TestDynamicLinkRequiresDocTypeController(t *testing.T) {
	valid := Definition{
		Name: "Payment", Module: "Accounts",
		Fields: []Field{
			{Fieldname: "party_type", Label: "Party Type", Fieldtype: "Link", Options: "DocType", Required: true},
			{Fieldname: "party", Label: "Party", Fieldtype: "DynamicLink", Options: "party_type", Required: true},
		},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid DynamicLink definition rejected: %v", err)
	}

	invalid := Definition{
		Name: "Payment", Module: "Accounts",
		Fields: []Field{
			{Fieldname: "party_type", Label: "Party Type", Fieldtype: "Select", Options: []string{"Customer", "Supplier"}},
			{Fieldname: "party", Label: "Party", Fieldtype: "DynamicLink", Options: "party_type"},
		},
	}
	if err := invalid.Validate(); err == nil || !strings.Contains(err.Error(), "controller field must be a Link field with options DocType") {
		t.Fatalf("invalid DynamicLink controller error = %v", err)
	}
}

func TestOptionsNormalizeFromJSON(t *testing.T) {
	var definition Definition
	if err := json.Unmarshal([]byte(`{"name":"Choice","module":"Test","fields":[{"fieldname":"kind","label":"Kind","fieldtype":"Select","options":["A","B"]}]}`), &definition); err != nil {
		t.Fatal(err)
	}
	definition = Normalize(definition)
	if err := definition.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestServicePlansAgainstPublishedRevision(t *testing.T) {
	ctx := context.Background()

	db, err := sql.Open(
		"sqlite",
		"file:metadata-test?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
	)
	if err != nil {
		t.Fatal(err)
	}

	client := ent.NewClient(
		ent.Driver(entsql.OpenDB(dialect.SQLite, db)),
	)
	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf("close Ent client: %v", err)
		}
	}()

	if err := client.Schema.Create(ctx); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(client)

	// NewService only loads published metadata; publish the fixture explicitly.
	example, err := loadExampleDefinition()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.EnsurePublished(ctx, example); err != nil {
		t.Fatal(err)
	}

	service, err := NewService(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}

	current, err := service.GetPublished("SalesInvoice")
	if err != nil {
		t.Fatal(err)
	}

	proposed := Normalize(current.Definition)
	proposed.Description = "updated metadata"

	plan, err := service.Plan(ctx, proposed)
	if err != nil {
		t.Fatal(err)
	}

	if plan.FromVersion != 1 || plan.ToVersion != 2 || plan.Executable {
		t.Fatalf("unexpected plan: %#v", plan)
	}
}


func TestValidateReservesChildOwnershipColumns(t *testing.T) {
	for _, fieldname := range []string{"parent_id", "parent_doctype", "parent_field", "idx"} {
		definition := Definition{
			Name: "ChildRow", Module: "Test", IsChild: true,
			Fields: []Field{{Fieldname: fieldname, Label: "Reserved", Fieldtype: "Data"}},
		}
		if err := definition.Validate(); err == nil || !strings.Contains(err.Error(), "reserved by the framework") {
			t.Errorf("fieldname %q should be reserved, got error %v", fieldname, err)
		}
	}
}


func TestMergeDefinitionsAddsApplicationFieldsToCoreDocType(t *testing.T) {
	base := Definition{
		Name: "User", Module: "Core", Description: "Core user",
		Fields: []Field{{Fieldname: "email", Label: "Email", Fieldtype: "Data", Required: true}},
	}
	extension := Definition{
		Name: "User", Module: "MyApp", Extended: true,
		Fields: []Field{{Fieldname: "employee_id", Label: "Employee ID", Fieldtype: "Data"}},
	}
	merged, err := MergeDefinitions(base, extension)
	if err != nil {
		t.Fatal(err)
	}
	if merged.Module != "Core" || merged.Description != "Core user" || merged.Extended {
		t.Fatalf("base DocType properties were not preserved: %#v", merged)
	}
	if len(merged.Fields) != 2 || merged.Fields[1].Fieldname != "employee_id" {
		t.Fatalf("extension field was not merged: %#v", merged.Fields)
	}
}

func TestMergeDefinitionsRejectsConflictsAndProtectedOverrides(t *testing.T) {
	base := Definition{Name: "User", Module: "Core", Fields: []Field{
		{Fieldname: "email", Label: "Email", Fieldtype: "Data"},
	}}
	tests := []struct {
		name string
		extension Definition
	}{
		{"missing extended flag", Definition{Name: "User", Module: "App", Fields: []Field{{Fieldname: "phone", Label: "Phone", Fieldtype: "Data"}}}},
		{"duplicate field", Definition{Name: "User", Module: "App", Extended: true, Fields: []Field{{Fieldname: "email", Label: "Email", Fieldtype: "Data"}}}},
		{"protected workflow override", Definition{Name: "User", Module: "App", Extended: true, Workflow: &Workflow{StateField: "state"}}},
		{"different doctype", Definition{Name: "Customer", Module: "App", Extended: true, Fields: []Field{{Fieldname: "phone", Label: "Phone", Fieldtype: "Data"}}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := MergeDefinitions(base, test.extension); err == nil {
				t.Fatal("expected extension conflict to be rejected")
			}
		})
	}
}

func TestSnapshotMergesBaseAndExtendedDefinitions(t *testing.T) {
	base := Definition{Name: "User", Module: "Core", Fields: []Field{{Fieldname: "email", Label: "Email", Fieldtype: "Data"}}}
	extension := Definition{Name: "User", Module: "App", Extended: true, Fields: []Field{{Fieldname: "employee_code", Label: "Employee Code", Fieldtype: "Data"}}}
	baseChecksum, _ := Checksum(base)
	extensionChecksum, _ := Checksum(extension)
	snapshot, err := NewSnapshot([]VersionedDefinition{
		{Definition: extension, Version: 1, Checksum: extensionChecksum},
		{Definition: base, Version: 3, Checksum: baseChecksum},
	})
	if err != nil {
		t.Fatal(err)
	}
	merged, ok := snapshot.Get("User")
	if !ok || len(merged.Definition.Fields) != 2 || merged.Definition.Fields[1].Fieldname != "employee_code" {
		t.Fatalf("snapshot did not publish merged User DocType: %#v", merged)
	}
	if merged.Version != 3 {
		t.Fatalf("base revision version changed: got %d, want 3", merged.Version)
	}
}

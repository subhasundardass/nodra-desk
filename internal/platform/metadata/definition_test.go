package metadata

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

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

type memoryCatalog struct {
	items map[string]VersionedDefinition
}

func (m *memoryCatalog) EnsurePublished(_ context.Context, def Definition) (VersionedDefinition, error) {
	if current, ok := m.items[def.Name]; ok {
		return current, nil
	}
	checksum, err := Checksum(def)
	if err != nil {
		return VersionedDefinition{}, err
	}
	item := VersionedDefinition{Definition: Normalize(def), Version: 1, Checksum: checksum}
	m.items[def.Name] = item
	return item, nil
}
func (m *memoryCatalog) ListPublished(context.Context) ([]VersionedDefinition, error) {
	out := make([]VersionedDefinition, 0, len(m.items))
	for _, item := range m.items {
		out = append(out, item)
	}
	return out, nil
}
func (m *memoryCatalog) GetPublished(_ context.Context, name string) (VersionedDefinition, error) {
	item, ok := m.items[name]
	if !ok {
		return VersionedDefinition{}, ErrNotFound
	}
	return item, nil
}

func TestServicePlansAgainstPublishedRevision(t *testing.T) {
	service, err := NewService(context.Background(), &memoryCatalog{items: map[string]VersionedDefinition{}})
	if err != nil {
		t.Fatal(err)
	}
	current, err := service.GetPublished("SalesInvoice")
	if err != nil {
		t.Fatal(err)
	}
	proposed := Normalize(current.Definition)
	proposed.Description = "updated metadata"
	plan, err := service.Plan(context.Background(), proposed)
	if err != nil {
		t.Fatal(err)
	}
	if plan.FromVersion != 1 || plan.ToVersion != 2 || plan.Executable {
		t.Fatalf("unexpected plan: %#v", plan)
	}
}

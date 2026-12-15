package metadata

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"database/sql"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	_ "modernc.org/sqlite"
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

	// Publishing is an explicit application action; NewService must not seed
	// the bundled example into a fresh application's metadata catalog.
	definition, err := loadExampleDefinition()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Publish(ctx, definition); err != nil {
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


func TestChecksumRemainsCompatibleWithPublishedDefinitionsWithoutTransitionIDs(t *testing.T) {
	definition, err := loadExampleDefinition()
	if err != nil {
		t.Fatal(err)
	}

	// Recreate the canonical JSON shape used before transition IDs were added.
	legacy := Normalize(definition)
	if legacy.Workflow != nil {
		for i := range legacy.Workflow.Transitions {
			legacy.Workflow.Transitions[i].ID = ""
		}
	}
	body, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	want := hex.EncodeToString(sum[:])

	got, err := Checksum(definition)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("Checksum() = %s, want legacy-compatible checksum %s", got, want)
	}
}

// loadExampleDefinition loads the bundled example as a test fixture only.
// It deliberately does not publish the definition to the metadata repository.
func loadExampleDefinition() (Definition, error) {
	body, err := os.ReadFile("examples/SalesInvoice.json")
	if err != nil {
		return Definition{}, err
	}

	var definition Definition
	if err := json.Unmarshal(body, &definition); err != nil {
		return Definition{}, err
	}

	return Normalize(definition), nil
}

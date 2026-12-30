package metadata

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	_ "modernc.org/sqlite"
)

func definitionWithTableField() Definition {
	return Definition{
		Name: "ParentExample",
		Module: "Testing",
		Fields: []Field{
			{Fieldname: "items", Label: "Items", Fieldtype: "Table", Options: "ChildExample"},
		},
	}
}

func snapshotTestDefinition() Definition {
	fields := make([]Field, 9)
	for i := 0; i < 8; i++ {
		fields[i] = Field{
			Fieldname: "field_" + string(rune('0'+i)),
			Label: "Field",
			Fieldtype: "Data",
		}
	}
	fields[8] = Field{
		Fieldname: "choice",
		Label: "Choice",
		Fieldtype: "Select",
		Options: []string{"One", "Two"},
	}
	return Definition{Name: "SnapshotExample", Module: "Testing", Fields: fields}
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
	definition := snapshotTestDefinition()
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
	tableDefinition := definitionWithTableField()
	if _, err := Plan(nil, tableDefinition); err == nil || !strings.Contains(err.Error(), "physical child-row persistence is not implemented") {
		t.Fatalf("Plan() error = %v, want explicit child-row storage rejection", err)
	}

	definition := Definition{
		Name: "MigrationExample", Module: "Testing",
		Fields: []Field{
			{Fieldname: "title", Label: "Title", Fieldtype: "Data"},
			{Fieldname: "remarks", Label: "Remarks", Fieldtype: "Data"},
		},
	}
	plan, err := Plan(nil, definition)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Executable || plan.FromVersion != 0 || plan.ToVersion != 1 || plan.Checksum == "" {
		t.Fatalf("unexpected migration plan header: %#v", plan)
	}

	updated := Normalize(definition)
	updated.Fields[0].Fieldtype = "Date"
	updated.Fields = updated.Fields[:1]
	current := VersionedDefinition{Definition: definition, Version: 1}
	plan, err = Plan(&current, updated)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Breaking || plan.Executable {
		t.Fatalf("type conversion and removal should be breaking and non-executable: %#v", plan)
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

	if err := database.MigrateFramework(ctx, db, "sqlite"); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewRepository(db, "sqlite")

	if _, err := repo.EnsurePublished(ctx, definitionWithTableField()); err != nil {
		t.Fatalf("publish test definition: %v", err)
	}

	service, err := NewService(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}

	current, err := service.GetPublished("ParentExample")
	if err != nil {
		t.Fatal(err)
	}

	proposed := Normalize(current.Definition)
	proposed.Description = "updated metadata"

	if _, err := service.Plan(ctx, proposed); err == nil || !strings.Contains(err.Error(), "physical child-row persistence is not implemented") {
		t.Fatalf("service.Plan() error = %v, want explicit rejection of existing child-table storage", err)
	}
}

func TestFieldnameIsPermanentIdentityForMigrations(t *testing.T) {
	current := &VersionedDefinition{
		Version: 1,
		Definition: Definition{
			Name: "Customer", Module: "CRM",
			Fields: []Field{{Fieldname: "customer_name", Label: "Customer Name", Fieldtype: "Data"}},
		},
	}
	proposed := Definition{
		Name: "Customer", Module: "CRM",
		Fields: []Field{{Fieldname: "display_name", Label: "Display Name", Fieldtype: "Data"}},
	}
	plan, err := Plan(current, proposed)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Breaking {
		t.Fatal("renaming a fieldname must be treated as a breaking change")
	}
	var added, removed bool
	for _, operation := range plan.Operations {
		if operation.Kind == "add_column" && operation.Fieldname == "display_name" {
			added = true
		}
		if operation.Kind == "remove_field" && operation.Fieldname == "customer_name" {
			removed = true
		}
	}
	if !added || !removed {
		t.Fatalf("rename should be represented as add + remove, got %#v", plan.Operations)
	}
}

// TestNormalizeTrimsWorkflowRoles verifies workflow role identifiers are canonicalized.
func TestNormalizeTrimsWorkflowRoles(t *testing.T) {
	definition := Definition{
		Name: "RoleNormalization", Module: "Testing",
		Fields: []Field{{Fieldname: "state", Label: "State", Fieldtype: "Select", Options: []string{"Open"}}},
		Workflow: &Workflow{StateField: "state", States: []WorkflowState{{State: "Open", DocStatus: 0, IsInitial: true}}, Transitions: []WorkflowTransition{{From: "Open", Action: "reopen", To: "Open", Roles: []string{" Administrator "}}}},
	}
	normalized := Normalize(definition)
	if normalized.Workflow.Transitions[0].Roles[0] != "Administrator" { t.Fatalf("workflow role = %q, want Administrator", normalized.Workflow.Transitions[0].Roles[0]) }
	if err := normalized.Validate(); err != nil { t.Fatalf("normalized definition should validate: %v", err) }
}

func TestFieldVisibilityMetadataValidates(t *testing.T) {
	definition := Definition{
		Name:   "ConditionalFields",
		Module: "Testing",
		Fields: []Field{
			{Fieldname: "has_details", Label: "Has details", Fieldtype: "Check"},
			{Fieldname: "details", Label: "Details", Fieldtype: "Data", DependsOn: "has_details", DependsOnValue: "true"},
			{Fieldname: "internal_note", Label: "Internal note", Fieldtype: "Data", Hidden: true},
		},
	}
	if err := definition.Validate(); err != nil {
		t.Fatalf("conditional field definition should validate: %v", err)
	}

	definition.Fields[1].DependsOn = "missing"
	if err := definition.Validate(); err == nil || !strings.Contains(err.Error(), "depends_on") {
		t.Fatalf("Validate() error = %v, want invalid depends_on reference", err)
	}
}

func TestNamingSeriesRequiresSinglePlaceholderGroup(t *testing.T) {
	base := Definition{
		Name: "SeriesExample", Module: "Testing",
		NamingRule: "series", NamingSeries: "INVYY#####",
		Fields: []Field{{Fieldname: "title", Label: "Title", Fieldtype: "Data"}},
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("valid series pattern rejected: %v", err)
	}
	base.NamingSeries = "INV-##-##"
	if err := base.Validate(); err == nil || !strings.Contains(err.Error(), "naming_series") {
		t.Fatalf("invalid series pattern error = %v, want naming_series validation error", err)
	}
}

func TestFieldNamingMetadataValidates(t *testing.T) {
	base := Definition{
		Name: "Customer", Module: "CRM",
		NamingRule: "field", NamingField: "customer_code",
		Fields: []Field{
			{Fieldname: "customer_code", Label: "Customer Code", Fieldtype: "Data"},
			{Fieldname: "customer_name", Label: "Customer Name", Fieldtype: "Data"},
		},
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("valid field naming definition rejected: %v", err)
	}
	base.NamingField = "missing"
	if err := base.Validate(); err == nil || !strings.Contains(err.Error(), "naming_field") {
		t.Fatalf("missing naming field error = %v, want naming_field validation error", err)
	}
	base.NamingField = "customer_name"
	base.Fields[1].Fieldtype = "Table"
	if err := base.Validate(); err == nil || !strings.Contains(err.Error(), "naming_field") {
		t.Fatalf("unsupported naming field type error = %v, want naming_field validation error", err)
	}
	base.NamingField = ""
	if err := base.Validate(); err == nil || !strings.Contains(err.Error(), "naming_field") {
		t.Fatalf("empty naming field error = %v, want naming_field validation error", err)
	}
}

func TestHashNamingMetadataValidates(t *testing.T) {
	definition := Definition{
		Name: "Event", Module: "Operations", NamingRule: "hash",
		Fields: []Field{{Fieldname: "title", Label: "Title", Fieldtype: "Data"}},
	}
	if err := definition.Validate(); err != nil {
		t.Fatalf("hash naming definition rejected: %v", err)
	}
}

func TestUniqueFieldMetadataValidatesAndRoundTrips(t *testing.T) {
	var definition Definition
	body := []byte("{\"name\":\"Company\",\"module\":\"Base\",\"fields\":[{\"fieldname\":\"gstin\",\"label\":\"GSTIN\",\"fieldtype\":\"Data\",\"reqd\":true,\"unique\":true}]}")
	if err := json.Unmarshal(body, &definition); err != nil {
		t.Fatal(err)
	}
	if err := definition.Validate(); err != nil {
		t.Fatalf("unique scalar field should validate: %v", err)
	}
	encoded, err := json.Marshal(definition)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Definition
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Fields) != 1 || !decoded.Fields[0].Unique {
		t.Fatal("unique metadata was not preserved through JSON round-trip")
	}

	definition.Fields[0].Fieldtype = "Table"
	definition.Fields[0].Options = "CompanyItem"
	if err := definition.Validate(); err == nil || !strings.Contains(err.Error(), ".unique") {
		t.Fatalf("unique Table field error = %v, want unique field type validation", err)
	}
}

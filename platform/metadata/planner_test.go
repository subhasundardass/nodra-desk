package metadata

import (
	"strings"
	"testing"
)

func plannerDefinition() Definition {
	return Definition{
		Name:   "PlannerRecord",
		Module: "Testing",
		Fields: []Field{{Fieldname: "title", Label: "Title", Fieldtype: "Data"}},
	}
}

func TestPlanNewGenericDocTypeDoesNotCreatePhysicalTable(t *testing.T) {
	definition := plannerDefinition()
	definition.IsSingle = true

	plan, err := Plan(nil, definition)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Operations) != 1 || plan.Operations[0].Kind != "create_generic_storage" {
		t.Fatalf("operations = %#v, want create_generic_storage only", plan.Operations)
	}
}

func TestPlanNewChildTableDocTypeUsesGenericStorage(t *testing.T) {
	definition := plannerDefinition()
	definition.Fields = append(definition.Fields, Field{
		Fieldname: "items", Label: "Items", Fieldtype: "Table", Options: "PlannerItem",
	})

	plan, err := Plan(nil, definition)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Operations) != 1 || plan.Operations[0].Kind != "create_generic_storage" {
		t.Fatalf("operations = %#v, want create_generic_storage only", plan.Operations)
	}
}

func TestPlanStorageModeChangeRequiresExplicitMigration(t *testing.T) {
	physical := plannerDefinition()
	generic := plannerDefinition()
	generic.IsSingle = true

	cases := []struct {
		name     string
		from     Definition
		to       Definition
		wantFrom string
		wantTo   string
	}{
		{name: "physical to generic", from: physical, to: generic, wantFrom: "physical", wantTo: "generic"},
		{name: "generic to physical", from: generic, to: physical, wantFrom: "generic", wantTo: "physical"},
		{name: "physical to virtual", from: physical, to: func() Definition { d := plannerDefinition(); d.IsVirtual = true; return d }(), wantFrom: "physical", wantTo: "virtual"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			current := VersionedDefinition{Definition: tc.from, Version: 2}
			plan, err := Plan(&current, tc.to)
			if err != nil {
				t.Fatal(err)
			}
			if !plan.Breaking {
				t.Fatal("storage mode change must be marked breaking")
			}
			if len(plan.Operations) != 1 || plan.Operations[0].Kind != "change_storage_mode" {
				t.Fatalf("operations = %#v, want change_storage_mode only", plan.Operations)
			}
			if reason := plan.Operations[0].Reason; !strings.Contains(reason, tc.wantFrom+" to "+tc.wantTo) {
				t.Fatalf("reason = %q, want storage mode transition", reason)
			}
		})
	}
}

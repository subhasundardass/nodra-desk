package metadata

import (
	"fmt"
	"sort"
)

type MigrationPlan struct {
	DocType     string               `json:"doctype"`
	FromVersion int                  `json:"from_version"`
	ToVersion   int                  `json:"to_version"`
	Checksum    string               `json:"checksum"`
	Breaking    bool                 `json:"breaking"`
	Executable  bool                 `json:"executable"`
	Operations  []MigrationOperation `json:"operations"`
}

type MigrationOperation struct {
	Kind        string `json:"kind"`
	FieldID     string `json:"field_id,omitempty"`
	Fieldname   string `json:"fieldname,omitempty"`
	StorageType string `json:"storage_type,omitempty"`
	Target      string `json:"target,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// Plan compares definitions and returns an advisory plan. Phase 1 never applies DDL.
func Plan(current *VersionedDefinition, proposed Definition) (MigrationPlan, error) {
	proposed = Normalize(proposed)
	if err := proposed.Validate(); err != nil {
		return MigrationPlan{}, err
	}
	checksum, err := Checksum(proposed)
	if err != nil {
		return MigrationPlan{}, err
	}
	plan := MigrationPlan{DocType: proposed.Name, ToVersion: 1, Checksum: checksum, Executable: false, Operations: []MigrationOperation{}}
	if current == nil {
		if proposed.IsVirtual {
			plan.Operations = append(plan.Operations, MigrationOperation{Kind: "register_virtual_doctype"})
		} else {
			plan.Operations = append(plan.Operations, MigrationOperation{Kind: "create_doctype_table"})
			for _, field := range proposed.Fields {
				if field.Fieldtype == "Table" {
					plan.Operations = append(plan.Operations, MigrationOperation{Kind: "create_child_storage", FieldID: field.FieldID, Fieldname: field.Fieldname, Target: field.Options.(string), Reason: "child storage requires the target DocType definition"})
					continue
				}
				plan.Operations = append(plan.Operations, MigrationOperation{Kind: "add_column", FieldID: field.FieldID, Fieldname: field.Fieldname, StorageType: storageType(field.Fieldtype)})
			}
		}
	} else {
		if current.Definition.Name != proposed.Name {
			return MigrationPlan{}, fmt.Errorf("cannot plan a change from DocType %q to %q", current.Definition.Name, proposed.Name)
		}
		plan.FromVersion = current.Version
		plan.ToVersion = current.Version + 1
		oldFields := make(map[string]Field, len(current.Definition.Fields))
		newFields := make(map[string]Field, len(proposed.Fields))
		for _, field := range current.Definition.Fields {
			oldFields[field.FieldID] = field
		}
		for _, field := range proposed.Fields {
			newFields[field.FieldID] = field
			old, exists := oldFields[field.FieldID]
			if !exists {
				operation := MigrationOperation{Kind: "add_column", FieldID: field.FieldID, Fieldname: field.Fieldname, StorageType: storageType(field.Fieldtype)}
				if field.Fieldtype == "Table" {
					operation = MigrationOperation{Kind: "create_child_storage", FieldID: field.FieldID, Fieldname: field.Fieldname, Target: field.Options.(string), Reason: "child storage requires the target DocType definition"}
				}
				if field.Required && field.Default == nil {
					plan.Breaking = true
					operation.Reason = "required fields need a default or explicit backfill for existing records"
				}
				plan.Operations = append(plan.Operations, operation)
				continue
			}
			if old.Fieldtype != field.Fieldtype {
				plan.Breaking = true
				plan.Operations = append(plan.Operations, MigrationOperation{Kind: "convert_column", FieldID: field.FieldID, Fieldname: field.Fieldname, StorageType: storageType(field.Fieldtype), Reason: "type changes require an explicit conversion and backfill"})
			} else if old.Fieldname != field.Fieldname {
				plan.Operations = append(plan.Operations, MigrationOperation{Kind: "rename_api_field", FieldID: field.FieldID, Fieldname: field.Fieldname, Reason: "physical storage remains keyed by field_id"})
			}
		}
		for id, field := range oldFields {
			if _, exists := newFields[id]; !exists {
				plan.Breaking = true
				plan.Operations = append(plan.Operations, MigrationOperation{Kind: "remove_field", FieldID: id, Fieldname: field.Fieldname, Reason: "data removal is destructive and is never applied in phase 1"})
			}
		}
	}
	if len(plan.Operations) == 0 {
		plan.Operations = append(plan.Operations, MigrationOperation{Kind: "metadata_only_change"})
	}
	sort.SliceStable(plan.Operations, func(i, j int) bool {
		if plan.Operations[i].Kind != plan.Operations[j].Kind {
			return plan.Operations[i].Kind < plan.Operations[j].Kind
		}
		return plan.Operations[i].FieldID < plan.Operations[j].FieldID
	})
	return plan, nil
}

func storageType(fieldType string) string {
	switch fieldType {
	case "Int":
		return "integer"
	case "Float":
		return "real"
	case "Currency":
		return "decimal"
	case "Check":
		return "boolean"
	case "Date":
		return "date"
	case "Datetime":
		return "timestamp"
	case "JSON":
		return "json"
	default:
		return "text"
	}
}

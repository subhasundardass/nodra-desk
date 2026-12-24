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
	Fieldname   string `json:"fieldname,omitempty"`
	StorageType string `json:"storage_type,omitempty"`
	Target      string `json:"target,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// Plan compares DocType definitions by fieldname. Fieldname is the permanent
// identity of a field; renaming it is therefore an add + remove migration.
func Plan(current *VersionedDefinition, proposed Definition) (MigrationPlan, error) {
	proposed = Normalize(proposed)
	if err := proposed.Validate(); err != nil {
		return MigrationPlan{}, err
	}
	if hasTableField(proposed) {
		return MigrationPlan{}, fmt.Errorf("DocType %q contains a Table field; physical child-row persistence is not implemented", proposed.Name)
	}
	if current != nil && hasTableField(current.Definition) {
		return MigrationPlan{}, fmt.Errorf("existing DocType %q contains a Table field; migrate its child data explicitly before planning physical storage", current.Definition.Name)
	}
	checksum, err := Checksum(proposed)
	if err != nil {
		return MigrationPlan{}, err
	}
	plan := MigrationPlan{
		DocType: proposed.Name, ToVersion: 1, Checksum: checksum,
		Executable: false, Operations: []MigrationOperation{},
	}
	if current == nil {
		switch storageMode(proposed) {
		case "virtual":
			plan.Operations = append(plan.Operations, MigrationOperation{Kind: "register_virtual_doctype"})
		default:
			plan.Operations = append(plan.Operations, MigrationOperation{Kind: "create_doctype_table"})
			for _, field := range proposed.Fields {
				plan.Operations = append(plan.Operations, MigrationOperation{
					Kind: "add_column", Fieldname: field.Fieldname,
					StorageType: storageType(field.Fieldtype),
				})
			}
		}
	} else {
		if current.Definition.Name != proposed.Name {
			return MigrationPlan{}, fmt.Errorf("cannot plan a change from DocType %q to %q", current.Definition.Name, proposed.Name)
		}
		plan.FromVersion = current.Version
		plan.ToVersion = current.Version + 1
		if oldMode, newMode := storageMode(current.Definition), storageMode(proposed); oldMode != newMode {
			plan.Breaking = true
			plan.Operations = append(plan.Operations, MigrationOperation{
				Kind:   "change_storage_mode",
				Reason: fmt.Sprintf("changing storage mode from %s to %s requires an explicit data migration; no automatic migration is performed", oldMode, newMode),
			})
		} else {
			oldFields := make(map[string]Field, len(current.Definition.Fields))
			newFields := make(map[string]Field, len(proposed.Fields))
			for _, field := range current.Definition.Fields {
				oldFields[field.Fieldname] = field
			}
			for _, field := range proposed.Fields {
				newFields[field.Fieldname] = field
				old, exists := oldFields[field.Fieldname]
				if !exists {
					operation := MigrationOperation{
						Kind: "add_column", Fieldname: field.Fieldname,
						StorageType: storageType(field.Fieldtype),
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
					plan.Operations = append(plan.Operations, MigrationOperation{
						Kind: "convert_column", Fieldname: field.Fieldname,
						StorageType: storageType(field.Fieldtype),
						Reason:      "type changes require an explicit conversion and backfill",
					})
				}
			}
			for fieldname, field := range oldFields {
				if _, exists := newFields[fieldname]; exists {
					continue
				}
				plan.Breaking = true
				plan.Operations = append(plan.Operations, MigrationOperation{
					Kind: "remove_field", Fieldname: field.Fieldname,
					Reason: "fieldname is the permanent identity; removing or renaming a field is destructive and is never applied automatically",
				})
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
		return plan.Operations[i].Fieldname < plan.Operations[j].Fieldname
	})
	return plan, nil
}

func storageType(fieldType string) string {
	if info, ok := LookupFieldType(fieldType); ok {
		return info.StorageType
	}
	return "text"
}

// storageMode describes the only supported DocType storage modes.
func storageMode(definition Definition) string {
	if definition.IsVirtual {
		return "virtual"
	}
	return "physical"
}

func hasTableField(definition Definition) bool {
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			return true
		}
	}
	return false
}

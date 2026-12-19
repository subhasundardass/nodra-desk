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
		case "generic":
			plan.Operations = append(plan.Operations, MigrationOperation{Kind: "create_generic_storage"})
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
					if field.Fieldtype == "Table" {
						operation = MigrationOperation{
							Kind: "create_child_storage", Fieldname: field.Fieldname,
							Target: field.Options.(string),
							Reason: "child storage requires the target DocType definition",
						}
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

// storageMode mirrors the document storage resolver without introducing a
// dependency from metadata onto the documents package.
func storageMode(definition Definition) string {
	if definition.IsVirtual {
		return "virtual"
	}
	if definition.IsSingle {
		return "generic"
	}
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			return "generic"
		}
	}
	return "physical"
}

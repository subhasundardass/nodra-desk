package metadata

import (
	"fmt"
)

// MergeDefinitions applies an application extension to its Core DocType.
// Extensions may add fields only; the base definition remains authoritative
// for naming, lifecycle, workflow, permissions, and all other DocType settings.
func MergeDefinitions(base, extension Definition) (Definition, error) {
	base = Normalize(base)
	extension = Normalize(extension)

	if err := base.Validate(); err != nil {
		return Definition{}, fmt.Errorf("invalid base DocType %q: %w", base.Name, err)
	}
	if err := extension.Validate(); err != nil {
		return Definition{}, fmt.Errorf("invalid extension DocType %q: %w", extension.Name, err)
	}
	if base.Extended {
		return Definition{}, fmt.Errorf("base DocType %q cannot itself be an extension", base.Name)
	}
	if !extension.Extended {
		return Definition{}, fmt.Errorf("DocType %q must set extended: true", extension.Name)
	}
	if base.Name != extension.Name {
		return Definition{}, fmt.Errorf("extension DocType %q does not match base DocType %q", extension.Name, base.Name)
	}
	if extension.Module == base.Module {
		return Definition{}, fmt.Errorf("extension DocType %q must belong to a different application module", extension.Name)
	}
	if extension.Description != "" || extension.NamingRule != "" || extension.NamingSeries != "" ||
		extension.IsSubmittable || extension.IsChild || extension.IsSingle || extension.IsTree ||
		extension.IsVirtual || extension.TitleField != "" || len(extension.SearchFields) != 0 ||
		extension.Workflow != nil || len(extension.Permissions) != 0 {
		return Definition{}, fmt.Errorf("extension DocType %q may define only name, module, extended, and fields", extension.Name)
	}

	names := make(map[string]struct{}, len(base.Fields)+len(extension.Fields))
	ids := make(map[string]struct{}, len(base.Fields)+len(extension.Fields))
	for _, field := range base.Fields {
		names[field.Fieldname] = struct{}{}
		ids[field.FieldID] = struct{}{}
	}
	for _, field := range extension.Fields {
		if _, exists := names[field.Fieldname]; exists {
			return Definition{}, fmt.Errorf("extension DocType %q duplicates fieldname %q", extension.Name, field.Fieldname)
		}
		if _, exists := ids[field.FieldID]; exists {
			return Definition{}, fmt.Errorf("extension DocType %q duplicates field_id %q", extension.Name, field.FieldID)
		}
		names[field.Fieldname] = struct{}{}
		ids[field.FieldID] = struct{}{}
	}

	merged := Normalize(base)
	merged.Fields = append(merged.Fields, extension.Fields...)
	merged.Extended = false
	if err := merged.Validate(); err != nil {
		return Definition{}, fmt.Errorf("merged DocType %q is invalid: %w", merged.Name, err)
	}
	return merged, nil
}

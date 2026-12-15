package metadata

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	namePattern         = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,62}$`)
	fieldNamePattern    = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)
	fieldIDPattern      = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)
	namingSeriesPattern = regexp.MustCompile(`^[A-Za-z0-9#_-]+$`)
	transitionIDPattern = regexp.MustCompile(`^tr_[a-f0-9]{16}$`)
)

// Definition is the versionable metadata contract for a DocType.
type Definition struct {
	Name          string       `json:"name"`
	Module        string       `json:"module"`
	Description   string       `json:"description,omitempty"`
	NamingRule    string       `json:"naming_rule,omitempty"`
	NamingSeries  string       `json:"naming_series,omitempty"`
	IsSubmittable bool         `json:"is_submittable,omitempty"`
	IsChild       bool         `json:"is_child,omitempty"`
	IsSingle      bool         `json:"is_single,omitempty"`
	IsTree        bool         `json:"is_tree,omitempty"`
	IsVirtual     bool         `json:"is_virtual,omitempty"`
	TitleField    string       `json:"title_field,omitempty"`
	SearchFields  []string     `json:"search_fields,omitempty"`
	Fields        []Field      `json:"fields"`
	Workflow      *Workflow    `json:"workflow,omitempty"`
	Permissions   []Permission `json:"permissions,omitempty"`
}

// Field describes a DocType field.
type Field struct {
	FieldID          string `json:"field_id,omitempty"`
	Fieldname        string `json:"fieldname"`
	Label            string `json:"label"`
	Fieldtype        string `json:"fieldtype"`
	Options          any    `json:"options,omitempty"`
	Required         bool   `json:"reqd,omitempty"`
	ReadOnly         bool   `json:"read_only,omitempty"`
	InListView       bool   `json:"in_list_view,omitempty"`
	InStandardFilter bool   `json:"in_standard_filter,omitempty"`
	Precision        *int   `json:"precision,omitempty"`
	Default          any    `json:"default,omitempty"`
}

// Workflow defines the allowed document state transitions.
type Workflow struct {
	StateField  string               `json:"state_field"`
	States      []WorkflowState      `json:"states"`
	Transitions []WorkflowTransition `json:"transitions"`
}

// WorkflowState defines a document workflow state.
type WorkflowState struct {
	State     string `json:"state"`
	DocStatus int    `json:"doc_status"`
	IsInitial bool   `json:"is_initial,omitempty"`
	IsFinal   bool   `json:"is_final,omitempty"`
	Color     string `json:"color,omitempty"`
}

// WorkflowTransition defines an allowed state transition. Authorization is stored separately.
type WorkflowTransition struct {
	ID     string   `json:"id,omitempty"`
	From   string   `json:"from"`
	Action string   `json:"action"`
	To     string   `json:"to"`
	Roles  []string `json:"roles,omitempty"` // Deprecated: ignored by runtime authorization.
}

// Permission is retained only for legacy metadata compatibility. New grants belong in RolePermission records.
type Permission struct {
	Role   string `json:"role"`
	Read   bool   `json:"read,omitempty"`
	Write  bool   `json:"write,omitempty"`
	Create bool   `json:"create,omitempty"`
	Delete bool   `json:"delete,omitempty"`
	Submit bool   `json:"submit,omitempty"`
	Cancel bool   `json:"cancel,omitempty"`
}

// VersionedDefinition is an immutable published snapshot.
type VersionedDefinition struct {
	Definition Definition `json:"definition"`
	Version    int        `json:"version"`
	Checksum   string     `json:"checksum"`
}

// Normalize fills stable field identifiers and copies mutable values.
func Normalize(def Definition) Definition {
	def.Fields = append([]Field(nil), def.Fields...)

	for i := range def.Fields {
		field := &def.Fields[i]

		if field.FieldID == "" {
			sum := sha256.Sum256([]byte(def.Name + ":" + field.Fieldname))
			field.FieldID = "fld_" + hex.EncodeToString(sum[:6])
		}

		switch options := field.Options.(type) {
		case []any:
			values := make([]string, 0, len(options))
			for _, value := range options {
				if option, ok := value.(string); ok {
					values = append(values, strings.TrimSpace(option))
				}
			}
			field.Options = values

		case []string:
			values := make([]string, len(options))
			for i, value := range options {
				values[i] = strings.TrimSpace(value)
			}
			field.Options = values

		case string:
			field.Options = strings.TrimSpace(options)
		}

		field.Default = cloneJSONValue(field.Default)
	}

	def.SearchFields = append([]string(nil), def.SearchFields...)
	def.Permissions = append([]Permission(nil), def.Permissions...)

	if def.Workflow != nil {
		workflow := *def.Workflow
		workflow.States = append([]WorkflowState(nil), def.Workflow.States...)
		workflow.Transitions = append([]WorkflowTransition(nil), def.Workflow.Transitions...)

		for i := range workflow.Transitions {
			workflow.Transitions[i].From = strings.TrimSpace(workflow.Transitions[i].From)
			workflow.Transitions[i].Action = strings.TrimSpace(workflow.Transitions[i].Action)
			workflow.Transitions[i].To = strings.TrimSpace(workflow.Transitions[i].To)
			if workflow.Transitions[i].ID == "" {
				sum := sha256.Sum256([]byte(def.Name + "\x00" + workflow.Transitions[i].From + "\x00" + workflow.Transitions[i].Action + "\x00" + workflow.Transitions[i].To))
				workflow.Transitions[i].ID = "tr_" + hex.EncodeToString(sum[:8])
			}
			workflow.Transitions[i].Roles = append(
				[]string(nil),
				workflow.Transitions[i].Roles...,
			)
		}

		def.Workflow = &workflow
	}

	return def
}

// cloneJSONValue returns an independent copy of a JSON-compatible value.
func cloneJSONValue(value any) any {
	if value == nil {
		return nil
	}

	body, err := json.Marshal(value)
	if err != nil {
		return value
	}

	var result any
	if err := json.Unmarshal(body, &result); err != nil {
		return value
	}

	return result
}

// Checksum returns the SHA-256 checksum of a normalized definition.
func Checksum(def Definition) (string, error) {
	def = Normalize(def)

	// Transition IDs are deterministic derived metadata. They were added after
	// published DocType revisions already existed, so including them in the
	// checksum would invalidate every pre-ID published revision on startup.
	// Keep them in the stored definition and runtime, but exclude them from the
	// checksum's canonical representation for backward compatibility.
	if def.Workflow != nil {
		workflow := *def.Workflow
		workflow.Transitions = append([]WorkflowTransition(nil), workflow.Transitions...)
		for i := range workflow.Transitions {
			workflow.Transitions[i].ID = ""
		}
		def.Workflow = &workflow
	}

	body, err := json.Marshal(def)
	if err != nil {
		return "", fmt.Errorf("encode doctype definition: %w", err)
	}

	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

// Validate checks the structural and Phase 1 metadata requirements.
func (d Definition) Validate() error {
	d = Normalize(d)

	var problems []string
	add := func(path, message string) {
		problems = append(problems, path+": "+message)
	}

	if !namePattern.MatchString(d.Name) {
		add("name", "must start with a letter and contain only letters, numbers, or underscores (maximum 63 characters)")
	}

	if strings.TrimSpace(d.Module) == "" {
		add("module", "is required")
	}

	if d.IsChild && d.IsSingle {
		add("is_single", "a child DocType cannot be single")
	}

	if d.NamingRule != "" && d.NamingRule != "series" &&
		d.NamingRule != "field" && d.NamingRule != "hash" {
		add("naming_rule", "must be series, field, or hash")
	}

	if d.NamingRule == "series" &&
		(d.NamingSeries == "" || !strings.Contains(d.NamingSeries, "#")) {
		add("naming_series", "a series naming rule requires a pattern containing #")
	}

	if d.NamingSeries != "" && !namingSeriesPattern.MatchString(d.NamingSeries) {
		add("naming_series", "may contain only letters, numbers, #, underscore, and hyphen")
	}

	fieldNames := map[string]bool{"name": true}
	fieldIDs := make(map[string]bool)
	fieldTypes := make(map[string]string)

	allowed := map[string]bool{
		"Data": true, "SmallText": true, "Text": true,
		"Link": true, "Date": true, "Select": true,
		"Table": true, "Int": true, "Float": true,
		"Currency": true, "Check": true, "Datetime": true,
		"JSON": true,
	}

	reserved := map[string]bool{
		"id": true, "owner": true, "created_at": true,
		"updated_at": true, "revision": true, "docstatus": true,
	}

	for i, field := range d.Fields {
		path := fmt.Sprintf("fields[%d]", i)

		if !fieldNamePattern.MatchString(field.Fieldname) {
			add(path+".fieldname", "must be lower snake_case and start with a letter")
		}

		if reserved[field.Fieldname] {
			add(path+".fieldname", "is reserved by the framework")
		}

		if fieldNames[field.Fieldname] {
			add(path+".fieldname", "must be unique")
		}
		fieldNames[field.Fieldname] = true

		if !fieldIDPattern.MatchString(field.FieldID) {
			add(path+".field_id", "must be a stable lower snake_case identifier")
		}

		if fieldIDs[field.FieldID] {
			add(path+".field_id", "must be unique")
		}
		fieldIDs[field.FieldID] = true

		if strings.TrimSpace(field.Label) == "" {
			add(path+".label", "is required")
		}

		if !allowed[field.Fieldtype] {
			add(path+".fieldtype", "is not supported in phase 1")
		}

		fieldTypes[field.Fieldname] = field.Fieldtype

		switch field.Fieldtype {
		case "Link", "Table":
			option, ok := field.Options.(string)
			if !ok || !namePattern.MatchString(option) {
				add(path+".options", "must name a valid target DocType")
			}

		case "Select":
			options, ok := field.Options.([]string)
			if !ok || len(options) == 0 {
				add(path+".options", "must be a non-empty list of choices")
			} else if hasDuplicates(options) {
				add(path+".options", "choices must be unique")
			}
		}

		if field.Precision != nil &&
			(field.Fieldtype != "Float" && field.Fieldtype != "Currency" ||
				*field.Precision < 0 || *field.Precision > 12) {
			add(path+".precision", "is supported only for Float or Currency and must be between 0 and 12")
		}
	}

	if d.TitleField != "" && !fieldNames[d.TitleField] {
		add("title_field", "must refer to a declared field or the built-in name field")
	}

	for i, name := range d.SearchFields {
		if !fieldNames[name] {
			add(fmt.Sprintf("search_fields[%d]", i), "must refer to a declared field or the built-in name field")
		}
	}

	if d.Workflow != nil {
		workflow := d.Workflow

		if fieldTypes[workflow.StateField] != "Select" {
			add("workflow.state_field", "must refer to a Select field")
		}

		states := make(map[string]bool)
		statuses := make(map[int]bool)
		initialCount := 0

		for i, state := range workflow.States {
			if strings.TrimSpace(state.State) == "" || states[state.State] {
				add(fmt.Sprintf("workflow.states[%d].state", i), "must be non-empty and unique")
			}
			states[state.State] = true

			if state.DocStatus < 0 || state.DocStatus > 99 || statuses[state.DocStatus] {
				add(fmt.Sprintf("workflow.states[%d].doc_status", i), "must be a unique value from 0 to 99")
			}
			statuses[state.DocStatus] = true

			if state.IsInitial {
				initialCount++
			}
		}

		if len(workflow.States) == 0 || initialCount != 1 {
			add("workflow.states", "must define states with exactly one initial state")
		}

		transitionIDs := make(map[string]bool)
		transitionRoutes := make(map[string]bool)
		for i, transition := range workflow.Transitions {
			path := fmt.Sprintf("workflow.transitions[%d]", i)

			if !states[transition.From] || !states[transition.To] {
				add(path, "from and to must reference declared states")
			}

			if strings.TrimSpace(transition.Action) == "" {
				add(path+".action", "is required")
			}
			if !transitionIDPattern.MatchString(transition.ID) || transitionIDs[transition.ID] {
				add(path+".id", "must be a unique generated transition identifier")
			}
			transitionIDs[transition.ID] = true
			routeKey := transition.From + "\x00" + transition.Action
			if transitionRoutes[routeKey] { add(path, "from/action combination must be unique") }
			transitionRoutes[routeKey] = true

		}
	}

	roles := make(map[string]bool)

	for i, permission := range d.Permissions {
		if strings.TrimSpace(permission.Role) == "" {
			add(fmt.Sprintf("permissions[%d].role", i), "is required")
		}

		if roles[permission.Role] {
			add(fmt.Sprintf("permissions[%d].role", i), "must be unique")
		}
		roles[permission.Role] = true
	}

	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("invalid DocType definition: %s", strings.Join(problems, "; "))
	}

	return nil
}

// hasDuplicates reports whether a string slice contains duplicate values.
func hasDuplicates(values []string) bool {
	seen := make(map[string]bool, len(values))

	for _, value := range values {
		if seen[value] {
			return true
		}
		seen[value] = true
	}

	return false
}

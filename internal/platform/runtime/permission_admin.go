package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/permissions"
)

func (r *Runtime) RolePermissions(ctx context.Context, role string) ([]permissions.RolePermission, error) {
	if r == nil || r.permissions == nil { return nil, errors.New("permission service is required") }
	role = strings.TrimSpace(role)
	if !r.permissions.RoleExists(ctx, role) { return nil, fmt.Errorf("role %q does not exist", role) }
	return r.permissions.RolePermissions(ctx, role)
}

func (r *Runtime) SaveRolePermissions(ctx context.Context, role string, records []permissions.RolePermission) error {
	if r == nil || r.metadata == nil || r.permissions == nil { return errors.New("permission dependencies are required") }
	role = strings.TrimSpace(role)
	if !r.permissions.RoleExists(ctx, role) { return fmt.Errorf("role %q does not exist", role) }
	for i := range records {
		records[i].Role = role
		records[i].DocType = strings.TrimSpace(records[i].DocType)
		if _, err := r.metadata.GetPublished(records[i].DocType); err != nil { return fmt.Errorf("permission %d references unknown DocType %q", i, records[i].DocType) }
	}
	return r.permissions.SaveRolePermissions(ctx, role, records)
}

func (r *Runtime) WorkflowPermissions(ctx context.Context, doctype string) ([]permissions.WorkflowPermission, error) {
	if r == nil || r.permissions == nil { return nil, errors.New("permission service is required") }
	return r.permissions.WorkflowPermissions(ctx, strings.TrimSpace(doctype))
}

func (r *Runtime) SaveWorkflowPermissions(ctx context.Context, doctype string, records []permissions.WorkflowPermission) error {
	if r == nil || r.metadata == nil || r.permissions == nil { return errors.New("permission dependencies are required") }
	doctype = strings.TrimSpace(doctype)
	published, err := r.metadata.GetPublished(doctype)
	if err != nil { return err }
	if published.Definition.Workflow == nil { return fmt.Errorf("DocType %q has no workflow", doctype) }
	transitionIDs := make(map[string]bool)
	for _, transition := range published.Definition.Workflow.Transitions { transitionIDs[transition.ID] = true }
	for i := range records {
		records[i].DocType = doctype
		records[i].Role = strings.TrimSpace(records[i].Role)
		if !r.permissions.RoleExists(ctx, records[i].Role) { return fmt.Errorf("workflow permission %d references unknown role %q", i, records[i].Role) }
		if !transitionIDs[strings.TrimSpace(records[i].Transition)] { return fmt.Errorf("workflow permission %d references unknown transition ID %q", i, records[i].Transition) }
	}
	return r.permissions.SaveWorkflowPermissions(ctx, doctype, records)
}

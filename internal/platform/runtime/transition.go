package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Transition applies one metadata-defined workflow transition after checking
// the exact role + DocType + action grant stored in the permission repository.
func (r *Runtime) Transition(ctx context.Context, request Request, action string) error {
	if r == nil || r.documents == nil || r.metadata == nil || r.permissions == nil {
		return errors.New("runtime workflow dependencies are required")
	}
	doctype := strings.TrimSpace(request.Resource)
	name := strings.TrimSpace(request.Document)
	action = strings.TrimSpace(action)
	if doctype == "" || name == "" || action == "" {
		return fmt.Errorf("%w: doctype, document and transition action are required", ErrInvalidRequest)
	}
	resource, ok := r.resources.Get(doctype)
	if !ok { return ErrResourceNotRegistered }
	methodName := strings.TrimSpace(request.Method)
	method, ok := r.methods.Get(methodName)
	if !ok || method.Resource != doctype { return ErrMethodNotRegistered }
	allowedMethod := false
	for _, registered := range resource.Methods { if registered == methodName { allowedMethod = true; break } }
	if !allowedMethod { return fmt.Errorf("%w: method is not allowed for resource", ErrInvalidRequest) }

	roles := request.Roles
	if len(roles) == 0 && strings.TrimSpace(request.Role) != "" { roles = []string{request.Role} }
	authorized := false
	for _, role := range roles {
		if r.permissions.CanTransition(strings.TrimSpace(role), doctype, action) { authorized = true; break }
	}
	if !authorized { return ErrPermissionDenied }

	published, err := r.metadata.GetPublished(doctype)
	if err != nil { return err }
	workflow := published.Definition.Workflow
	if workflow == nil { return fmt.Errorf("%w: doctype has no workflow", ErrInvalidRequest) }
	document, err := r.documents.Get(ctx, doctype, name)
	if err != nil { return err }
	current, _ := document.Values[workflow.StateField].(string)
	var target string
	for _, transition := range workflow.Transitions {
		if transition.From == current && transition.Action == action { target = transition.To; break }
	}
	if target == "" { return fmt.Errorf("%w: transition %q is not available from state %q", ErrInvalidRequest, action, current) }
	if document.Values == nil { document.Values = make(map[string]any) }
	document.Values[workflow.StateField] = target
	if err := r.validateDocument(ctx, document, nil); err != nil { return err }
	if r.hooks != nil {
		if err := r.hooks.Run("before_workflow_transition", &document); err != nil { return fmt.Errorf("before_workflow_transition hook: %w", err) }
	}
	if err := r.documents.Update(ctx, document); err != nil { return err }
	if r.hooks != nil {
		if err := r.hooks.Run("after_workflow_transition", &document); err != nil { return err }
	}
	return nil
}

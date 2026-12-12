package runtime

import (
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
)

// authorize checks an operation against the published DocType permissions.
func (r *Runtime) authorize(role, resource, action string) bool {
	if r == nil || r.metadata == nil {
		return false
	}

	published, err := r.metadata.GetPublished(resource)
	if err != nil {
		return false
	}

	evaluator := permissions.NewService(
		toPermissionRecords(published.Definition),
	)

	return evaluator.Can(role, resource, action)
}

// toPermissionRecords converts metadata permissions into evaluator permissions.
func toPermissionRecords(definition metadata.Definition) []permissions.Permission {
	result := make([]permissions.Permission, 0, len(definition.Permissions))

	for _, permission := range definition.Permissions {
		result = append(result, permissions.Permission{
			Role:     permission.Role,
			Resource: definition.Name,
			Read:     permission.Read,
			Create:   permission.Create,
			Update:   permission.Write,
			Delete:   permission.Delete,
			Submit:   permission.Submit,
			Cancel:   permission.Cancel,
		})
	}

	return result
}

package runtime

// authorize checks whether a role can perform an operation on a resource.
func (r *Runtime) authorize(role, resource, action string) bool {
	if r == nil || r.permissions == nil {
		return false
	}

	return r.permissions.Can(role, resource, action)
}

package runtime

import (
	"context"
	"errors"
)

// RefreshMetadata reloads published DocTypes from the repository. Runtime
// standard operations and DocType permissions read from the metadata snapshot,
// so they become effective after refresh without replacing application-owned
// resource or method registrations.
func (r *Runtime) RefreshMetadata(ctx context.Context) error {
	if r == nil || r.metadata == nil {
		return errors.New("runtime metadata service is required")
	}
	return r.metadata.Refresh(ctx)
}

package runtime

import "github.com/incurl/nodra-desk/internal/platform/metadata"

func (r *Runtime) PublishedDocTypes() []metadata.VersionedDefinition {
	if r == nil || r.metadata == nil { return nil }
	return r.metadata.ListPublished()
}

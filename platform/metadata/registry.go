package metadata

import (
	"fmt"
	"sort"
	"sync/atomic"
)

// Snapshot is an immutable view of all published DocTypes.
type Snapshot struct {
	definitions map[string]VersionedDefinition
}

func NewSnapshot(definitions []VersionedDefinition) (*Snapshot, error) {
	items := make(map[string]VersionedDefinition, len(definitions))
	for _, item := range definitions {
		item.Definition = Normalize(item.Definition)
		if err := item.Definition.Validate(); err != nil {
			return nil, fmt.Errorf("validate published DocType %q: %w", item.Definition.Name, err)
		}
		if item.Version < 1 {
			return nil, fmt.Errorf("published DocType %q has invalid version %d", item.Definition.Name, item.Version)
		}
		checksum, err := Checksum(item.Definition)
		if err != nil {
			return nil, fmt.Errorf("checksum published DocType %q: %w", item.Definition.Name, err)
		}
		if item.Checksum != checksum {
			return nil, fmt.Errorf("published DocType %q checksum mismatch", item.Definition.Name)
		}
		if _, exists := items[item.Definition.Name]; exists {
			return nil, fmt.Errorf("duplicate published DocType %q", item.Definition.Name)
		}
		items[item.Definition.Name] = item
	}
	return &Snapshot{definitions: items}, nil
}

func (s *Snapshot) Get(name string) (VersionedDefinition, bool) {
	if s == nil {
		return VersionedDefinition{}, false
	}
	item, ok := s.definitions[name]
	if !ok {
		return VersionedDefinition{}, false
	}
	item.Definition = Normalize(item.Definition)
	return item, true
}

func (s *Snapshot) List() []VersionedDefinition {
	if s == nil {
		return nil
	}
	out := make([]VersionedDefinition, 0, len(s.definitions))
	for _, item := range s.definitions {
		item.Definition = Normalize(item.Definition)
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Definition.Name < out[j].Definition.Name })
	return out
}

// Registry atomically replaces published metadata after catalog changes.
type Registry struct{ current atomic.Pointer[Snapshot] }

func NewRegistry(snapshot *Snapshot) *Registry {
	r := &Registry{}
	r.current.Store(snapshot)
	return r
}

func (r *Registry) Snapshot() *Snapshot {
	if r == nil {
		return nil
	}
	return r.current.Load()
}

func (r *Registry) Replace(snapshot *Snapshot) {
	r.current.Store(snapshot)
}

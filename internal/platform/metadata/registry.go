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
	grouped := make(map[string][]VersionedDefinition, len(definitions))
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
		grouped[item.Definition.Name] = append(grouped[item.Definition.Name], item)
	}

	items := make(map[string]VersionedDefinition, len(grouped))
	for name, group := range grouped {
		var base *VersionedDefinition
		extensions := make([]VersionedDefinition, 0, len(group)-1)
		for i := range group {
			item := group[i]
			if item.Definition.Extended {
				extensions = append(extensions, item)
				continue
			}
			if base != nil {
				return nil, fmt.Errorf("duplicate base DocType %q", name)
			}
			copy := item
			base = &copy
		}
		if base == nil {
			return nil, fmt.Errorf("extended DocType %q has no base definition", name)
		}
		merged := base.Definition
		for _, extension := range extensions {
			var err error
			merged, err = MergeDefinitions(merged, extension.Definition)
			if err != nil {
				return nil, err
			}
		}
		checksum, err := Checksum(merged)
		if err != nil {
			return nil, fmt.Errorf("checksum merged DocType %q: %w", name, err)
		}
		base.Definition = merged
		base.Checksum = checksum
		items[name] = *base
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

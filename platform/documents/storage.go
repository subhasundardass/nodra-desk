package documents

import "github.com/incurl/nodra-desk/internal/platform/metadata"

// StorageBackend identifies the persistence strategy selected for a DocType.
type StorageBackend uint8

const (
	PhysicalStorage StorageBackend = iota
	GenericStorage
)

// StorageResolver selects generic storage for single DocTypes and DocTypes
// containing child tables. Other DocTypes use their generated physical table.
type StorageResolver struct{}

func (StorageResolver) Resolve(definition metadata.Definition) StorageBackend {
	if definition.IsSingle {
		return GenericStorage
	}
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			return GenericStorage
		}
	}
	return PhysicalStorage
}

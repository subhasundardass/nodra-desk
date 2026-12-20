package documents

import "github.com/incurl/nodra-desk/platform/metadata"

// StorageBackend identifies the persistence strategy selected for a DocType.
type StorageBackend uint8

const (
	PhysicalStorage StorageBackend = iota
	GenericStorage
)

// StorageResolver uses generic storage only for DocTypes with child tables,
// until physical child-row persistence is available. Single DocTypes always
// use their own physical table.
type StorageResolver struct{}

func (StorageResolver) Resolve(definition metadata.Definition) StorageBackend {
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			return GenericStorage
		}
	}
	return PhysicalStorage
}

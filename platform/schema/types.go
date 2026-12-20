package schema

// DataType represents a database-independent column type.
// SQLDialect implementations translate these into database-specific types.
type DataType string

const (
	TypeInteger   DataType = "integer"
	TypeReal      DataType = "real"
	TypeDecimal   DataType = "decimal"
	TypeBoolean   DataType = "boolean"
	TypeDate      DataType = "date"
	TypeTimestamp DataType = "timestamp"
	TypeText      DataType = "text"
	TypeJSON      DataType = "json"
)

// TableSchema describes the desired physical structure of a DocType table.
type TableSchema struct {
	Name    string
	DocType string
	// Dialect identifies the database engine used by schema introspection.
	// It is empty on desired schemas and populated on existing schemas.
	Dialect Dialect
	Columns []ColumnSchema
	Indexes []IndexSchema
}

// ColumnSchema describes one physical database column.
type ColumnSchema struct {
	// Name is the physical database column name.
	Name string

	// Fieldname is the permanent identity of the originating DocType field.
	// System columns do not have a Fieldname.
	Fieldname string

	// DataType is translated into a database-specific SQL type.
	DataType DataType

	// Nullable, PrimaryKey, and Unique describe column constraints.
	Nullable   bool
	PrimaryKey bool
	Unique     bool

	// Default contains the metadata default value, when defined.
	Default any

	// System identifies columns maintained by the framework.
	System bool
}

// IndexSchema describes a database index.
type IndexSchema struct {
	Name    string
	Columns []string
	Unique  bool
}

// ChildRelationSchema describes a Table field relationship.
//
// Child rows are stored separately from the parent document.
// This structure records the relationship metadata; physical child
// table creation is outside the current Phase 1 schema planner.
type ChildRelationSchema struct {
	Fieldname    string
	ChildDocType string
	ParentColumn string
	OrderColumn  string
}

// DocTypeSchema is the physical schema representation of a DocType.
type DocTypeSchema struct {
	DocType        string
	Table          TableSchema
	ChildRelations []ChildRelationSchema
}

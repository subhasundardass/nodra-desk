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
	Columns []ColumnSchema
	Indexes []IndexSchema
}

// ColumnSchema describes one physical database column.
type ColumnSchema struct {
	// Name is the physical database column name.
	Name string

	// FieldID and Fieldname identify the originating metadata field.
	// System columns do not have a FieldID.
	FieldID   string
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
// A child DocType may be referenced by more than one parent field, so the
// relation identity includes both the parent DocType and fieldname.
type ChildRelationSchema struct {
	ParentDocType string
	FieldID       string
	Fieldname     string
	ChildDocType  string
	ParentColumn  string
	ParentTypeColumn string
	ParentFieldColumn string
	OrderColumn   string
}

// DocTypeSchema is the physical schema representation of a DocType.
type DocTypeSchema struct {
	DocType        string
	Table          TableSchema
	ChildRelations []ChildRelationSchema
}

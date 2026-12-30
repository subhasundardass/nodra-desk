package schema

import (
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/platform/metadata"
)

const (
	systemIDColumn        = "id"
	systemNameColumn      = "name"
	systemOwnerColumn     = "owner"
	systemCreatedAtColumn = "created_at"
	systemUpdatedAtColumn = "updated_at"
	systemRevisionColumn  = "revision"
	systemDocStatusColumn = "docstatus"
	childParentIDColumn  = "parent_id"
	childParentFieldColumn = "parent_field"
	childOrderColumn = "idx"
)

// Mapper converts validated metadata definitions into physical schemas.
type Mapper struct{}

// NewMapper creates a schema mapper.
func NewMapper() *Mapper {
	return &Mapper{}
}

// Map converts a parent DocType definition into a database-neutral schema.
func (m *Mapper) Map(definition metadata.Definition) (DocTypeSchema, error) {
	definition = metadata.Normalize(definition)

	if err := definition.Validate(); err != nil {
		return DocTypeSchema{}, fmt.Errorf(
			"cannot map invalid DocType %q: %w",
			definition.Name,
			err,
		)
	}
	if definition.IsChild {
		return DocTypeSchema{}, fmt.Errorf("DocType %q is a child DocType; use MapChild", definition.Name)
	}

	tableName := physicalTableName(definition.Name)
	if err := validateIdentifier(tableName); err != nil {
		return DocTypeSchema{}, fmt.Errorf(
			"invalid physical table name for DocType %q: %w",
			definition.Name,
			err,
		)
	}

	result := DocTypeSchema{
		DocType: definition.Name,
		Table: TableSchema{
			Name:    tableName,
			DocType: definition.Name,
			Columns: systemColumns(),
		},
	}

	indexNames := make(map[string]bool)
	appendIndex := func(index IndexSchema) error {
		if err := validateIdentifier(index.Name); err != nil {
			return fmt.Errorf("invalid index name %q: %w", index.Name, err)
		}
		if indexNames[index.Name] {
			return nil
		}
		indexNames[index.Name] = true
		result.Table.Indexes = append(result.Table.Indexes, index)
		return nil
	}

	if err := appendIndex(IndexSchema{
		Name: indexName(tableName, systemNameColumn),
		Columns: []string{systemNameColumn},
		Unique: true,
	}); err != nil {
		return DocTypeSchema{}, err
	}

	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			childDocType, ok := field.Options.(string)
			if !ok || strings.TrimSpace(childDocType) == "" {
				return DocTypeSchema{}, fmt.Errorf(
					"field %q: Table field must specify a child DocType",
					field.Fieldname,
				)
			}
			result.ChildRelations = append(result.ChildRelations, ChildRelationSchema{
				Fieldname: field.Fieldname,
				ChildDocType: strings.TrimSpace(childDocType),
				ParentColumn: childParentIDColumn,
				OrderColumn: childOrderColumn,
			})
			continue
		}

		columnName := physicalColumnName(field.Fieldname)
		if err := validateIdentifier(columnName); err != nil {
			return DocTypeSchema{}, fmt.Errorf("field %q: invalid physical column name: %w", field.Fieldname, err)
		}
		dataType, err := mapFieldType(field.Fieldtype)
		if err != nil {
			return DocTypeSchema{}, fmt.Errorf("field %q: %w", field.Fieldname, err)
		}
		result.Table.Columns = append(result.Table.Columns, ColumnSchema{
			Name: columnName, Fieldname: field.Fieldname, DataType: dataType,
			Nullable: !field.Required, Default: field.Default,
		})
		if field.Unique || field.Fieldtype == "Link" || field.Fieldtype == "Dynamic Link" || field.InStandardFilter {
			if err := appendIndex(IndexSchema{Name: indexName(tableName, columnName), Columns: []string{columnName}, Unique: field.Unique}); err != nil {
				return DocTypeSchema{}, err
			}
		}
	}
	return result, nil
}

// MapChild maps a child DocType to its own physical table. The parent ID,
// parent field name and row index are stored as ordinary columns, so a child
// DocType can be reused by more than one parent Table field without mixing rows.
func (m *Mapper) MapChild(definition metadata.Definition) (TableSchema, error) {
	definition = metadata.Normalize(definition)
	if err := definition.Validate(); err != nil {
		return TableSchema{}, fmt.Errorf("cannot map invalid child DocType %q: %w", definition.Name, err)
	}
	if !definition.IsChild {
		return TableSchema{}, fmt.Errorf("DocType %q is not a child DocType", definition.Name)
	}

	tableName := physicalTableName(definition.Name)
	if err := validateIdentifier(tableName); err != nil {
		return TableSchema{}, fmt.Errorf("invalid physical child table name for DocType %q: %w", definition.Name, err)
	}
	table := TableSchema{
		Name: tableName,
		DocType: definition.Name,
		Columns: []ColumnSchema{
			{Name: systemIDColumn, DataType: TypeInteger, Nullable: false, PrimaryKey: true, System: true},
			{Name: childParentIDColumn, DataType: TypeInteger, Nullable: false, System: true},
			{Name: childParentFieldColumn, DataType: TypeText, Nullable: false, System: true},
			{Name: childOrderColumn, DataType: TypeInteger, Nullable: false, System: true},
		},
	}
	table.Indexes = []IndexSchema{
		{Name: indexName(tableName, childParentIDColumn), Columns: []string{childParentIDColumn}},
		{Name: indexName(tableName, childParentFieldColumn), Columns: []string{childParentFieldColumn}},
		{Name: indexName(tableName, childParentIDColumn+"_"+childParentFieldColumn+"_"+childOrderColumn),
			Columns: []string{childParentIDColumn, childParentFieldColumn, childOrderColumn}, Unique: true},
	}
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			return TableSchema{}, fmt.Errorf("child DocType %q cannot contain nested Table field %q", definition.Name, field.Fieldname)
		}
		columnName := physicalColumnName(field.Fieldname)
		if err := validateIdentifier(columnName); err != nil {
			return TableSchema{}, fmt.Errorf("field %q: invalid physical column name: %w", field.Fieldname, err)
		}
		dataType, err := mapFieldType(field.Fieldtype)
		if err != nil {
			return TableSchema{}, fmt.Errorf("field %q: %w", field.Fieldname, err)
		}
		table.Columns = append(table.Columns, ColumnSchema{
			Name: columnName, Fieldname: field.Fieldname, DataType: dataType,
			Nullable: !field.Required, Default: field.Default,
		})
		if field.Unique {
			table.Indexes = append(table.Indexes, IndexSchema{Name: indexName(tableName, columnName), Columns: []string{columnName}, Unique: true})
		}
	}
	return table, nil
}

// systemColumns returns the standard framework columns.
func systemColumns() []ColumnSchema {
	return []ColumnSchema{
		{Name: systemIDColumn, DataType: TypeInteger, Nullable: false, PrimaryKey: true, System: true},
		{Name: systemNameColumn, DataType: TypeText, Nullable: false, System: true},
		{Name: systemOwnerColumn, DataType: TypeText, Nullable: true, System: true},
		{Name: systemCreatedAtColumn, DataType: TypeTimestamp, Nullable: false, System: true},
		{Name: systemUpdatedAtColumn, DataType: TypeTimestamp, Nullable: false, System: true},
		{Name: systemRevisionColumn, DataType: TypeInteger, Nullable: false, Default: 1, System: true},
		{Name: systemDocStatusColumn, DataType: TypeInteger, Nullable: false, Default: 0, System: true},
	}
}

// mapFieldType translates metadata field types into logical database types.
func mapFieldType(fieldType string) (DataType, error) {
	info, ok := metadata.LookupFieldType(fieldType)
	if !ok {
		return "", fmt.Errorf("unsupported field type %q", fieldType)
	}
	if info.Kind == metadata.FieldTypeChildTable {
		return "", fmt.Errorf("%s fields are relationships, not scalar columns", fieldType)
	}
	return DataType(info.SchemaType), nil
}

func physicalTableName(docType string) string { return "tbl_" + strings.ToLower(docType) }
func physicalColumnName(fieldname string) string { return strings.ToLower(fieldname) }
func indexName(tableName, columnName string) string { return "idx_" + tableName + "_" + columnName }

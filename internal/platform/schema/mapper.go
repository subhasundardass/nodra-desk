package schema

import (
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

const (
	systemIDColumn           = "id"
	systemNameColumn         = "name"
	systemOwnerColumn        = "owner"
	systemCreatedAtColumn    = "created_at"
	systemUpdatedAtColumn    = "updated_at"
	systemRevisionColumn     = "revision"
	systemDocStatusColumn    = "docstatus"
	childParentIDColumn      = "parent_id"
	childParentTypeColumn    = "parent_doctype"
	childParentFieldColumn   = "parent_field"
	childOrderColumn         = "idx"
)

// Mapper converts validated metadata definitions into physical schemas.
type Mapper struct{}

// NewMapper creates a schema mapper.
func NewMapper() *Mapper {
	return &Mapper{}
}

// Map converts a DocType definition into a database-neutral schema.
func (m *Mapper) Map(definition metadata.Definition) (DocTypeSchema, error) {
	definition = metadata.Normalize(definition)

	if err := definition.Validate(); err != nil {
		return DocTypeSchema{}, fmt.Errorf(
			"cannot map invalid DocType %q: %w",
			definition.Name,
			err,
		)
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
		Name:    indexName(tableName, systemNameColumn),
		Columns: []string{systemNameColumn},
		Unique:  true,
	}); err != nil {
		return DocTypeSchema{}, err
	}

	// Child DocTypes store each row in their own physical table. These
	// columns identify the owning document and the exact Table field,
	// including when the same child DocType is reused by multiple parents.
	if definition.IsChild {
		result.Table.Columns = append(result.Table.Columns, childSystemColumns()...)
		if err := appendIndex(IndexSchema{
			Name:    indexName(tableName, "parent_lookup"),
			Columns: []string{childParentTypeColumn, childParentIDColumn, childParentFieldColumn, childOrderColumn},
		}); err != nil {
			return DocTypeSchema{}, err
		}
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
				ParentDocType: definition.Name,
				FieldID: field.FieldID,
				Fieldname: field.Fieldname,
				ChildDocType: strings.TrimSpace(childDocType),
				ParentColumn: childParentIDColumn,
				ParentTypeColumn: childParentTypeColumn,
				ParentFieldColumn: childParentFieldColumn,
				OrderColumn: childOrderColumn,
			})
			continue
		}

		if strings.TrimSpace(field.FieldID) == "" {
			return DocTypeSchema{}, fmt.Errorf(
				"field %q: FieldID cannot be empty",
				field.Fieldname,
			)
		}

		columnName := physicalColumnName(field.Fieldname)
		if err := validateIdentifier(columnName); err != nil {
			return DocTypeSchema{}, fmt.Errorf(
				"field %q: invalid physical column name: %w",
				field.Fieldname,
				err,
			)
		}

		dataType, err := mapFieldType(field.Fieldtype)
		if err != nil {
			return DocTypeSchema{}, fmt.Errorf("field %q: %w", field.Fieldname, err)
		}

		column := ColumnSchema{
			Name: columnName, FieldID: field.FieldID, Fieldname: field.Fieldname,
			DataType: dataType, Nullable: !field.Required, Default: field.Default,
		}
		result.Table.Columns = append(result.Table.Columns, column)

		if field.Fieldtype == "Link" || field.Fieldtype == "DynamicLink" || field.InStandardFilter {
			if err := appendIndex(IndexSchema{Name: indexName(tableName, column.Name), Columns: []string{column.Name}}); err != nil {
				return DocTypeSchema{}, err
			}
		}
	}

	return result, nil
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

// childSystemColumns returns the framework-owned child-row ownership columns.
// parent_id stores the parent's physical id; parent_doctype and parent_field
// disambiguate ownership when child DocTypes are shared by multiple relations.
func childSystemColumns() []ColumnSchema {
	return []ColumnSchema{
		{Name: childParentIDColumn, DataType: TypeInteger, Nullable: false, System: true},
		{Name: childParentTypeColumn, DataType: TypeText, Nullable: false, System: true},
		{Name: childParentFieldColumn, DataType: TypeText, Nullable: false, System: true},
		{Name: childOrderColumn, DataType: TypeInteger, Nullable: false, Default: 0, System: true},
	}
}

// mapFieldType translates metadata field types into logical database types.
func mapFieldType(fieldType string) (DataType, error) {
	switch fieldType {
	case "Int":
		return TypeInteger, nil
	case "Float":
		return TypeReal, nil
	case "Currency":
		return TypeDecimal, nil
	case "Check":
		return TypeBoolean, nil
	case "Date":
		return TypeDate, nil
	case "Datetime":
		return TypeTimestamp, nil
	case "JSON":
		return TypeJSON, nil
	case "Data", "SmallText", "Text", "Link", "DynamicLink", "Select":
		return TypeText, nil
	case "Table":
		return "", fmt.Errorf("Table fields are relationships, not scalar columns")
	default:
		return "", fmt.Errorf("unsupported field type %q", fieldType)
	}
}

func physicalTableName(docType string) string { return "tbl_" + strings.ToLower(docType) }
func physicalColumnName(fieldname string) string { return strings.ToLower(fieldname) }
func indexName(tableName, columnName string) string { return "idx_" + tableName + "_" + columnName }

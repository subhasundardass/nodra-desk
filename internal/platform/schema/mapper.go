package schema

import (
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

const (
	systemIDColumn        = "id"
	systemNameColumn      = "name"
	systemOwnerColumn     = "owner"
	systemCreatedAtColumn = "created_at"
	systemUpdatedAtColumn = "updated_at"
	systemRevisionColumn  = "revision"
	systemDocStatusColumn = "docstatus"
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

	tableName := TableName(definition.Name)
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
			Columns: systemColumns(definition.IsChild),
		},
	}

	// Track index names to avoid creating duplicate indexes.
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

	// Every document name must be unique within its DocType.
	if err := appendIndex(IndexSchema{
		Name:    indexName(tableName, systemNameColumn),
		Columns: []string{systemNameColumn},
		Unique:  true,
	}); err != nil {
		return DocTypeSchema{}, err
	}
	if definition.IsChild {
		if err := appendIndex(IndexSchema{
			Name:    indexName(tableName, "parent_link"),
			Columns: []string{"parent_doctype", "parent_id", "parent_field", "idx"},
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

			result.ChildRelations = append(
				result.ChildRelations,
				ChildRelationSchema{
					FieldID:      field.FieldID,
					Fieldname:    field.Fieldname,
					ChildDocType: strings.TrimSpace(childDocType),
					ParentColumn: "parent_id",
					OrderColumn:  "idx",
				},
			)

			continue
		}

		if strings.TrimSpace(field.FieldID) == "" {
			return DocTypeSchema{}, fmt.Errorf(
				"field %q: FieldID cannot be empty",
				field.Fieldname,
			)
		}

		columnName := ColumnName(field.FieldID)
		if err := validateIdentifier(columnName); err != nil {
			return DocTypeSchema{}, fmt.Errorf(
				"field %q: invalid physical column name: %w",
				field.Fieldname,
				err,
			)
		}

		dataType, err := mapFieldType(field.Fieldtype)
		if err != nil {
			return DocTypeSchema{}, fmt.Errorf(
				"field %q: %w",
				field.Fieldname,
				err,
			)
		}

		column := ColumnSchema{
			Name:      columnName,
			FieldID:   field.FieldID,
			Fieldname: field.Fieldname,
			DataType:  dataType,
			Nullable:  !field.Required,
			Default:   field.Default,
		}

		result.Table.Columns = append(result.Table.Columns, column)

		// Link fields and standard-filter fields receive indexes.
		if field.Fieldtype == "Link" || field.InStandardFilter {
			if err := appendIndex(IndexSchema{
				Name:    indexName(tableName, column.Name),
				Columns: []string{column.Name},
			}); err != nil {
				return DocTypeSchema{}, err
			}
		}
	}

	return result, nil
}

// systemColumns returns the standard framework columns.
// These columns are independent of user-defined DocType fields.
func systemColumns(isChild bool) []ColumnSchema {
	columns := []ColumnSchema{
		{
			Name:       systemIDColumn,
			DataType:   TypeInteger,
			Nullable:   false,
			PrimaryKey: true,
			System:     true,
		},
		{
			Name:     systemNameColumn,
			DataType: TypeText,
			Nullable: false,
			System:   true,
		},
		{
			Name:     systemOwnerColumn,
			DataType: TypeText,
			Nullable: true,
			System:   true,
		},
		{
			Name:     systemCreatedAtColumn,
			DataType: TypeTimestamp,
			Nullable: false,
			System:   true,
		},
		{
			Name:     systemUpdatedAtColumn,
			DataType: TypeTimestamp,
			Nullable: false,
			System:   true,
		},
		{
			Name:     systemRevisionColumn,
			DataType: TypeInteger,
			Nullable: false,
			Default:  1,
			System:   true,
		},
		{
			Name:     systemDocStatusColumn,
			DataType: TypeInteger,
			Nullable: false,
			Default:  0,
			System:   true,
		},
	}
	if isChild {
		columns = append(columns,
			ColumnSchema{Name: "parent_doctype", DataType: TypeText, Nullable: false, System: true},
			ColumnSchema{Name: "parent_id", DataType: TypeInteger, Nullable: false, System: true},
			ColumnSchema{Name: "parent_field", DataType: TypeText, Nullable: false, System: true},
			ColumnSchema{Name: "idx", DataType: TypeInteger, Nullable: false, System: true},
		)
	}
	return columns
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

	case "Data", "SmallText", "Text", "Link", "Select":
		return TypeText, nil

	case "Table":
		return "", fmt.Errorf("Table fields are relationships, not scalar columns")

	default:
		return "", fmt.Errorf("unsupported field type %q", fieldType)
	}
}

// physicalTableName returns the stable physical table name for a DocType.
func TableName(docType string) string {
	// These are framework-owned infrastructure tables, not application
	// DocTypes. Normalize separators so both "NameSeries" and "Name Series"
	// resolve to the same canonical physical table.
	normalized := strings.ToLower(strings.TrimSpace(docType))
	var key strings.Builder
	for _, r := range normalized {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			key.WriteRune(r)
		}
	}

	switch key.String() {
	case "nameseries":
		return "name_series"
	case "reportdefinition":
		return "report_definition"
	case "reportdefination":
		return "report_defination"
	default:
		return "tbl_" + strings.ToLower(docType)
	}
}

// physicalColumnName returns the stable physical column name for a FieldID.
func ColumnName(fieldID string) string {
	return "f_" + fieldID
}

// indexName generates a deterministic index name.
func indexName(tableName, columnName string) string {
	return "idx_" + tableName + "_" + columnName
}

// LegacyTableName returns the previous physical table name for upgrade migration.
func LegacyTableName(docType string) string {
	return "dt_" + strings.ToLower(docType)
}

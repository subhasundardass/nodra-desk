package schema

import (
	"fmt"
	"strings"
	"unicode"
)

// Dialect identifies the database engine.
type Dialect string

const (
	DialectSQLite   Dialect = "sqlite"
	DialectPostgres Dialect = "postgres"
)

// SQLDialect provides database-specific SQL type and identifier handling.
type SQLDialect interface {
	Name() Dialect
	SQLType(DataType) (string, error)
	QuoteIdentifier(string) (string, error)
}

// NewDialect returns the SQL dialect implementation.
func NewDialect(name Dialect) (SQLDialect, error) {
	switch name {
	case DialectSQLite:
		return SQLiteDialect{}, nil

	case DialectPostgres:
		return PostgresDialect{}, nil

	default:
		return nil, fmt.Errorf("unsupported database dialect %q", name)
	}
}

// SQLiteDialect implements SQLite-specific schema rules.
type SQLiteDialect struct{}

// Name returns the SQLite dialect identifier.
func (SQLiteDialect) Name() Dialect {
	return DialectSQLite
}

// SQLType maps framework data types to SQLite column types.
func (SQLiteDialect) SQLType(dataType DataType) (string, error) {
	switch dataType {
	case TypeInteger:
		return "INTEGER", nil

	case TypeReal:
		return "REAL", nil

	case TypeDecimal:
		return "NUMERIC", nil

	case TypeBoolean:
		return "INTEGER", nil

	case TypeDate, TypeTimestamp, TypeText, TypeJSON:
		return "TEXT", nil

	default:
		return "", fmt.Errorf(
			"unsupported SQLite data type %q",
			dataType,
		)
	}
}

// QuoteIdentifier safely quotes a SQLite identifier.
func (SQLiteDialect) QuoteIdentifier(identifier string) (string, error) {
	if err := validateIdentifier(identifier); err != nil {
		return "", err
	}

	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`, nil
}

// PostgresDialect implements PostgreSQL-specific schema rules.
type PostgresDialect struct{}

// Name returns the PostgreSQL dialect identifier.
func (PostgresDialect) Name() Dialect {
	return DialectPostgres
}

// SQLType maps framework data types to PostgreSQL column types.
func (PostgresDialect) SQLType(dataType DataType) (string, error) {
	switch dataType {
	case TypeInteger:
		return "BIGINT", nil

	case TypeReal:
		return "DOUBLE PRECISION", nil

	case TypeDecimal:
		return "NUMERIC", nil

	case TypeBoolean:
		return "BOOLEAN", nil

	case TypeDate:
		return "DATE", nil

	case TypeTimestamp:
		return "TIMESTAMPTZ", nil

	case TypeText:
		return "TEXT", nil

	case TypeJSON:
		return "JSONB", nil

	default:
		return "", fmt.Errorf(
			"unsupported PostgreSQL data type %q",
			dataType,
		)
	}
}

// QuoteIdentifier safely quotes a PostgreSQL identifier.
func (PostgresDialect) QuoteIdentifier(identifier string) (string, error) {
	if err := validateIdentifier(identifier); err != nil {
		return "", err
	}

	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`, nil
}

// validateIdentifier rejects empty identifiers and control characters.
// Embedded double quotes are escaped by QuoteIdentifier.
func validateIdentifier(identifier string) error {
	if strings.TrimSpace(identifier) == "" {
		return fmt.Errorf("SQL identifier cannot be empty")
	}

	for _, character := range identifier {
		if unicode.IsControl(character) {
			return fmt.Errorf("SQL identifier contains a control character")
		}
	}

	return nil
}

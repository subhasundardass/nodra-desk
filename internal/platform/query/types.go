// Package query compiles metadata-validated document queries into parameterized SQL.
package query

import "errors"

var (
	ErrInvalidQuery = errors.New("invalid query")
	ErrUnsupported  = errors.New("unsupported query operation")
)

type Dialect string

const (
	SQLite   Dialect = "sqlite"
	Postgres Dialect = "postgres"
)

type Operator string

const (
	OpEqual      Operator = "eq"
	OpNotEqual   Operator = "ne"
	OpGreater    Operator = "gt"
	OpGreaterEq  Operator = "gte"
	OpLess       Operator = "lt"
	OpLessEq     Operator = "lte"
	OpContains   Operator = "contains"
	OpStartsWith Operator = "starts_with"
	OpEndsWith   Operator = "ends_with"
	OpIn         Operator = "in"
	OpNotIn      Operator = "not_in"
	OpIsNull     Operator = "is_null"
	OpNotNull    Operator = "not_null"
	OpBetween    Operator = "between"
)

// Filter supports a leaf comparison or nested AND/OR groups.
type Filter struct {
	Field    string     `json:"field,omitempty"`
	Operator Operator   `json:"operator,omitempty"`
	Value    any        `json:"value,omitempty"`
	Values   []any      `json:"values,omitempty"`
	And      []Filter   `json:"and,omitempty"`
	Or       []Filter   `json:"or,omitempty"`
}

type Sort struct {
	Field string `json:"field"`
	Desc  bool   `json:"desc,omitempty"`
}

type Aggregate struct {
	Field string `json:"field"`
	Function string `json:"function"`
	Alias string `json:"alias,omitempty"`
}

type Request struct {
	Fields []string `json:"fields,omitempty"`
	Filters []Filter `json:"filters,omitempty"`
	GroupBy []string `json:"group_by,omitempty"`
	Aggregates []Aggregate `json:"aggregates,omitempty"`
	Sort []Sort `json:"sort,omitempty"`
	Limit int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
}
type Compiled struct {
	SQL  string
	Args []any
}

type Result struct {
	Rows  []map[string]any `json:"rows"`
	Total int64            `json:"total"`
	Limit int              `json:"limit"`
	Offset int             `json:"offset"`
}

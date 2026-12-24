// Package query provides a small, safe, dialect-aware SQL query builder.
//
// Identifiers are always validated and quoted. Values are always bound as
// parameters. The package deliberately has no raw-SQL escape hatch; callers
// must validate field names against their published DocType metadata.
package query

import (
	"fmt"
	"regexp"
	"strings"
)

type Dialect string

const (
	SQLite   Dialect = "sqlite"
	Postgres Dialect = "postgres"
)

type Operator string

const (
	Equal        Operator = "="
	NotEqual     Operator = "!="
	GreaterThan  Operator = ">"
	GreaterEqual Operator = ">="
	LessThan     Operator = "<"
	LessEqual    Operator = "<="
	Like         Operator = "LIKE"
	ILike        Operator = "ILIKE"
	In           Operator = "IN"
	NotIn        Operator = "NOT IN"
	Between      Operator = "BETWEEN"
	IsNull       Operator = "IS NULL"
	IsNotNull    Operator = "IS NOT NULL"
)

type Direction string

const (
	Asc  Direction = "ASC"
	Desc Direction = "DESC"
)

type Aggregate string

const (
	Count Aggregate = "COUNT"
	Sum   Aggregate = "SUM"
	Avg   Aggregate = "AVG"
	Min   Aggregate = "MIN"
	Max   Aggregate = "MAX"
)

type JoinType string

const (
	InnerJoin JoinType = "INNER JOIN"
	LeftJoin  JoinType = "LEFT JOIN"
)

type Result struct {
	SQL  string
	Args []any
}

type condition struct {
	connector string
	field     string
	operator  Operator
	values    []any
	group     *Builder
}

type join struct {
	kind  JoinType
	table string
	left  string
	right string
}

// Builder accumulates a SELECT query. Every mutator returns the builder so
// calls can be chained. Invalid input is reported by Compile.
type Builder struct {
	dialect    Dialect
	distinct   bool
	fields     []string
	aggregates []aggregateSelection
	table      string
	joins      []join
	where      []condition
	groupBy    []string
	having     []condition
	orderBy    []order
	limit      *int
	offset     *int
	err        error
}

type aggregateSelection struct {
	function Aggregate
	field    string
	alias    string
}

type order struct {
	field     string
	direction Direction
}

var identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func New(dialect Dialect) *Builder {
	return &Builder{dialect: dialect}
}

func (b *Builder) Select(fields ...string) *Builder {
	b.fields = append([]string(nil), fields...)
	return b
}

// SelectAggregate adds a whitelisted aggregate projection with a required alias.
func (b *Builder) SelectAggregate(function Aggregate, field, alias string) *Builder {
	b.aggregates = append(b.aggregates, aggregateSelection{function: function, field: field, alias: alias})
	return b
}

// CountAll adds COUNT(*) with the supplied result-column alias.
func (b *Builder) CountAll(alias string) *Builder {
	return b.SelectAggregate(Count, "*", alias)
}

func (b *Builder) Distinct() *Builder {
	b.distinct = true
	return b
}

func (b *Builder) From(table string) *Builder {
	b.table = table
	return b
}

func (b *Builder) Join(kind JoinType, table, leftField, rightField string) *Builder {
	b.joins = append(b.joins, join{kind: kind, table: table, left: leftField, right: rightField})
	return b
}

func (b *Builder) InnerJoin(table, leftField, rightField string) *Builder {
	return b.Join(InnerJoin, table, leftField, rightField)
}

func (b *Builder) LeftJoin(table, leftField, rightField string) *Builder {
	return b.Join(LeftJoin, table, leftField, rightField)
}

func (b *Builder) Where(field string, operator Operator, value any) *Builder {
	return b.addCondition(&b.where, "AND", field, operator, value)
}

func (b *Builder) AndWhere(field string, operator Operator, value any) *Builder {
	return b.Where(field, operator, value)
}

func (b *Builder) OrWhere(field string, operator Operator, value any) *Builder {
	return b.addCondition(&b.where, "OR", field, operator, value)
}

func (b *Builder) Having(field string, operator Operator, value any) *Builder {
	return b.addCondition(&b.having, "AND", field, operator, value)
}

func (b *Builder) OrHaving(field string, operator Operator, value any) *Builder {
	return b.addCondition(&b.having, "OR", field, operator, value)
}

func (b *Builder) addCondition(target *[]condition, connector, field string, operator Operator, value any) *Builder {
	values, ok := value.([]any)
	if !ok {
		values = []any{value}
	}
	*target = append(*target, condition{connector: connector, field: field, operator: operator, values: values})
	return b
}

// WhereGroup adds a parenthesized nested predicate. Use group.OrWhere and
// group.Where to express mixed AND/OR logic without hand-written SQL.
func (b *Builder) WhereGroup(fn func(*Builder)) *Builder {
	return b.addGroup(&b.where, "AND", fn)
}

func (b *Builder) OrWhereGroup(fn func(*Builder)) *Builder {
	return b.addGroup(&b.where, "OR", fn)
}

func (b *Builder) addGroup(target *[]condition, connector string, fn func(*Builder)) *Builder {
	if fn == nil {
		b.err = fmt.Errorf("query group callback is required")
		return b
	}
	group := &Builder{dialect: b.dialect}
	fn(group)
	if group.err != nil {
		b.err = group.err
		return b
	}
	*target = append(*target, condition{connector: connector, group: group})
	return b
}

func (b *Builder) GroupBy(fields ...string) *Builder {
	b.groupBy = append(b.groupBy, fields...)
	return b
}

func (b *Builder) OrderBy(field string, direction Direction) *Builder {
	b.orderBy = append(b.orderBy, order{field: field, direction: direction})
	return b
}

func (b *Builder) Limit(value int) *Builder {
	b.limit = &value
	return b
}

func (b *Builder) Offset(value int) *Builder {
	b.offset = &value
	return b
}

func (b *Builder) Compile() (Result, error) {
	if b == nil {
		return Result{}, fmt.Errorf("query builder is nil")
	}
	if b.err != nil {
		return Result{}, b.err
	}
	if b.dialect != SQLite && b.dialect != Postgres {
		return Result{}, fmt.Errorf("unsupported SQL dialect %q", b.dialect)
	}
	if strings.TrimSpace(b.table) == "" {
		return Result{}, fmt.Errorf("FROM table is required")
	}
	fields := b.fields
	if len(fields) == 0 && len(b.aggregates) == 0 {
		fields = []string{"*"}
	}
	quotedFields := make([]string, 0, len(fields)+len(b.aggregates))
	for _, field := range fields {
		quoted, err := quoteIdentifier(field, true)
		if err != nil {
			return Result{}, fmt.Errorf("select field %q: %w", field, err)
		}
		quotedFields = append(quotedFields, quoted)
	}
	for _, aggregate := range b.aggregates {
		switch aggregate.function {
		case Count, Sum, Avg, Min, Max:
		default:
			return Result{}, fmt.Errorf("unsupported aggregate function %q", aggregate.function)
		}
		field, err := quoteIdentifier(aggregate.field, true)
		if err != nil {
			return Result{}, fmt.Errorf("aggregate field: %w", err)
		}
		if field == "*" && aggregate.function != Count {
			return Result{}, fmt.Errorf("%s does not support *", aggregate.function)
		}
		alias, err := quoteIdentifier(aggregate.alias, false)
		if err != nil {
			return Result{}, fmt.Errorf("aggregate alias: %w", err)
		}
		quotedFields = append(quotedFields, string(aggregate.function)+"("+field+") AS "+alias)
	}
	table, err := quoteIdentifier(b.table, false)
	if err != nil {
		return Result{}, fmt.Errorf("FROM table: %w", err)
	}
	var sql strings.Builder
	args := make([]any, 0)
	sql.WriteString("SELECT ")
	if b.distinct {
		sql.WriteString("DISTINCT ")
	}
	sql.WriteString(strings.Join(quotedFields, ", "))
	sql.WriteString(" FROM ")
	sql.WriteString(table)

	for _, item := range b.joins {
		if item.kind != InnerJoin && item.kind != LeftJoin {
			return Result{}, fmt.Errorf("unsupported join type %q", item.kind)
		}
		joinTable, err := quoteIdentifier(item.table, false)
		if err != nil {
			return Result{}, fmt.Errorf("join table: %w", err)
		}
		left, err := quoteIdentifier(item.left, false)
		if err != nil {
			return Result{}, fmt.Errorf("join left field: %w", err)
		}
		right, err := quoteIdentifier(item.right, false)
		if err != nil {
			return Result{}, fmt.Errorf("join right field: %w", err)
		}
		fmt.Fprintf(&sql, " %s %s ON %s = %s", item.kind, joinTable, left, right)
	}

	if len(b.where) > 0 {
		sql.WriteString(" WHERE ")
		clause, values, err := b.compileConditions(b.where, &args)
		if err != nil {
			return Result{}, err
		}
		sql.WriteString(clause)
		args = values
	}
	if len(b.groupBy) > 0 {
		parts, err := quoteIdentifiers(b.groupBy)
		if err != nil {
			return Result{}, fmt.Errorf("GROUP BY: %w", err)
		}
		sql.WriteString(" GROUP BY ")
		sql.WriteString(strings.Join(parts, ", "))
	}
	if len(b.having) > 0 {
		sql.WriteString(" HAVING ")
		clause, values, err := b.compileConditions(b.having, &args)
		if err != nil {
			return Result{}, err
		}
		sql.WriteString(clause)
		args = values
	}
	if len(b.orderBy) > 0 {
		parts := make([]string, 0, len(b.orderBy))
		for _, item := range b.orderBy {
			field, err := quoteIdentifier(item.field, false)
			if err != nil {
				return Result{}, fmt.Errorf("ORDER BY field: %w", err)
			}
			direction := item.direction
			if direction == "" {
				direction = Asc
			}
			if direction != Asc && direction != Desc {
				return Result{}, fmt.Errorf("invalid sort direction %q", direction)
			}
			parts = append(parts, field+" "+string(direction))
		}
		sql.WriteString(" ORDER BY ")
		sql.WriteString(strings.Join(parts, ", "))
	}
	if b.limit != nil {
		if *b.limit < 0 {
			return Result{}, fmt.Errorf("LIMIT cannot be negative")
		}
		args = append(args, *b.limit)
		sql.WriteString(" LIMIT ")
		sql.WriteString(b.placeholder(len(args)))
	}
	if b.offset != nil {
		if *b.offset < 0 {
			return Result{}, fmt.Errorf("OFFSET cannot be negative")
		}
		args = append(args, *b.offset)
		sql.WriteString(" OFFSET ")
		sql.WriteString(b.placeholder(len(args)))
	}
	return Result{SQL: sql.String(), Args: args}, nil
}

func (b *Builder) compileConditions(items []condition, args *[]any) (string, []any, error) {
	var out strings.Builder
	for index, item := range items {
		if index > 0 {
			out.WriteByte(' ')
			out.WriteString(item.connector)
			out.WriteByte(' ')
		}
		if item.group != nil {
			if len(item.group.where) == 0 {
				return "", *args, fmt.Errorf("empty WHERE group")
			}
			nested, values, err := item.group.compileConditions(item.group.where, args)
			if err != nil {
				return "", *args, err
			}
			*args = values
			out.WriteByte('(')
			out.WriteString(nested)
			out.WriteByte(')')
			continue
		}
		field, err := quoteIdentifier(item.field, false)
		if err != nil {
			return "", *args, fmt.Errorf("condition field %q: %w", item.field, err)
		}
		op := item.operator
		switch op {
		case IsNull, IsNotNull:
			if len(item.values) != 1 || item.values[0] != nil {
				return "", *args, fmt.Errorf("%s does not accept a value", op)
			}
			out.WriteString(field + " " + string(op))
		case In, NotIn:
			if len(item.values) == 1 {
				if list, ok := item.values[0].([]any); ok {
					item.values = list
				}
			}
			if len(item.values) == 0 {
				if op == In {
					out.WriteString("1 = 0")
				} else {
					out.WriteString("1 = 1")
				}
				continue
			}
			marks := make([]string, len(item.values))
			for i, value := range item.values {
				*args = append(*args, value)
				marks[i] = b.placeholder(len(*args))
			}
			out.WriteString(field + " " + string(op) + " (" + strings.Join(marks, ", ") + ")")
		case Between:
			if len(item.values) != 2 {
				return "", *args, fmt.Errorf("BETWEEN requires exactly two values")
			}
			*args = append(*args, item.values[0], item.values[1])
			out.WriteString(field + " BETWEEN " + b.placeholder(len(*args)-1) + " AND " + b.placeholder(len(*args)))
		case Equal, NotEqual, GreaterThan, GreaterEqual, LessThan, LessEqual, Like, ILike:
			if len(item.values) != 1 {
				return "", *args, fmt.Errorf("operator %s requires exactly one value", op)
			}
			*args = append(*args, item.values[0])
			if op == ILike && b.dialect == SQLite {
				out.WriteString("LOWER(" + field + ") LIKE LOWER(" + b.placeholder(len(*args)) + ")")
			} else {
				out.WriteString(field + " " + string(op) + " " + b.placeholder(len(*args)))
			}
		default:
			return "", *args, fmt.Errorf("unsupported comparison operator %q", op)
		}
	}
	return out.String(), *args, nil
}

func (b *Builder) placeholder(index int) string {
	if b.dialect == Postgres {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

func quoteIdentifiers(fields []string) ([]string, error) {
	result := make([]string, 0, len(fields))
	for _, field := range fields {
		quoted, err := quoteIdentifier(field, false)
		if err != nil {
			return nil, err
		}
		result = append(result, quoted)
	}
	return result, nil
}

func quoteIdentifier(value string, allowStar bool) (string, error) {
	if allowStar && value == "*" {
		return "*", nil
	}
	parts := strings.Split(value, ".")
	for i, part := range parts {
		if part == "*" && allowStar && i == len(parts)-1 {
			continue
		}
		if !identifierPattern.MatchString(part) {
			return "", fmt.Errorf("invalid SQL identifier %q", value)
		}
		parts[i] = "\"" + part + "\""
	}
	return strings.Join(parts, "."), nil
}

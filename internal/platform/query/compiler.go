package query

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	platformschema "github.com/incurl/nodra-desk/internal/platform/schema"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,62}$`)

type Compiler struct {
	dialect Dialect
}

func NewCompiler(dialect Dialect) (*Compiler, error) {
	if dialect != SQLite && dialect != Postgres {
		return nil, fmt.Errorf("%w: unsupported SQL dialect %q", ErrInvalidQuery, dialect)
	}
	return &Compiler{dialect: dialect}, nil
}

type compileState struct {
	compiler *Compiler
	args     []any
	joins    map[string]string
	joinSQL  []string
	base     metadata.Definition
	related  map[string]metadata.Definition
}

func (c *Compiler) Compile(def metadata.Definition, related map[string]metadata.Definition, request Request) (Compiled, error) {
	return c.compile(def, related, request, false)
}

func (c *Compiler) CompileCount(def metadata.Definition, related map[string]metadata.Definition, request Request) (Compiled, error) {
	return c.compile(def, related, request, true)
}

func (c *Compiler) compile(def metadata.Definition, related map[string]metadata.Definition, request Request, count bool) (Compiled, error) {
	def = metadata.Normalize(def)
	if err := def.Validate(); err != nil {
		return Compiled{}, fmt.Errorf("%w: invalid DocType: %v", ErrInvalidQuery, err)
	}
	if def.IsChild || def.IsVirtual || def.IsSingle {
		return Compiled{}, fmt.Errorf("%w: DocType %q is not queryable as a document table", ErrUnsupported, def.Name)
	}
	if request.Offset < 0 || request.Limit < 0 || request.Limit > 500 {
		return Compiled{}, fmt.Errorf("%w: limit must be between 0 and 500 and offset cannot be negative", ErrInvalidQuery)
	}
	if request.Limit == 0 {
		request.Limit = 50
	}
	if len(request.Fields) > 100 || len(request.Sort) > 10 || len(request.Filters) > 100 || len(request.GroupBy) > 20 || len(request.Aggregates) > 20 {
		return Compiled{}, fmt.Errorf("%w: query exceeds field, sort, or filter limits", ErrInvalidQuery)
	}

	s := &compileState{compiler:c, joins:map[string]string{}, base:def, related:related}
	table := platformschema.TableName(def.Name)
	if !identifierPattern.MatchString(table) {
		return Compiled{}, fmt.Errorf("%w: invalid table name", ErrInvalidQuery)
	}

	var selectSQL string
	groupExpressions := make([]string, 0, len(request.GroupBy))
	for _, field := range request.GroupBy {
		expr, err := s.resolve(field)
		if err != nil { return Compiled{}, err }
		groupExpressions = append(groupExpressions, expr)
	}
	if len(request.Aggregates) > 0 && len(request.Fields) > 0 {
		return Compiled{}, fmt.Errorf("%w: select fields cannot be combined with aggregates; use group_by", ErrInvalidQuery)
	}
	if count && len(groupExpressions) > 0 {
		selectSQL = "1"
	} else if count {
		selectSQL = "COUNT(*)"
	} else if len(request.Aggregates) > 0 {
		selected := make([]string, 0, len(groupExpressions)+len(request.Aggregates))
		for i, expr := range groupExpressions { selected = append(selected, expr+" AS "+quoteAlias(request.GroupBy[i])) }
		for _, aggregate := range request.Aggregates {
			expr, err := s.compileAggregate(aggregate); if err != nil { return Compiled{}, err }
			alias := aggregate.Alias
			if alias == "" { alias = strings.ToLower(aggregate.Function)+"_"+strings.ReplaceAll(aggregate.Field, ".", "_"); if aggregate.Field == "*" { alias = "count_all" } }
			if !identifierPattern.MatchString(alias) { return Compiled{}, fmt.Errorf("%w: invalid aggregate alias %q", ErrInvalidQuery, alias) }
			selected = append(selected, expr+" AS "+quoteAlias(alias))
		}
		selectSQL = strings.Join(selected, ", ")
	} else {
		if len(request.GroupBy) > 0 { return Compiled{}, fmt.Errorf("%w: group_by requires aggregates", ErrInvalidQuery) }
		fields := request.Fields
		if len(fields) == 0 {
			fields = []string{"name"}
			for _, field := range def.Fields { if field.InListView && field.Fieldtype != "Table" { fields = append(fields, field.Fieldname) } }
		}
		selected := make([]string, 0, len(fields))
		seen := map[string]bool{}
		for _, field := range fields {
			if seen[field] { continue }
			expr, err := s.resolve(field); if err != nil { return Compiled{}, err }
			selected = append(selected, expr+" AS "+quoteAlias(field)); seen[field] = true
		}
		if len(selected) == 0 { return Compiled{}, fmt.Errorf("%w: at least one field must be selected", ErrInvalidQuery) }
		selectSQL = strings.Join(selected, ", ")
	}
	where := make([]string, 0, len(request.Filters))
	budget := 100
	for _, filter := range request.Filters {
		clause, err := s.compileFilter(filter, 0, &budget)
		if err != nil { return Compiled{}, err }
		if clause != "" { where = append(where, clause) }
	}

	// Resolve sort expressions before rendering JOIN clauses. A sort on a
	// related field may introduce a Link join that must be present in FROM.
	order := make([]string, 0, len(request.Sort)+1)
	if !count {
		seenSort := make(map[string]bool, len(request.Sort)+1)
		for _, item := range request.Sort {
			if seenSort[item.Field] { return Compiled{}, fmt.Errorf("%w: duplicate sort field %q", ErrInvalidQuery, item.Field) }
			var expr string
			if len(request.Aggregates) > 0 {
				isGroupField := false
				for _, groupField := range request.GroupBy { if groupField == item.Field { isGroupField = true; break } }
				if isGroupField {
					var err error
					expr, err = s.resolve(item.Field)
					if err != nil { return Compiled{}, err }
				} else {
					alias := ""
					for _, aggregate := range request.Aggregates {
						candidate := aggregate.Alias
						if candidate == "" { candidate = strings.ToLower(aggregate.Function)+"_"+strings.ReplaceAll(aggregate.Field, ".", "_"); if aggregate.Field == "*" { candidate = "count_all" } }
						if candidate == item.Field { alias = candidate; break }
					}
					if alias == "" { return Compiled{}, fmt.Errorf("%w: aggregate reports can only sort by group fields or aggregate aliases", ErrInvalidQuery) }
					expr = quoteIdentifier(alias)
				}
			} else {
				var err error
				expr, err = s.resolve(item.Field)
				if err != nil { return Compiled{}, err }
			}
			direction := "ASC"
			if item.Desc { direction = "DESC" }
			order = append(order, expr+" "+direction)
			seenSort[item.Field] = true
		}
		if len(order) == 0 {
			if len(groupExpressions) > 0 {
				order = append(order, groupExpressions...)
			} else if len(request.Aggregates) == 0 {
				order = append(order, "t0."+quoteIdentifier("name")+" ASC")
			}
		} else if len(groupExpressions) > 0 {
			for i, groupField := range request.GroupBy {
				if !seenSort[groupField] { order = append(order, groupExpressions[i]+" ASC") }
			}
		} else if len(request.Aggregates) == 0 && !seenSort["name"] {
			// Stable tie-breaking prevents records with equal sort values from
			// moving unpredictably between offset-based pages.
			order = append(order, "t0."+quoteIdentifier("name")+" ASC")
		}
	}

	var b strings.Builder
	b.WriteString("SELECT ")
	b.WriteString(selectSQL)
	b.WriteString(" FROM ")
	b.WriteString(quoteIdentifier(table))
	b.WriteString(" AS t0")
	for _, join := range s.joinSQL { b.WriteByte(' '); b.WriteString(join) }
	if len(where) > 0 { b.WriteString(" WHERE "); b.WriteString(strings.Join(where, " AND ")) }
	if len(groupExpressions) > 0 { b.WriteString(" GROUP BY "); b.WriteString(strings.Join(groupExpressions, ", ")) }
	if count && len(groupExpressions) > 0 { return Compiled{SQL: "SELECT COUNT(*) FROM ("+b.String()+") AS grouped_count", Args: s.args}, nil }

	if !count {
		if len(order) > 0 {
			b.WriteString(" ORDER BY ")
			b.WriteString(strings.Join(order, ", "))
		}
		b.WriteString(" LIMIT ")
		b.WriteString(s.bind(request.Limit))
		b.WriteString(" OFFSET ")
		b.WriteString(s.bind(request.Offset))
	}
	return Compiled{SQL:b.String(), Args:s.args}, nil
}

func (s *compileState) compileAggregate(aggregate Aggregate) (string, error) {
	function := strings.ToUpper(strings.TrimSpace(aggregate.Function))
	switch function { case "COUNT", "SUM", "AVG", "MIN", "MAX": default: return "", fmt.Errorf("%w: unsupported aggregate %q", ErrUnsupported, aggregate.Function) }
	if aggregate.Field == "*" { if function != "COUNT" { return "", fmt.Errorf("%w: only COUNT supports *", ErrInvalidQuery) }; return "COUNT(*)", nil }
	expr, err := s.resolve(aggregate.Field); if err != nil { return "", err }
	if function == "SUM" || function == "AVG" {
		parts := strings.Split(aggregate.Field, "."); def := s.base; name := parts[0]
		if len(parts) == 2 { link, ok := findField(s.base, parts[0]); if !ok { return "", ErrInvalidQuery }; target, ok := link.Options.(string); if !ok { return "", ErrInvalidQuery }; def = s.related[target]; name = parts[1] }
		field, ok := findField(def, name); if !ok || (field.Fieldtype != "Int" && field.Fieldtype != "Float" && field.Fieldtype != "Currency") { return "", fmt.Errorf("%w: %s requires a numeric field", ErrInvalidQuery, function) }
	}
	return function+"("+expr+")", nil
}
func (s *compileState) resolve(path string) (string, error) {
	parts := strings.Split(path, ".")
	if len(parts) > 2 || len(parts) == 0 {
		return "", fmt.Errorf("%w: field path %q is too deep", ErrInvalidQuery, path)
	}
	if len(parts) == 1 {
		switch path {
		case "name", "owner", "created_at", "updated_at", "revision", "docstatus":
			return "t0."+quoteIdentifier(path), nil
		}
		field, ok := findField(s.base, path)
		if !ok || field.Fieldtype == "Table" {
			return "", fmt.Errorf("%w: unknown or non-scalar field %q", ErrInvalidQuery, path)
		}
		return "t0."+quoteIdentifier(platformschema.ColumnName(field.FieldID)), nil
	}

	link, ok := findField(s.base, parts[0])
	if !ok || link.Fieldtype != "Link" {
		return "", fmt.Errorf("%w: %q is not a Link field", ErrInvalidQuery, parts[0])
	}
	target, ok := link.Options.(string)
	if !ok { return "", fmt.Errorf("%w: invalid Link target", ErrInvalidQuery) }
	targetDef, ok := s.related[target]
	if !ok { return "", fmt.Errorf("%w: related DocType %q is unavailable", ErrInvalidQuery, target) }
	targetDef = metadata.Normalize(targetDef)
	if err := targetDef.Validate(); err != nil { return "", fmt.Errorf("%w: invalid related DocType %q", ErrInvalidQuery, target) }
	alias, exists := s.joins[parts[0]]
	if !exists {
		alias = fmt.Sprintf("j%d", len(s.joins)+1)
		s.joins[parts[0]] = alias
		table := platformschema.TableName(target)
		if !identifierPattern.MatchString(table) { return "", fmt.Errorf("%w: invalid related table", ErrInvalidQuery) }
		s.joinSQL = append(s.joinSQL, "LEFT JOIN "+quoteIdentifier(table)+" AS "+alias+" ON t0."+quoteIdentifier(platformschema.ColumnName(link.FieldID))+" = "+alias+"."+quoteIdentifier("name"))
	}
	if parts[1] == "name" || parts[1] == "owner" || parts[1] == "created_at" || parts[1] == "updated_at" || parts[1] == "revision" || parts[1] == "docstatus" {
		return alias+"."+quoteIdentifier(parts[1]), nil
	}
	field, ok := findField(targetDef, parts[1])
	if !ok || field.Fieldtype == "Table" { return "", fmt.Errorf("%w: unknown related field %q", ErrInvalidQuery, path) }
	return alias+"."+quoteIdentifier(platformschema.ColumnName(field.FieldID)), nil
}

func (s *compileState) compileFilter(f Filter, depth int, budget *int) (string, error) {
	if depth > 8 { return "", fmt.Errorf("%w: filter nesting exceeds 8 levels", ErrInvalidQuery) }
	*budget = *budget - 1
	if *budget < 0 { return "", fmt.Errorf("%w: filter contains too many conditions", ErrInvalidQuery) }
	if len(f.And) > 0 || len(f.Or) > 0 {
		if f.Field != "" || f.Operator != "" { return "", fmt.Errorf("%w: group filter cannot also define a field", ErrInvalidQuery) }
		var clauses []string
		logic, children := " AND ", f.And
		if len(f.Or) > 0 {
			if len(f.And) > 0 { return "", fmt.Errorf("%w: filter cannot contain both AND and OR groups", ErrInvalidQuery) }
			logic, children = " OR ", f.Or
		}
		for _, child := range children {
			clause, err := s.compileFilter(child, depth+1, budget)
			if err != nil { return "", err }
			if clause != "" { clauses = append(clauses, clause) }
		}
		if len(clauses) == 0 { return "", fmt.Errorf("%w: empty filter group", ErrInvalidQuery) }
		return "("+strings.Join(clauses, logic)+")", nil
	}
	if strings.TrimSpace(f.Field) == "" { return "", fmt.Errorf("%w: filter field is required", ErrInvalidQuery) }
	column, err := s.resolve(f.Field)
	if err != nil { return "", err }
	switch f.Operator {
	case OpEqual, OpNotEqual, OpGreater, OpGreaterEq, OpLess, OpLessEq:
		if f.Value == nil || !scalarValue(f.Value) { return "", fmt.Errorf("%w: operator %q requires a scalar value", ErrInvalidQuery, f.Operator) }
		op := map[Operator]string{OpEqual:"=", OpNotEqual:"<>", OpGreater:">", OpGreaterEq:">=", OpLess:"<", OpLessEq:"<="}[f.Operator]
		return column+" "+op+" "+s.bind(f.Value), nil
	case OpContains, OpStartsWith, OpEndsWith:
		if !s.isTextField(f.Field) { return "", fmt.Errorf("%w: text matching is not supported for field %q", ErrInvalidQuery, f.Field) }
		value, ok := f.Value.(string)
		if !ok { return "", fmt.Errorf("%w: text operator requires a string", ErrInvalidQuery) }
		value = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(value, "\\", "\\\\"), "%", "\\%"), "_", "\\_")
		switch f.Operator { case OpContains: value="%"+value+"%"; case OpStartsWith: value=value+"%"; case OpEndsWith: value="%"+value }
		return "LOWER("+column+") LIKE LOWER("+s.bind(value)+") ESCAPE '\\'", nil
	case OpIn, OpNotIn:
		if len(f.Values)==0 || len(f.Values)>200 { return "", fmt.Errorf("%w: IN requires 1 to 200 values", ErrInvalidQuery) }
		marks:=make([]string,len(f.Values)); for i,v:=range f.Values { if v==nil || !scalarValue(v) { return "", fmt.Errorf("%w: IN values must be scalar and non-null",ErrInvalidQuery) }; marks[i]=s.bind(v) }
		op:=" IN "; if f.Operator==OpNotIn { op=" NOT IN " }
		return column+op+"("+strings.Join(marks,", ")+")",nil
	case OpIsNull: return column+" IS NULL",nil
	case OpNotNull: return column+" IS NOT NULL",nil
	case OpBetween:
		if len(f.Values)!=2 || f.Values[0]==nil || f.Values[1]==nil || !scalarValue(f.Values[0]) || !scalarValue(f.Values[1]) { return "",fmt.Errorf("%w: BETWEEN requires exactly two values",ErrInvalidQuery) }
		return column+" BETWEEN "+s.bind(f.Values[0])+" AND "+s.bind(f.Values[1]),nil
	default: return "",fmt.Errorf("%w: unknown filter operator %q",ErrUnsupported,f.Operator)
	}
}

func (s *compileState) bind(value any) string {
	s.args=append(s.args,value)
	if s.compiler.dialect==Postgres { return fmt.Sprintf("$%d",len(s.args)) }
	return "?"
}


func (s *compileState) isTextField(path string) bool {
	parts := strings.Split(path, ".")
	var def metadata.Definition
	fieldName := path
	if len(parts) == 1 {
		def = s.base
	} else if len(parts) == 2 {
		link, ok := findField(s.base, parts[0])
		if !ok || link.Fieldtype != "Link" { return false }
		target, ok := link.Options.(string)
		if !ok { return false }
		def, ok = s.related[target]
		if !ok { return false }
		fieldName = parts[1]
	} else {
		return false
	}
	switch fieldName {
	case "name", "owner":
		return true
	case "created_at", "updated_at", "revision", "docstatus":
		return false
	}
	field, ok := findField(def, fieldName)
	if !ok { return false }
	switch field.Fieldtype {
	case "Data", "SmallText", "Text", "Link", "Select":
		return true
	default:
		return false
	}
}

func scalarValue(value any) bool {
	switch value.(type) {
	case string, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	default:
		return false
	}
}

func findField(def metadata.Definition, name string) (metadata.Field,bool) {
	for _, field := range def.Fields { if field.Fieldname==name { return field,true } }
	return metadata.Field{},false
}
func quoteIdentifier(value string) string { return `"`+strings.ReplaceAll(value,`"`,`""`)+`"` }
func quoteAlias(value string) string { return quoteIdentifier(value) }

package query

import (
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

func testDefinitions() (metadata.Definition,map[string]metadata.Definition) {
	base:=metadata.Normalize(metadata.Definition{Name:"SalesInvoice",Module:"Accounts",Fields:[]metadata.Field{
		{Fieldname:"customer",Label:"Customer",Fieldtype:"Link",Options:"Customer"},
		{Fieldname:"amount",Label:"Amount",Fieldtype:"Currency"},
		{Fieldname:"status",Label:"Status",Fieldtype:"Select",Options:[]string{"Open","Paid"},InListView:true},
	}})
	customer:=metadata.Normalize(metadata.Definition{Name:"Customer",Module:"CRM",Fields:[]metadata.Field{
		{Fieldname:"customer_name",Label:"Customer Name",Fieldtype:"Data"},
	}})
	return base,map[string]metadata.Definition{"Customer":customer}
}

func TestCompileUsesBoundParametersAndMetadataIdentifiers(t *testing.T) {
	def,related:=testDefinitions()
	compiler,_:=NewCompiler(Postgres)
	got,err:=compiler.Compile(def,related,Request{
		Fields:[]string{"name","customer.customer_name","amount"},
		Filters:[]Filter{{Field:"amount",Operator:OpGreaterEq,Value:1000},{Field:"status",Operator:OpIn,Values:[]any{"Open","Paid"}}},
		Sort:[]Sort{{Field:"customer.customer_name"},{Field:"amount",Desc:true}},
		Limit:25,Offset:50,
	})
	if err!=nil { t.Fatal(err) }
	for _,part:=range []string{"LEFT JOIN","$1","$2","$3","LIMIT $4 OFFSET $5","ORDER BY"} {
		if !strings.Contains(got.SQL,part) { t.Fatalf("SQL missing %q: %s",part,got.SQL) }
	}
	if len(got.Args)!=5 { t.Fatalf("expected 5 args, got %d",len(got.Args)) }
	if got.Args[0]!=1000 || got.Args[1]!="Open" || got.Args[2]!="Paid" { t.Fatalf("unexpected args: %#v",got.Args) }
}

func TestCompileRejectsUnknownFieldsAndUnsafeSort(t *testing.T) {
	def,related:=testDefinitions()
	compiler,_:=NewCompiler(SQLite)
	for _,request:=range []Request{
		{Fields:[]string{"name; DROP TABLE documents"}},
		{Sort:[]Sort{{Field:"missing"}}},
		{Filters:[]Filter{{Field:"amount",Operator:Operator("raw_sql"),Value:"1=1"}}},
	} {
		if _,err:=compiler.Compile(def,related,request); err==nil { t.Fatalf("expected invalid query for %#v",request) }
	}
}

func TestCompileNestedFiltersAndCount(t *testing.T) {
	def,related:=testDefinitions()
	compiler,_:=NewCompiler(SQLite)
	got,err:=compiler.CompileCount(def,related,Request{Filters:[]Filter{{Or:[]Filter{
		{Field:"status",Operator:OpEqual,Value:"Open"},
		{Field:"amount",Operator:OpBetween,Values:[]any{10,20}},
	}}}})
	if err!=nil { t.Fatal(err) }
	if !strings.Contains(got.SQL,"COUNT(*)") || !strings.Contains(got.SQL," OR ") { t.Fatalf("unexpected count query: %s",got.SQL) }
	if len(got.Args)!=3 { t.Fatalf("expected 3 args, got %d",len(got.Args)) }
}

func TestCompileGroupedAggregatesAndGroupCount(t *testing.T) {
	def, related := testDefinitions()
	compiler, _ := NewCompiler(SQLite)
	request := Request{
		GroupBy: []string{"status"},
		Aggregates: []Aggregate{
			{Field: "amount", Function: "SUM", Alias: "total_amount"},
			{Field: "*", Function: "COUNT", Alias: "invoice_count"},
		},
		Filters: []Filter{{Field: "amount", Operator: OpGreater, Value: 0}},
	}
	got, err := compiler.Compile(def, related, request)
	if err != nil { t.Fatal(err) }
	for _, part := range []string{"GROUP BY", "SUM(", "COUNT(*)", "total_amount", "invoice_count"} {
		if !strings.Contains(got.SQL, part) { t.Fatalf("SQL missing %q: %s", part, got.SQL) }
	}
	count, err := compiler.CompileCount(def, related, request)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(count.SQL, "SELECT COUNT(*) FROM (SELECT 1") || !strings.Contains(count.SQL, "GROUP BY") {
		t.Fatalf("group count must count result groups: %s", count.SQL)
	}
	if len(count.Args) != 1 || count.Args[0] != 0 { t.Fatalf("unexpected count args: %#v", count.Args) }
}

func TestCompileRejectsInvalidAggregate(t *testing.T) {
	def, related := testDefinitions()
	compiler, _ := NewCompiler(SQLite)
	for _, request := range []Request{
		{Aggregates: []Aggregate{{Field: "status", Function: "SUM"}}},
		{Aggregates: []Aggregate{{Field: "amount", Function: "MEDIAN"}}},
		{GroupBy: []string{"status"}},
		{Fields: []string{"name"}, Aggregates: []Aggregate{{Field: "*", Function: "COUNT"}}},
	} {
		if _, err := compiler.Compile(def, related, request); err == nil {
			t.Fatalf("expected invalid aggregate query: %#v", request)
		}
	}
}

func TestCompileSortOnlyRelatedFieldAddsJoinAndStableTieBreaker(t *testing.T) {
	def, related := testDefinitions()
	compiler, _ := NewCompiler(SQLite)
	got, err := compiler.Compile(def, related, Request{
		Fields: []string{"name"},
		Sort: []Sort{{Field: "customer.customer_name", Desc: true}},
		Limit: 25,
	})
	if err != nil { t.Fatal(err) }
	if !strings.Contains(got.SQL, "LEFT JOIN") || !strings.Contains(got.SQL, "ORDER BY j1.") {
		t.Fatalf("related sort must add its join before SQL rendering: %s", got.SQL)
	}
	if !strings.Contains(got.SQL, "\"name\" ASC") {
		t.Fatalf("sort must include deterministic name tie-breaker: %s", got.SQL)
	}
}

func TestCompileNestedMixedFilterGroups(t *testing.T) {
	def, related := testDefinitions()
	compiler, _ := NewCompiler(Postgres)
	request := Request{Fields: []string{"name"}, Filters: []Filter{
		{And: []Filter{
			{Field: "status", Operator: OpEqual, Value: "Open"},
			{Or: []Filter{
				{Field: "amount", Operator: OpGreater, Value: 100},
				{Field: "amount", Operator: OpBetween, Values: []any{10, 20}},
			}},
		}},
		{Field: "status", Operator: OpNotEqual, Value: "Paid"},
	}}
	got, err := compiler.Compile(def, related, request)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(got.SQL, " AND ") || !strings.Contains(got.SQL, " OR ") {
		t.Fatalf("expected nested AND/OR predicates: %s", got.SQL)
	}
	if len(got.Args) != 7 { t.Fatalf("expected 5 filter arguments plus limit and offset, got %#v", got.Args) }
}

func TestCompileGroupedSortAllowsOnlyGroupFieldsAndAggregateAliases(t *testing.T) {
	def, related := testDefinitions()
	compiler, _ := NewCompiler(SQLite)
	request := Request{
		GroupBy: []string{"status"},
		Aggregates: []Aggregate{{Field: "amount", Function: "SUM", Alias: "total_amount"}},
		Sort: []Sort{{Field: "total_amount", Desc: true}},
	}
	got, err := compiler.Compile(def, related, request)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(got.SQL, "ORDER BY \"total_amount\" DESC") {
		t.Fatalf("aggregate alias sort missing: %s", got.SQL)
	}
	request.Sort = []Sort{{Field: "amount", Desc: true}}
	if _, err := compiler.Compile(def, related, request); err == nil {
		t.Fatal("expected rejection of ungrouped, non-aggregate sort field")
	}
}

func TestCompileGroupedSortSupportsDefaultCountAllAlias(t *testing.T) {
	def, related := testDefinitions()
	compiler, _ := NewCompiler(SQLite)
	request := Request{
		GroupBy: []string{"status"},
		Aggregates: []Aggregate{{Field: "*", Function: "COUNT"}},
		Sort: []Sort{{Field: "count_all", Desc: true}},
	}
	got, err := compiler.Compile(def, related, request)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(got.SQL, "COUNT(*) AS \"count_all\"") || !strings.Contains(got.SQL, "ORDER BY \"count_all\" DESC") {
		t.Fatalf("default COUNT(*) alias should be stable and sortable: %s", got.SQL)
	}
}

func TestCompileUngroupedAggregateSortUsesOnlyAggregateAlias(t *testing.T) {
	def, related := testDefinitions()
	compiler, _ := NewCompiler(SQLite)
	request := Request{Aggregates: []Aggregate{{Field: "amount", Function: "SUM", Alias: "total_amount"}}}
	got, err := compiler.Compile(def, related, request)
	if err != nil { t.Fatal(err) }
	if strings.Contains(got.SQL, "ORDER BY") {
		t.Fatalf("single-row aggregate should not sort by a document field: %s", got.SQL)
	}
	request.Sort = []Sort{{Field: "total_amount", Desc: true}}
	got, err = compiler.Compile(def, related, request)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(got.SQL, "ORDER BY \"total_amount\" DESC") {
		t.Fatalf("aggregate alias sort missing: %s", got.SQL)
	}
	request.Sort = []Sort{{Field: "amount", Desc: true}}
	if _, err := compiler.Compile(def, related, request); err == nil {
		t.Fatal("expected rejection of raw document field sort for an aggregate query")
	}
}

package query

import (
	"reflect"
	"strings"
	"testing"
)

func TestCompileNestedFiltersAndPostgresPlaceholders(t *testing.T) {
	result, err := New(Postgres).
		Select("name", "customer.name").
		From("sales_invoice").
		Where("docstatus", Equal, 1).
		WhereGroup(func(q *Builder) {
			q.Where("status", Equal, "Open").
				OrWhere("status", Equal, "Pending")
		}).
		OrderBy("created_at", Desc).
		Limit(20).
		Offset(40).
		Compile()
	if err != nil {
		t.Fatal(err)
	}
	want := `SELECT "name", "customer"."name" FROM "sales_invoice" WHERE "docstatus" = $1 AND ("status" = $2 OR "status" = $3) ORDER BY "created_at" DESC LIMIT $4 OFFSET $5`
	if result.SQL != want {
		t.Fatalf("SQL mismatch\n got: %s\nwant: %s", result.SQL, want)
	}
	if !reflect.DeepEqual(result.Args, []any{1, "Open", "Pending", 20, 40}) {
		t.Fatalf("unexpected args: %#v", result.Args)
	}
}

func TestCompileOperatorsAndSQLitePlaceholders(t *testing.T) {
	result, err := New(SQLite).
		Select("*").
		From("customer").
		Where("age", GreaterEqual, 18).
		Where("status", In, []any{"Active", "Prospect"}).
		Where("deleted_at", IsNull, nil).
		Compile()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.SQL, `"age" >= ?`) ||
		!strings.Contains(result.SQL, `"status" IN (?, ?)`) ||
		!strings.Contains(result.SQL, `"deleted_at" IS NULL`) {
		t.Fatalf("unexpected SQL: %s", result.SQL)
	}
	if !reflect.DeepEqual(result.Args, []any{18, "Active", "Prospect"}) {
		t.Fatalf("unexpected args: %#v", result.Args)
	}
}

func TestCompileBetweenJoinGroupHaving(t *testing.T) {
	result, err := New(SQLite).
		Select("customer_id", "total").
		From("invoice").
		LeftJoin("customer", "invoice.customer_id", "customer.id").
		Where("posting_date", Between, []any{"2026-01-01", "2026-12-31"}).
		GroupBy("customer_id", "total").
		Having("total", GreaterThan, 1000).
		Compile()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.SQL, `LEFT JOIN "customer" ON "invoice"."customer_id" = "customer"."id"`) ||
		!strings.Contains(result.SQL, `GROUP BY "customer_id", "total" HAVING "total" > ?`) {
		t.Fatalf("unexpected SQL: %s", result.SQL)
	}
	if len(result.Args) != 3 {
		t.Fatalf("expected three bound values, got %#v", result.Args)
	}
}

func TestCompileRejectsUnsafeIdentifiersAndOperators(t *testing.T) {
	tests := []struct {
		name  string
		build func() *Builder
	}{
		{"identifier injection", func() *Builder { return New(SQLite).From("customer; DROP TABLE customer") }},
		{"operator injection", func() *Builder { return New(SQLite).From("customer").Where("name", Operator("= 1; DROP TABLE x"), "x") }},
		{"invalid direction", func() *Builder { return New(SQLite).From("customer").OrderBy("name", Direction("DESC; DROP")) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := test.build().Compile(); err == nil {
				t.Fatal("expected invalid query to be rejected")
			}
		})
	}
}

func TestCompileEmptyInIsAlwaysFalse(t *testing.T) {
	result, err := New(SQLite).From("customer").Where("id", In, []any{}).Compile()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.SQL, "1 = 0") || len(result.Args) != 0 {
		t.Fatalf("unexpected empty IN compilation: %#v", result)
	}
}

func TestCompileAggregateProjection(t *testing.T) {
	result, err := New(Postgres).
		Select("customer_id").
		CountAll("invoice_count").
		From("sales_invoice").
		GroupBy("customer_id").
		Having("grand_total", GreaterThan, 1000).
		Compile()
	if err != nil {
		t.Fatal(err)
	}
	want := `SELECT "customer_id", COUNT(*) AS "invoice_count" FROM "sales_invoice" GROUP BY "customer_id" HAVING "grand_total" > $1`
	if result.SQL != want {
		t.Fatalf("SQL mismatch\n got: %s\nwant: %s", result.SQL, want)
	}
	if !reflect.DeepEqual(result.Args, []any{1000}) {
		t.Fatalf("unexpected args: %#v", result.Args)
	}
}

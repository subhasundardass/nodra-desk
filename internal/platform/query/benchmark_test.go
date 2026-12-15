package query

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	platformschema "github.com/incurl/nodra-desk/internal/platform/schema"
	_ "modernc.org/sqlite"
)

func BenchmarkCompilerNestedFiltersAndRelatedSort(b *testing.B) {
	def, related := testDefinitions()
	compiler, err := NewCompiler(Postgres)
	if err != nil { b.Fatal(err) }
	request := Request{
		Fields: []string{"name", "customer.customer_name", "amount", "status"},
		Filters: []Filter{
			{And: []Filter{
				{Field: "status", Operator: OpEqual, Value: "Open"},
				{Or: []Filter{
					{Field: "amount", Operator: OpGreaterEq, Value: 1000},
					{Field: "amount", Operator: OpBetween, Values: []any{100, 999}},
				}},
			}},
		},
		Sort: []Sort{{Field: "customer.customer_name"}, {Field: "amount", Desc: true}},
		Limit: 100,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := compiler.Compile(def, related, request); err != nil { b.Fatal(err) }
	}
}

func BenchmarkExecutorList10K(b *testing.B) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:query-benchmark?mode=memory&cache=shared")
	if err != nil { b.Fatal(err) }
	defer db.Close()
	db.SetMaxOpenConns(1)

	def := metadata.Normalize(metadata.Definition{Name: "SalesInvoice", Module: "Accounts", Fields: []metadata.Field{
		{Fieldname: "status", Label: "Status", Fieldtype: "Select", Options: []string{"Open", "Paid"}},
		{Fieldname: "amount", Label: "Amount", Fieldtype: "Currency"},
	}})
	statusColumn := platformschema.ColumnName(def.Fields[0].FieldID)
	amountColumn := platformschema.ColumnName(def.Fields[1].FieldID)
	create := fmt.Sprintf("CREATE TABLE tbl_salesinvoice (name TEXT PRIMARY KEY, %q TEXT NOT NULL, %q NUMERIC NOT NULL)", statusColumn, amountColumn)
	if _, err := db.ExecContext(ctx, create); err != nil { b.Fatal(err) }
	insert, err := db.PrepareContext(ctx, fmt.Sprintf("INSERT INTO tbl_salesinvoice (name,%q,%q) VALUES (?,?,?)", statusColumn, amountColumn))
	if err != nil { b.Fatal(err) }
	tx, err := db.BeginTx(ctx, nil)
	if err != nil { b.Fatal(err) }
	for i := 0; i < 10000; i++ {
		status := "Open"
		if i%4 == 0 { status = "Paid" }
		if _, err := tx.StmtContext(ctx, insert).ExecContext(ctx, fmt.Sprintf("INV-%05d", i), status, i*125); err != nil { b.Fatal(err) }
	}
	if err := tx.Commit(); err != nil { b.Fatal(err) }
	_ = insert.Close()
	index := fmt.Sprintf("CREATE INDEX idx_salesinvoice_status_amount_name ON tbl_salesinvoice (%q, %q DESC, name ASC)", statusColumn, amountColumn)
	if _, err := db.ExecContext(ctx, index); err != nil { b.Fatal(err) }

	compiler, err := NewCompiler(SQLite)
	if err != nil { b.Fatal(err) }
	executor, err := NewExecutor(db, compiler)
	if err != nil { b.Fatal(err) }
	request := Request{
		Fields: []string{"name", "status", "amount"},
		Filters: []Filter{{Field: "status", Operator: OpEqual, Value: "Open"}},
		Sort: []Sort{{Field: "amount", Desc: true}},
		Limit: 50,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := executor.List(ctx, def, nil, request); err != nil { b.Fatal(err) }
	}
}

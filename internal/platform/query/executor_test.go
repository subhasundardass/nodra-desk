package query

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	_ "modernc.org/sqlite"
)

func TestExecutorListsAcrossMetadataLink(t *testing.T) {
	ctx:=context.Background()
	db,err:=sql.Open("sqlite","file:"+t.Name()+"?mode=memory&cache=shared")
	if err!=nil { t.Fatal(err) }
	defer db.Close()
	base:=metadata.Normalize(metadata.Definition{Name:"SalesInvoice",Module:"Accounts",Fields:[]metadata.Field{
		{Fieldname:"customer",Label:"Customer",Fieldtype:"Link",Options:"Customer"},
		{Fieldname:"amount",Label:"Amount",Fieldtype:"Currency"},
		{Fieldname:"status",Label:"Status",Fieldtype:"Select",Options:[]string{"Open","Paid"}},
	}})
	customer:=metadata.Normalize(metadata.Definition{Name:"Customer",Module:"CRM",Fields:[]metadata.Field{
		{Fieldname:"customer_name",Label:"Customer Name",Fieldtype:"Data"},
	}})
	var customerLink,amount,status,customerName string
	for _,f:=range base.Fields { switch f.Fieldname { case "customer": customerLink="f_"+f.FieldID; case "amount": amount="f_"+f.FieldID; case "status": status="f_"+f.FieldID } }
	customerName="f_"+customer.Fields[0].FieldID
	statements:=[]string{
		fmt.Sprintf("CREATE TABLE tbl_customer (name TEXT PRIMARY KEY, %q TEXT)",customerName),
		fmt.Sprintf("CREATE TABLE tbl_salesinvoice (name TEXT PRIMARY KEY, %q TEXT, %q NUMERIC, %q TEXT)",customerLink,amount,status),
	}
	for _,statement:=range statements { if _,err:=db.ExecContext(ctx,statement); err!=nil { t.Fatal(err) } }
	if _,err:=db.ExecContext(ctx,fmt.Sprintf("INSERT INTO tbl_customer (name,%q) VALUES (?,?)",customerName),"CUS-1","Acme Tea"); err!=nil { t.Fatal(err) }
	if _,err:=db.ExecContext(ctx,fmt.Sprintf("INSERT INTO tbl_salesinvoice (name,%q,%q,%q) VALUES (?,?,?,?)",customerLink,amount,status),"INV-1","CUS-1",1250,"Open"); err!=nil { t.Fatal(err) }
	if _,err:=db.ExecContext(ctx,fmt.Sprintf("INSERT INTO tbl_salesinvoice (name,%q,%q,%q) VALUES (?,?,?,?)",customerLink,amount,status),"INV-2","CUS-1",50,"Paid"); err!=nil { t.Fatal(err) }

	compiler,err:=NewCompiler(SQLite); if err!=nil { t.Fatal(err) }
	executor,err:=NewExecutor(db,compiler); if err!=nil { t.Fatal(err) }
	result,err:=executor.List(ctx,base,map[string]metadata.Definition{"Customer":customer},Request{
		Fields:[]string{"name","customer.customer_name","amount","status"},
		Filters:[]Filter{
			{Field:"customer.customer_name",Operator:OpContains,Value:"Acme"},
			{Field:"amount",Operator:OpGreaterEq,Value:100},
		},
		Sort:[]Sort{{Field:"amount",Desc:true}},Limit:10,
	})
	if err!=nil { t.Fatal(err) }
	if result.Total!=1 || len(result.Rows)!=1 { t.Fatalf("unexpected result: %#v",result) }
	if result.Rows[0]["name"]!="INV-1" || result.Rows[0]["customer.customer_name"]!="Acme Tea" { t.Fatalf("unexpected row: %#v",result.Rows[0]) }
}

func TestExecutorPaginationIsStableWhenSortValuesTie(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	def := metadata.Normalize(metadata.Definition{Name: "SalesInvoice", Module: "Accounts", Fields: []metadata.Field{
		{Fieldname: "amount", Label: "Amount", Fieldtype: "Currency"},
	}})
	amountColumn := "f_" + def.Fields[0].FieldID
	if _, err := db.ExecContext(ctx, fmt.Sprintf("CREATE TABLE tbl_salesinvoice (name TEXT PRIMARY KEY, %q NUMERIC)", amountColumn)); err != nil { t.Fatal(err) }
	for _, name := range []string{"INV-3", "INV-1", "INV-2"} {
		if _, err := db.ExecContext(ctx, fmt.Sprintf("INSERT INTO tbl_salesinvoice (name,%q) VALUES (?,?)", amountColumn), name, 100); err != nil { t.Fatal(err) }
	}
	compiler, _ := NewCompiler(SQLite)
	executor, _ := NewExecutor(db, compiler)
	request := Request{Fields: []string{"name", "amount"}, Sort: []Sort{{Field: "amount", Desc: true}}, Limit: 1}
	var names []string
	for offset := 0; offset < 3; offset++ {
		request.Offset = offset
		result, err := executor.List(ctx, def, nil, request)
		if err != nil { t.Fatal(err) }
		if len(result.Rows) != 1 { t.Fatalf("expected one row at offset %d, got %#v", offset, result.Rows) }
		names = append(names, result.Rows[0]["name"].(string))
	}
	want := []string{"INV-1", "INV-2", "INV-3"}
	for i := range want { if names[i] != want[i] { t.Fatalf("unstable page order: got %v, want %v", names, want) } }
}

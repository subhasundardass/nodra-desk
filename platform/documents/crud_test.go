package documents

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestDocumentCRUDAndLinkLookup(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE tbl_contact (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		revision INTEGER NOT NULL DEFAULT 1,
		docstatus INTEGER NOT NULL DEFAULT 0,
		full_name TEXT,
		age INTEGER,
		profile JSON,
		active BOOLEAN
	)`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	definition := metadata.Definition{
		Name:   "Contact",
		Module: "CRM",
		Fields: []metadata.Field{
			{Fieldname: "full_name", Label: "Full Name", Fieldtype: "Data"},
			{Fieldname: "age", Label: "Age", Fieldtype: "Int"},
			{Fieldname: "profile", Label: "Profile", Fieldtype: "JSON"},
			{Fieldname: "active", Label: "Active", Fieldtype: "Check"},
		},
		TitleField:   "full_name",
		SearchFields: []string{"full_name"},
	}
	document := Document{
		Name:    "CONTACT-001",
		DocType: "Contact",
		Owner:   "admin",
		Values: map[string]any{
			"full_name": "Ada Lovelace",
			"age":       36,
			"profile":   map[string]any{"city": "London"},
			"active":    true,
		},
	}
	if err := repo.Create(ctx, definition, document); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := repo.Get(ctx, definition, document.Name)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Values["full_name"] != "Ada Lovelace" {
		t.Fatalf("unexpected values: %#v", got.Values)
	}
	if got.Revision != 1 {
		t.Fatalf("expected revision 1, got %d", got.Revision)
	}
	if got.Values["active"] != true {
		t.Fatalf("expected active boolean true, got %#v", got.Values["active"])
	}

	got.Values["full_name"] = "Augusta Ada King"
	if err := repo.Update(ctx, definition, got); err != nil {
		t.Fatalf("update: %v", err)
	}
	updated, err := repo.Get(ctx, definition, document.Name)
	if err != nil {
		t.Fatalf("get updated: %v", err)
	}
	if updated.Revision != 2 {
		t.Fatalf("expected revision 2, got %d", updated.Revision)
	}
	if updated.Values["full_name"] != "Augusta Ada King" {
		t.Fatalf("unexpected updated values: %#v", updated.Values)
	}

	stale := got
	if err := repo.Update(ctx, definition, stale); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("expected revision conflict, got %v", err)
	}

	options, err := repo.SearchLinkOptions(ctx, definition, "augusta", 10)
	if err != nil {
		t.Fatalf("link lookup: %v", err)
	}
	if len(options) != 1 || options[0].Value != document.Name || options[0].Label != "Augusta Ada King" {
		t.Fatalf("unexpected link options: %#v", options)
	}

	if err := repo.Delete(ctx, definition, document.Name); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.Get(ctx, definition, document.Name); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found after delete, got %v", err)
	}
}

func TestPhysicalChildRowsFollowParentCRUD(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE tbl_order (
		id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, owner TEXT,
		created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL,
		revision INTEGER NOT NULL DEFAULT 1, docstatus INTEGER NOT NULL DEFAULT 0, customer TEXT
	);
	CREATE TABLE tbl_orderitem (
		id INTEGER PRIMARY KEY AUTOINCREMENT, parent_id INTEGER NOT NULL,
		parent_field TEXT NOT NULL, idx INTEGER NOT NULL, item_code TEXT, qty INTEGER,
		UNIQUE(parent_id, parent_field, idx)
	);`)
	if err != nil { t.Fatal(err) }
	repo := NewRepository(db, "sqlite")
	parent := metadata.Definition{Name:"Order", Module:"Sales", Fields:[]metadata.Field{
		{Fieldname:"customer", Label:"Customer", Fieldtype:"Data"},
		{Fieldname:"items", Label:"Items", Fieldtype:"Table", Options:"OrderItem"},
	}}
	child := metadata.Definition{Name:"OrderItem", Module:"Sales", IsChild:true, Fields:[]metadata.Field{
		{Fieldname:"item_code", Label:"Item Code", Fieldtype:"Data", Required:true},
		{Fieldname:"qty", Label:"Quantity", Fieldtype:"Int"},
	}}
	children := map[string]metadata.Definition{"OrderItem":child}
	doc := Document{DocType:"Order", Name:"ORD-001", Values:map[string]any{
		"customer":"Buyer A",
		"items":[]any{
			map[string]any{"item_code":"TEA-001","qty":2},
			map[string]any{"item_code":"TEA-002","qty":5},
		},
	}}
	if err := repo.Create(ctx,parent,doc,children); err != nil { t.Fatalf("create parent with children: %v",err) }
	got, err := repo.Get(ctx,parent,doc.Name,children)
	if err != nil { t.Fatalf("get parent with children: %v",err) }
	rows, ok := got.Values["items"].([]any)
	if !ok || len(rows)!=2 { t.Fatalf("child rows = %#v",got.Values["items"]) }
	first := rows[0].(map[string]any)
	if first["item_code"]!="TEA-001" || asInt(first["qty"])!=2 { t.Fatalf("first child row = %#v",first) }

	got.Values["items"]=[]any{map[string]any{"item_code":"TEA-003","qty":7}}
	if err := repo.Update(ctx,parent,got,children); err != nil { t.Fatalf("update child rows: %v",err) }
	updated, err := repo.Get(ctx,parent,doc.Name,children)
	if err != nil { t.Fatal(err) }
	updatedRows := updated.Values["items"].([]any)
	if len(updatedRows)!=1 || updatedRows[0].(map[string]any)["item_code"]!="TEA-003" { t.Fatalf("updated child rows = %#v",updated.Values["items"]) }

	if err := repo.Delete(ctx,parent,doc.Name,children); err != nil { t.Fatalf("delete parent with children: %v",err) }
	var count int
	if err := db.QueryRowContext(ctx,"SELECT COUNT(*) FROM tbl_orderitem").Scan(&count); err != nil { t.Fatal(err) }
	if count != 0 { t.Fatalf("orphan child rows remain: %d",count) }
}

func TestPhysicalChildRowsRollbackWhenChildInsertFails(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE tbl_order (
		id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, owner TEXT,
		created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL,
		revision INTEGER NOT NULL DEFAULT 1, docstatus INTEGER NOT NULL DEFAULT 0, customer TEXT
	);
	CREATE TABLE tbl_orderitem (
		id INTEGER PRIMARY KEY AUTOINCREMENT, parent_id INTEGER NOT NULL,
		parent_field TEXT NOT NULL, idx INTEGER NOT NULL, item_code TEXT NOT NULL
	);`)
	if err != nil { t.Fatal(err) }
	repo := NewRepository(db,"sqlite")
	parent := metadata.Definition{Name:"Order",Module:"Sales",Fields:[]metadata.Field{
		{Fieldname:"customer",Label:"Customer",Fieldtype:"Data"},
		{Fieldname:"items",Label:"Items",Fieldtype:"Table",Options:"OrderItem"},
	}}
	child := metadata.Definition{Name:"OrderItem",Module:"Sales",IsChild:true,Fields:[]metadata.Field{
		{Fieldname:"item_code",Label:"Item Code",Fieldtype:"Data",Required:true},
	}}
	err = repo.Create(ctx,parent,Document{DocType:"Order",Name:"ORD-FAIL",Values:map[string]any{
		"items":[]any{map[string]any{}},
	}},map[string]metadata.Definition{"OrderItem":child})
	if err == nil { t.Fatal("expected required child column insert to fail") }
	var count int
	if err := db.QueryRowContext(ctx,"SELECT COUNT(*) FROM tbl_order").Scan(&count); err != nil { t.Fatal(err) }
	if count != 0 { t.Fatalf("parent insert was not rolled back: %d",count) }
}


func TestUpdateWithTransactionRollsBackDocumentAndSideEffects(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE tbl_contact (
		id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, owner TEXT,
		created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL,
		revision INTEGER NOT NULL DEFAULT 1, docstatus INTEGER NOT NULL DEFAULT 0,
		full_name TEXT
	);
	CREATE TABLE ledger_side_effect (id INTEGER PRIMARY KEY AUTOINCREMENT, value TEXT);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	definition := metadata.Definition{Name: "Contact", Module: "CRM", Fields: []metadata.Field{
		{Fieldname: "full_name", Label: "Full Name", Fieldtype: "Data"},
	}}
	document := Document{DocType: "Contact", Name: "CONTACT-TX", Values: map[string]any{"full_name": "Before"}}
	if err := repo.Create(ctx, definition, document); err != nil {
		t.Fatalf("create document: %v", err)
	}
	document, err = repo.Get(ctx, definition, document.Name)
	if err != nil {
		t.Fatalf("get document: %v", err)
	}
	document.Values["full_name"] = "After"

	expectedErr := errors.New("ledger posting rejected")
	err = repo.UpdateWithTransaction(ctx, definition, document, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO ledger_side_effect(value) VALUES (?)", "posted"); err != nil {
			return err
		}
		return expectedErr
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("UpdateWithTransaction() error = %v, want %v", err, expectedErr)
	}

	saved, err := repo.Get(ctx, definition, document.Name)
	if err != nil {
		t.Fatalf("get rolled-back document: %v", err)
	}
	if saved.Values["full_name"] != "Before" {
		t.Fatalf("document value = %v, want rollback to Before", saved.Values["full_name"])
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ledger_side_effect").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("transaction side effects = %d, want 0 after rollback", count)
	}
}

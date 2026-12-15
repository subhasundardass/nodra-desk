package documents

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/schema"
	_ "modernc.org/sqlite"
)

type testMetadata struct { definitions map[string]metadata.VersionedDefinition }
func (m testMetadata) GetPublished(name string) (metadata.VersionedDefinition, error) {
	item, ok := m.definitions[name]; if !ok { return metadata.VersionedDefinition{}, metadata.ErrNotFound }; return item, nil
}
func (m testMetadata) ListPublished() []metadata.VersionedDefinition {
	items:=make([]metadata.VersionedDefinition,0,len(m.definitions)); for _, item:=range m.definitions { items=append(items,item) }; return items
}

func newRepositoryTest(t *testing.T, withChildren bool) (*Repository, *sql.DB) {
	t.Helper()
	ctx:=context.Background()
	db,err:=sql.Open("sqlite","file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err!=nil { t.Fatal(err) }
	db.SetMaxOpenConns(1)
	t.Cleanup(func(){ _=db.Close() })
	definition:=metadata.Definition{Name:"Invoice",Module:"Accounts",Fields:[]metadata.Field{{FieldID:"total",Fieldname:"total",Label:"Total",Fieldtype:"Currency"}}}
	definitions:=map[string]metadata.VersionedDefinition{"Invoice":{Definition:metadata.Normalize(definition)}}
	if withChildren {
		definition.Fields=append(definition.Fields,metadata.Field{FieldID:"items",Fieldname:"items",Label:"Items",Fieldtype:"Table",Options:"InvoiceItem"})
		definitions["Invoice"]=metadata.VersionedDefinition{Definition:metadata.Normalize(definition)}
		child:=metadata.Definition{Name:"InvoiceItem",Module:"Accounts",IsChild:true,Fields:[]metadata.Field{
			{FieldID:"sku",Fieldname:"sku",Label:"SKU",Fieldtype:"Data"},
			{FieldID:"qty",Fieldname:"qty",Label:"Quantity",Fieldtype:"Int"},
		}}
		definitions["InvoiceItem"]=metadata.VersionedDefinition{Definition:metadata.Normalize(child)}
	}
	if _,err:=db.ExecContext(ctx,`CREATE TABLE tbl_invoice (
		id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, owner TEXT,
		created_at TEXT NOT NULL, updated_at TEXT NOT NULL, revision INTEGER NOT NULL,
		docstatus INTEGER NOT NULL, f_total NUMERIC
	)`); err!=nil { t.Fatal(err) }
	if withChildren {
		if _,err:=db.ExecContext(ctx,`CREATE TABLE tbl_invoiceitem (
			id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, owner TEXT,
			created_at TEXT NOT NULL, updated_at TEXT NOT NULL, revision INTEGER NOT NULL,
			docstatus INTEGER NOT NULL, parent_doctype TEXT NOT NULL, parent_id INTEGER NOT NULL,
			parent_field TEXT NOT NULL, idx INTEGER NOT NULL, f_sku TEXT, f_qty INTEGER
		)`); err!=nil { t.Fatal(err) }
	}
	if _,err:=db.ExecContext(ctx, "CREATE TABLE tbl_naming_series (series TEXT PRIMARY KEY, current_value BIGINT NOT NULL)"); err!=nil { t.Fatal(err) }
	repo:=NewRepository(db,testMetadata{definitions:definitions},schema.SQLiteDialect{})
	return repo,db
}

func TestRepositoryUpdateUsesOptimisticRevision(t *testing.T) {
	ctx:=context.Background(); repo,_:=newRepositoryTest(t,false)
	doc:=NewDocument("Invoice",map[string]any{"total":100}); doc.Name="INV-001"
	if err:=repo.Create(ctx,doc); err!=nil { t.Fatal(err) }
	first,err:=repo.Get(ctx,"Invoice","INV-001"); if err!=nil { t.Fatal(err) }
	stale:=first
	first.Values["total"]=125
	if err:=repo.Update(ctx,first); err!=nil { t.Fatal(err) }
	stale.Values["total"]=150
	if err:=repo.Update(ctx,stale); !errors.Is(err,ErrConflict) { t.Fatalf("expected revision conflict, got %v",err) }
	current,err:=repo.Get(ctx,"Invoice","INV-001"); if err!=nil { t.Fatal(err) }
	if current.Revision!=2 { t.Fatalf("expected revision 2, got %d",current.Revision) }
	if current.Values["total"]!=float64(125) && current.Values["total"]!=int64(125) { t.Fatalf("stale update overwrote value: %#v",current.Values["total"]) }
}

func TestRepositoryListPaginatesAndCounts(t *testing.T) {
	ctx:=context.Background(); repo,_:=newRepositoryTest(t,false)
	for _,name:=range []string{"INV-001","INV-002","CRN-001"} {
		doc:=NewDocument("Invoice",map[string]any{"total":10}); doc.Name=name
		if err:=repo.Create(ctx,doc); err!=nil { t.Fatal(err) }
	}
	status:=DocStatusDraft
	items,total,err:=repo.List(ctx,"Invoice",ListOptions{Limit:1,Offset:1,Search:"INV",DocStatus:&status,SortBy:"name"})
	if err!=nil { t.Fatal(err) }
	if total!=2 { t.Fatalf("expected total 2, got %d",total) }
	if len(items)!=1 || items[0].Name!="INV-002" { t.Fatalf("unexpected page: %#v",items) }
}

func TestRepositoryPersistsChildRowsAndReplacesAtomically(t *testing.T) {
	ctx:=context.Background(); repo,_:=newRepositoryTest(t,true)
	doc:=NewDocument("Invoice",map[string]any{"total":42,"items":[]any{
		map[string]any{"sku":"TEA-A","qty":2},map[string]any{"sku":"TEA-B","qty":3},
	}}); doc.Name="INV-CHILD"
	if err:=repo.Create(ctx,doc); err!=nil { t.Fatal(err) }
	got,err:=repo.Get(ctx,"Invoice",doc.Name); if err!=nil { t.Fatal(err) }
	items,ok:=got.Values["items"].([]any); if !ok || len(items)!=2 { t.Fatalf("expected two child rows, got %#v",got.Values["items"]) }
	first:=items[0].(map[string]any); if first["sku"]!="TEA-A" { t.Fatalf("child order was not preserved: %#v",items) }
	got.Values["items"]=[]any{map[string]any{"sku":"TEA-C","qty":9}}
	if err:=repo.Update(ctx,got); err!=nil { t.Fatal(err) }
	updated,err:=repo.Get(ctx,"Invoice",doc.Name); if err!=nil { t.Fatal(err) }
	replaced:=updated.Values["items"].([]any)
	if len(replaced)!=1 || replaced[0].(map[string]any)["sku"]!="TEA-C" { t.Fatalf("child rows were not replaced: %#v",replaced) }
	if err:=repo.Delete(ctx,"Invoice",doc.Name); err!=nil { t.Fatal(err) }
	var childCount int
	if err:=repo.db.QueryRowContext(ctx,"SELECT COUNT(*) FROM tbl_invoiceitem").Scan(&childCount); err!=nil { t.Fatal(err) }
	if childCount!=0 { t.Fatalf("expected child rows to cascade on delete, got %d",childCount) }
}

func TestRepositoryCreateRollsBackParentWhenChildWriteFails(t *testing.T) {
	ctx:=context.Background(); repo,_:=newRepositoryTest(t,true)
	doc:=NewDocument("Invoice",map[string]any{"total":12,"items":[]any{"invalid-child-row"}}); doc.Name="INV-ROLLBACK"
	if err:=repo.Create(ctx,doc); err==nil { t.Fatal("expected invalid child row to fail") }
	if _,err:=repo.Get(ctx,"Invoice",doc.Name); !errors.Is(err,ErrNotFound) { t.Fatalf("parent insert was not rolled back: %v",err) }
}

func TestRepositoryMigratesLegacyDocumentsAndDropsSource(t *testing.T) {
	ctx:=context.Background(); repo,db:=newRepositoryTest(t,false)
	created:=time.Date(2026,12,15,10,0,0,0,time.UTC)
	if _,err:=db.ExecContext(ctx,`CREATE TABLE documents (
		id INTEGER PRIMARY KEY, name TEXT, doctype TEXT, owner TEXT, "values" TEXT,
		docstatus INTEGER, created_at TEXT, updated_at TEXT, revision INTEGER
	)`); err!=nil { t.Fatal(err) }
	if _,err:=db.ExecContext(ctx,`INSERT INTO documents (id,name,doctype,owner,"values",docstatus,created_at,updated_at,revision) VALUES (1,?,?,?,?,?,?,?,?)`,
		"INV-LEGACY","Invoice","operator",`{"total":88}`,1,created.Format(time.RFC3339Nano),created.Format(time.RFC3339Nano),4); err!=nil { t.Fatal(err) }
	if err:=repo.MigrateLegacyDocuments(ctx); err!=nil { t.Fatal(err) }
	if err:=repo.MigrateLegacyDocuments(ctx); err!=nil { t.Fatalf("migration should be idempotent after source removal: %v",err) }
	got,err:=repo.Get(ctx,"Invoice","INV-LEGACY"); if err!=nil { t.Fatal(err) }
	if got.Owner!="operator" || got.DocStatus!=1 || got.Revision!=4 { t.Fatalf("legacy system fields were not preserved: %#v",got) }
	if !got.CreatedAt.Equal(created) || !got.UpdatedAt.Equal(created) { t.Fatalf("legacy timestamps were not preserved: created=%v updated=%v",got.CreatedAt,got.UpdatedAt) }
	if got.Values["total"]!=float64(88) { t.Fatalf("legacy values were not preserved: %#v",got.Values) }
	var exists bool
	if err:=db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='documents')").Scan(&exists); err!=nil { t.Fatal(err) }
	if exists { t.Fatal("legacy documents table should be dropped after verification") }
}

func TestRepositoryDeleteDraftRejectsStaleRevision(t *testing.T) {
	ctx := context.Background()
	repo, db := newRepositoryTest(t, false)
	doc := NewDocument("Invoice", map[string]any{"total": 10})
	doc.Name = "INV-DELETE-CAS"
	if err := repo.Create(ctx, doc); err != nil { t.Fatal(err) }
	stale, err := repo.Get(ctx, "Invoice", doc.Name)
	if err != nil { t.Fatal(err) }
	current, err := repo.Get(ctx, "Invoice", doc.Name)
	if err != nil { t.Fatal(err) }
	current.Values["total"] = 20
	if err := repo.Update(ctx, current); err != nil { t.Fatal(err) }
	if err := repo.DeleteDraft(ctx, "Invoice", doc.Name, stale.Revision); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected stale delete conflict, got %v", err)
	}
	if _, err := repo.Get(ctx, "Invoice", doc.Name); err != nil { t.Fatalf("stale delete removed document: %v", err) }
	// A lifecycle change must also prevent a draft-only delete.
	if _, err := db.ExecContext(ctx, "UPDATE tbl_invoice SET docstatus = 1, revision = revision + 1 WHERE name = ?", doc.Name); err != nil { t.Fatal(err) }
	latest, err := repo.Get(ctx, "Invoice", doc.Name)
	if err != nil { t.Fatal(err) }
	if err := repo.DeleteDraft(ctx, "Invoice", doc.Name, latest.Revision); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected non-draft delete conflict, got %v", err)
	}
}


func TestRepositoryAllocatesUniqueConcurrentNamingSeries(t *testing.T) {
	ctx := context.Background()
	repo, _ := newRepositoryTest(t, false)
	definition := metadata.Definition{
		Name: "Invoice", Module: "Accounts", NamingRule: "series", NamingSeries: "INV-#####",
		Fields: []metadata.Field{{FieldID:"total", Fieldname:"total", Label:"Total", Fieldtype:"Currency"}},
	}
	repo.metadata = testMetadata{definitions: map[string]metadata.VersionedDefinition{
		"Invoice": {Definition: metadata.Normalize(definition)},
	}}
	const count = 20
	names := make(chan string, count)
	errs := make(chan error, count)
	for i := 0; i < count; i++ {
		go func() {
			name, err := repo.NextName(ctx, "Invoice")
			if err != nil { errs <- err; return }
			names <- name
		}()
	}
	seen := make(map[string]bool, count)
	for i := 0; i < count; i++ {
		select {
		case err := <-errs: t.Fatal(err)
		case name := <-names:
			if seen[name] { t.Fatalf("duplicate generated name %q", name) }
			seen[name] = true
		}
	}
	if len(seen) != count { t.Fatalf("expected %d unique names, got %d", count, len(seen)) }
	if !seen["INV-00001"] || !seen["INV-00020"] { t.Fatalf("unexpected series range: %#v", seen) }
}


func TestRepositoryRejectsChildIdentityFromAnotherParent(t *testing.T) {
	ctx := context.Background()
	repo, _ := newRepositoryTest(t, true)
	first := NewDocument("Invoice", map[string]any{"total": 10, "items": []any{map[string]any{"sku":"A","qty":1}}})
	first.Name = "INV-PARENT-A"
	if err := repo.Create(ctx, first); err != nil { t.Fatal(err) }
	second := NewDocument("Invoice", map[string]any{"total": 20, "items": []any{map[string]any{"sku":"B","qty":2}}})
	second.Name = "INV-PARENT-B"
	if err := repo.Create(ctx, second); err != nil { t.Fatal(err) }
	firstStored, err := repo.Get(ctx, "Invoice", first.Name)
	if err != nil { t.Fatal(err) }
	secondStored, err := repo.Get(ctx, "Invoice", second.Name)
	if err != nil { t.Fatal(err) }
	firstRows := firstStored.Values["items"].([]any)
	secondRows := secondStored.Values["items"].([]any)
	foreignName := firstRows[0].(map[string]any)["name"]
	secondRows[0].(map[string]any)["name"] = foreignName
	secondStored.Values["items"] = secondRows
	if err := repo.Update(ctx, secondStored); err == nil {
		t.Fatal("expected foreign child identity to be rejected")
	}
	unchanged, err := repo.Get(ctx, "Invoice", second.Name)
	if err != nil { t.Fatal(err) }
	if unchanged.Values["items"].([]any)[0].(map[string]any)["sku"] != "B" {
		t.Fatal("rejected child identity update changed the parent")
	}
}

package documents

import (
	"context"
	"database/sql"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/schema"
	_ "modernc.org/sqlite"
)

func newPhysicalRepository(t *testing.T) (*SQLRepository, *sql.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil { t.Fatal(err) }
	db.SetMaxOpenConns(1)
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	if err := client.Schema.Create(ctx); err != nil { t.Fatalf("create Ent metadata schema: %v", err) }
	t.Cleanup(func(){ _ = client.Close(); _ = db.Close() })

	child := metadata.Normalize(metadata.Definition{
		Name:"ChildRow", Module:"Testing", IsChild:true,
		Fields:[]metadata.Field{
			{Fieldname:"item_code", Label:"Item Code", Fieldtype:"Data", Required:true},
			{Fieldname:"qty", Label:"Quantity", Fieldtype:"Int"},
		},
	})
	parent := metadata.Normalize(metadata.Definition{
		Name:"ParentDoc", Module:"Testing",
		Fields:[]metadata.Field{
			{Fieldname:"title", Label:"Title", Fieldtype:"Data"},
			{Fieldname:"items", Label:"Items", Fieldtype:"Table", Options:"ChildRow"},
			{Fieldname:"notes", Label:"Notes", Fieldtype:"Table", Options:"ChildRow"},
		},
	})
	repo := metadata.NewRepository(client)
	for _, def := range []metadata.Definition{child,parent} {
		if _, err := repo.EnsurePublished(ctx, def); err != nil { t.Fatalf("publish %s: %v", def.Name, err) }
	}
	service, err := metadata.NewService(ctx, repo)
	if err != nil { t.Fatal(err) }
	dialectImpl, err := schema.NewDialect(schema.DialectSQLite)
	if err != nil { t.Fatal(err) }
	mapper := schema.NewMapper()
	executor := schema.NewExecutor(db, dialectImpl)
	for _, def := range []metadata.Definition{child,parent} {
		mapped, err := mapper.Map(def)
		if err != nil { t.Fatalf("map %s: %v", def.Name, err) }
		plan, err := schema.NewPlanner().Plan(mapped.Table, nil)
		if err != nil { t.Fatalf("plan %s: %v", def.Name, err) }
		if err := executor.Execute(ctx, plan, true, false); err != nil { t.Fatalf("create %s table: %v", def.Name, err) }
	}
	storage, err := NewSQLRepository(db, service, dialectImpl)
	if err != nil { t.Fatal(err) }
	return storage, db
}

func TestSQLRepositoryPersistsParentAndMultipleChildRelations(t *testing.T) {
	ctx := context.Background()
	repo, _ := newPhysicalRepository(t)
	doc := NewDocument("ParentDoc", map[string]any{
		"title":"Original",
		"items":[]any{
			map[string]any{"item_code":"A","qty":2},
			map[string]any{"item_code":"B","qty":3},
		},
		"notes":[]any{map[string]any{"item_code":"N1","qty":1}},
	})
	doc.Name = "PARENT-001"
	if err := repo.Create(ctx, doc); err != nil { t.Fatalf("create: %v", err) }

	got, err := repo.Get(ctx, "ParentDoc", doc.Name)
	if err != nil { t.Fatalf("get: %v", err) }
	if got.Values["title"] != "Original" { t.Fatalf("title = %v", got.Values["title"]) }
	items := got.Values["items"].([]map[string]any)
	notes := got.Values["notes"].([]map[string]any)
	if len(items)!=2 || items[0]["item_code"]!="A" || items[1]["item_code"]!="B" { t.Fatalf("child order/content incorrect: %#v", items) }
	if len(notes)!=1 || notes[0]["item_code"]!="N1" { t.Fatalf("second child relation was mixed: %#v", notes) }

	got.Values["title"] = "Updated"
	got.Values["items"] = []any{map[string]any{"item_code":"C","qty":9}}
	got.Values["notes"] = []any{}
	if err := repo.Update(ctx, got); err != nil { t.Fatalf("update: %v", err) }
	updated, err := repo.Get(ctx, "ParentDoc", doc.Name)
	if err != nil { t.Fatalf("get updated: %v", err) }
	if updated.Values["title"] != "Updated" { t.Fatalf("updated title = %v", updated.Values["title"]) }
	items = updated.Values["items"].([]map[string]any)
	notes = updated.Values["notes"].([]map[string]any)
	if len(items)!=1 || items[0]["item_code"]!="C" { t.Fatalf("children were not replaced: %#v", items) }
	if len(notes)!=0 { t.Fatalf("empty child list should clear rows: %#v", notes) }
	if updated.Revision != 2 { t.Fatalf("revision = %d, want 2", updated.Revision) }

	if err := repo.Delete(ctx, "ParentDoc", doc.Name); err != nil { t.Fatalf("delete: %v", err) }
	if _, err := repo.Get(ctx, "ParentDoc", doc.Name); err != ErrNotFound { t.Fatalf("get after delete error = %v, want ErrNotFound", err) }
}

func TestSQLRepositoryRollsBackParentWhenChildInsertFails(t *testing.T) {
	ctx := context.Background()
	repo, _ := newPhysicalRepository(t)
	doc := NewDocument("ParentDoc", map[string]any{
		"title":"Must rollback",
		"items":[]any{map[string]any{"qty":5}}, // item_code is required by the child schema.
	})
	doc.Name = "PARENT-ROLLBACK"
	if err := repo.Create(ctx, doc); err == nil { t.Fatal("expected required child field insert to fail") }
	if _, err := repo.Get(ctx, "ParentDoc", doc.Name); err != ErrNotFound { t.Fatalf("parent should have rolled back, got %v", err) }
}

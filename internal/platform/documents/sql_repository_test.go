package documents

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/schema"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

func newPhysicalRepository(t *testing.T) (*SQLRepository, *sql.DB) {
	t.Helper()
	return newPhysicalRepositoryWithDriver(t, "sqlite", "")
}

func newPhysicalRepositoryWithDriver(t *testing.T, driver, dsn string) (*SQLRepository, *sql.DB) {
	t.Helper()
	ctx := context.Background()

	var (
		db *sql.DB
		entDialect string
		schemaDialect schema.Dialect
		err error
	)
	switch driver {
	case "sqlite":
		db, err = sql.Open("sqlite", fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(1)", t.Name()))
		entDialect, schemaDialect = dialect.SQLite, schema.DialectSQLite
		db.SetMaxOpenConns(1)
	case "postgres":
		if dsn == "" {
			t.Fatal("PostgreSQL DSN is required")
		}
		db, err = sql.Open("pgx", dsn)
		entDialect, schemaDialect = dialect.Postgres, schema.DialectPostgres
		db.SetMaxOpenConns(5)
	default:
		t.Fatalf("unsupported test driver %q", driver)
	}
	if err != nil {
		t.Fatalf("open %s database: %v", driver, err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Fatalf("ping %s database: %v", driver, err)
	}

	client := ent.NewClient(ent.Driver(entsql.OpenDB(entDialect, db)))
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("create Ent metadata schema: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})

	child := metadata.Normalize(metadata.Definition{
		Name: "ChildRow", Module: "Testing", IsChild: true,
		Fields: []metadata.Field{
			{Fieldname: "item_code", Label: "Item Code", Fieldtype: "Data", Required: true},
			{Fieldname: "qty", Label: "Quantity", Fieldtype: "Int"},
		},
	})
	parent := metadata.Normalize(metadata.Definition{
		Name: "ParentDoc", Module: "Testing",
		Fields: []metadata.Field{
			{Fieldname: "title", Label: "Title", Fieldtype: "Data"},
			{Fieldname: "items", Label: "Items", Fieldtype: "Table", Options: "ChildRow"},
			{Fieldname: "notes", Label: "Notes", Fieldtype: "Table", Options: "ChildRow"},
		},
	})
	metadataRepo := metadata.NewRepository(client)
	for _, def := range []metadata.Definition{child, parent} {
		if _, err := metadataRepo.EnsurePublished(ctx, def); err != nil {
			t.Fatalf("publish %s: %v", def.Name, err)
		}
	}
	service, err := metadata.NewService(ctx, metadataRepo)
	if err != nil {
		t.Fatal(err)
	}
	dialectImpl, err := schema.NewDialect(schemaDialect)
	if err != nil {
		t.Fatal(err)
	}
	mapper := schema.NewMapper()
	executor := schema.NewExecutor(db, dialectImpl)
	for _, def := range []metadata.Definition{child, parent} {
		mapped, err := mapper.Map(def)
		if err != nil {
			t.Fatalf("map %s: %v", def.Name, err)
		}
		plan, err := schema.NewPlanner().Plan(mapped.Table, nil)
		if err != nil {
			t.Fatalf("plan %s: %v", def.Name, err)
		}
		if err := executor.Execute(ctx, plan, true, false); err != nil {
			t.Fatalf("create %s table: %v", def.Name, err)
		}
	}
	storage, err := NewSQLRepository(db, service, dialectImpl)
	if err != nil {
		t.Fatal(err)
	}
	return storage, db
}

func TestSQLRepositoryPersistsParentAndMultipleChildRelations(t *testing.T) {
	repo, _ := newPhysicalRepository(t)
	assertParentChildCRUD(t, repo)
}

func TestSQLRepositoryRollsBackParentWhenChildInsertFails(t *testing.T) {
	ctx := context.Background()
	repo, _ := newPhysicalRepository(t)
	doc := NewDocument("ParentDoc", map[string]any{
		"title": "Must rollback",
		"items": []any{map[string]any{"qty": 5}}, // item_code is required by the child schema.
	})
	doc.Name = "PARENT-ROLLBACK"
	if err := repo.Create(ctx, doc); err == nil {
		t.Fatal("expected required child field insert to fail")
	}
	if _, err := repo.Get(ctx, "ParentDoc", doc.Name); err != ErrNotFound {
		t.Fatalf("parent should have rolled back, got %v", err)
	}
}

func TestSQLRepositoryRollsBackParentAndChildrenWhenChildReplacementFails(t *testing.T) {
	ctx := context.Background()
	repo, _ := newPhysicalRepository(t)
	doc := NewDocument("ParentDoc", map[string]any{
		"title": "Before",
		"items": []any{map[string]any{"item_code": "KEEP", "qty": 2}},
	})
	doc.Name = "PARENT-UPDATE-ROLLBACK"
	if err := repo.Create(ctx, doc); err != nil {
		t.Fatal(err)
	}

	current, err := repo.Get(ctx, doc.DocType, doc.Name)
	if err != nil {
		t.Fatal(err)
	}
	current.Values["title"] = "Must not persist"
	current.Values["items"] = []any{map[string]any{"qty": 99}} // Violates child NOT NULL.
	if err := repo.Update(ctx, current); err == nil {
		t.Fatal("expected child replacement to fail")
	}

	after, err := repo.Get(ctx, doc.DocType, doc.Name)
	if err != nil {
		t.Fatalf("parent should remain readable: %v", err)
	}
	if after.Values["title"] != "Before" {
		t.Fatalf("parent update escaped rollback: title = %v", after.Values["title"])
	}
	items := after.Values["items"].([]map[string]any)
	if len(items) != 1 || items[0]["item_code"] != "KEEP" || items[0]["qty"] != int64(2) {
		t.Fatalf("original child rows should survive rollback, got %#v", items)
	}
}

func TestSQLRepositoryRollsBackChildDeletionWhenParentDeleteFails(t *testing.T) {
	ctx := context.Background()
	repo, db := newPhysicalRepository(t)
	doc := NewDocument("ParentDoc", map[string]any{
		"title": "Protected",
		"items": []any{map[string]any{"item_code": "KEEP", "qty": 1}},
	})
	doc.Name = "PARENT-DELETE-ROLLBACK"
	if err := repo.Create(ctx, doc); err != nil {
		t.Fatal(err)
	}

	// A referencing row prevents parent deletion after the repository has
	// deleted its child rows. The transaction must restore those child rows.
	if _, err := db.ExecContext(ctx, "CREATE TABLE parent_delete_guard (parent_id BIGINT NOT NULL REFERENCES tbl_parentdoc(id))"); err != nil {
		t.Fatalf("create delete guard: %v", err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO parent_delete_guard(parent_id) SELECT id FROM tbl_parentdoc WHERE name = ?", doc.Name); err != nil {
		// PostgreSQL uses positional parameters rather than '?'.
		if _, pgErr := db.ExecContext(ctx, "INSERT INTO parent_delete_guard(parent_id) SELECT id FROM tbl_parentdoc WHERE name = $1", doc.Name); pgErr != nil {
			t.Fatalf("insert delete guard: %v (fallback: %v)", err, pgErr)
		}
	}

	if err := repo.Delete(ctx, doc.DocType, doc.Name); err == nil {
		t.Fatal("expected foreign-key constraint to reject parent deletion")
	}
	after, err := repo.Get(ctx, doc.DocType, doc.Name)
	if err != nil {
		t.Fatalf("parent should survive failed delete: %v", err)
	}
	items := after.Values["items"].([]map[string]any)
	if len(items) != 1 || items[0]["item_code"] != "KEEP" {
		t.Fatalf("child deletion escaped rollback: %#v", items)
	}
}

func TestSQLRepositoryPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("NODRA_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set NODRA_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	repo, _ := newPhysicalRepositoryWithDriver(t, "postgres", dsn)
	t.Run("parent_child_crud", func(t *testing.T) {
		assertParentChildCRUD(t, repo)
	})
	t.Run("update_rollback", func(t *testing.T) {
		ctx := context.Background()
		doc := NewDocument("ParentDoc", map[string]any{
			"title": "Before",
			"items": []any{map[string]any{"item_code": "KEEP", "qty": 2}},
		})
		doc.Name = "PG-UPDATE-ROLLBACK"
		if err := repo.Create(ctx, doc); err != nil { t.Fatal(err) }
		current, err := repo.Get(ctx, doc.DocType, doc.Name)
		if err != nil { t.Fatal(err) }
		current.Values["title"] = "Must not persist"
		current.Values["items"] = []any{map[string]any{"qty": 9}}
		if err := repo.Update(ctx, current); err == nil { t.Fatal("expected child replacement to fail") }
		after, err := repo.Get(ctx, doc.DocType, doc.Name)
		if err != nil { t.Fatal(err) }
		if after.Values["title"] != "Before" { t.Fatalf("parent update escaped rollback: %v", after.Values["title"]) }
		items := after.Values["items"].([]map[string]any)
		if len(items) != 1 || items[0]["item_code"] != "KEEP" { t.Fatalf("child rows escaped rollback: %#v", items) }
	})
	t.Run("delete_rollback", func(t *testing.T) {
		ctx := context.Background()
		doc := NewDocument("ParentDoc", map[string]any{
			"title": "Protected",
			"items": []any{map[string]any{"item_code": "KEEP", "qty": 1}},
		})
		doc.Name = "PG-DELETE-ROLLBACK"
		if err := repo.Create(ctx, doc); err != nil { t.Fatal(err) }
		// Isolate the guard table per test invocation using a unique table name.
		if _, err := repo.db.ExecContext(ctx, "CREATE TABLE pg_parent_delete_guard (parent_id BIGINT NOT NULL REFERENCES tbl_parentdoc(id))"); err != nil { t.Fatal(err) }
		if _, err := repo.db.ExecContext(ctx, "INSERT INTO pg_parent_delete_guard(parent_id) SELECT id FROM tbl_parentdoc WHERE name = $1", doc.Name); err != nil { t.Fatal(err) }
		if err := repo.Delete(ctx, doc.DocType, doc.Name); err == nil { t.Fatal("expected foreign-key constraint to reject parent deletion") }
		after, err := repo.Get(ctx, doc.DocType, doc.Name)
		if err != nil { t.Fatal(err) }
		items := after.Values["items"].([]map[string]any)
		if len(items) != 1 || items[0]["item_code"] != "KEEP" { t.Fatalf("child deletion escaped rollback: %#v", items) }
	})
}

func assertParentChildCRUD(t *testing.T, repo *SQLRepository) {
	t.Helper()
	ctx := context.Background()
	doc := NewDocument("ParentDoc", map[string]any{
		"title": "Original",
		"items": []any{
			map[string]any{"item_code": "A", "qty": 2},
			map[string]any{"item_code": "B", "qty": 3},
		},
		"notes": []any{map[string]any{"item_code": "N1", "qty": 1}},
	})
	doc.Name = "PARENT-CRUD"
	if err := repo.Create(ctx, doc); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.Get(ctx, "ParentDoc", doc.Name)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Values["title"] != "Original" {
		t.Fatalf("title = %v", got.Values["title"])
	}
	items := got.Values["items"].([]map[string]any)
	notes := got.Values["notes"].([]map[string]any)
	if len(items) != 2 || items[0]["item_code"] != "A" || items[1]["item_code"] != "B" {
		t.Fatalf("child order/content incorrect: %#v", items)
	}
	if len(notes) != 1 || notes[0]["item_code"] != "N1" {
		t.Fatalf("second child relation was mixed: %#v", notes)
	}

	got.Values["title"] = "Updated"
	got.Values["items"] = []any{map[string]any{"item_code": "C", "qty": 9}}
	got.Values["notes"] = []any{}
	if err := repo.Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}
	updated, err := repo.Get(ctx, "ParentDoc", doc.Name)
	if err != nil {
		t.Fatalf("get updated: %v", err)
	}
	if updated.Values["title"] != "Updated" {
		t.Fatalf("updated title = %v", updated.Values["title"])
	}
	items = updated.Values["items"].([]map[string]any)
	notes = updated.Values["notes"].([]map[string]any)
	if len(items) != 1 || items[0]["item_code"] != "C" {
		t.Fatalf("children were not replaced: %#v", items)
	}
	if len(notes) != 0 {
		t.Fatalf("empty child list should clear rows: %#v", notes)
	}
	if updated.Revision != 2 {
		t.Fatalf("revision = %d, want 2", updated.Revision)
	}
	if err := repo.Delete(ctx, "ParentDoc", doc.Name); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.Get(ctx, "ParentDoc", doc.Name); err != ErrNotFound {
		t.Fatalf("get after delete error = %v, want ErrNotFound", err)
	}
}

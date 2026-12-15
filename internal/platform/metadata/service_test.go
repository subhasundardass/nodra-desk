package metadata

import (
	"context"
	"database/sql"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	_ "modernc.org/sqlite"
)

func TestNewServiceDoesNotPublishBundledExample(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open(
		"sqlite",
		"file:metadata-service-no-seed?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
	)
	if err != nil {
		t.Fatal(err)
	}

	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf("close Ent client: %v", err)
		}
	}()

	if err := client.Schema.Create(ctx); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(client)
	service, err := NewService(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}

	if got := service.ListPublished(); len(got) != 0 {
		t.Fatalf("NewService() published %d DocTypes into an empty catalog; want 0", len(got))
	}

	if _, err := repo.GetPublished(ctx, "SalesInvoice"); err != ErrNotFound {
		t.Fatalf("SalesInvoice lookup error = %v, want ErrNotFound", err)
	}

	count, err := client.DocType.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("metadata catalog contains %d DocTypes after service startup; want 0", count)
	}
}

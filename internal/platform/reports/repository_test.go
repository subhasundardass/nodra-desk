package reports

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	platformquery "github.com/incurl/nodra-desk/internal/platform/query"
	_ "modernc.org/sqlite"
)

func TestRepositoryReportOwnershipAndSharing(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	repository, err := NewRepository(db, false)
	if err != nil { t.Fatal(err) }
	var canonicalCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='report_definition'").Scan(&canonicalCount); err != nil {
		t.Fatal(err)
	}
	if canonicalCount != 1 {
		t.Fatalf("expected system table report_definition, found %d", canonicalCount)
	}
	var prefixedCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='tbl_report_definition'").Scan(&prefixedCount); err != nil {
		t.Fatal(err)
	}
	if prefixedCount != 0 {
		t.Fatal("report repository created a prefixed system table")
	}
	ctx := context.Background()
	definition := Definition{
		Name: "sales-by-customer", Title: "Sales by Customer", DocType: "SalesInvoice",
		Query: platformquery.Request{Fields: []string{"buyer"}, Aggregates: []platformquery.Aggregate{{Field:"total", Function:"SUM", Alias:"sales_total"}}, GroupBy: []string{"buyer"}},
	}
	saved, err := repository.Save(ctx, "user-1", definition, false)
	if err != nil { t.Fatal(err) }
	if saved.Owner != "user-1" { t.Fatalf("expected owner user-1, got %q", saved.Owner) }
	if _, err := repository.Get(ctx, saved.Name, "user-2", false); !errors.Is(err, ErrNotFound) { t.Fatalf("private report should not be visible, got %v", err) }
	if _, err := repository.Save(ctx, "user-2", definition, false); !errors.Is(err, ErrForbidden) { t.Fatalf("expected owner protection, got %v", err) }
	definition.Shared = true
	if _, err := repository.Save(ctx, "user-1", definition, false); err != nil { t.Fatal(err) }
	shared, err := repository.Get(ctx, saved.Name, "user-2", false)
	if err != nil { t.Fatalf("shared report should be visible: %v", err) }
	if !shared.Shared || shared.DocType != "SalesInvoice" { t.Fatalf("unexpected shared report: %#v", shared) }
	items, err := repository.List(ctx, "user-2", false)
	if err != nil { t.Fatal(err) }
	if len(items) != 1 || items[0].Name != saved.Name { t.Fatalf("unexpected visible reports: %#v", items) }
	if err := repository.Delete(ctx, saved.Name, "user-2", false); !errors.Is(err, ErrNotFound) { t.Fatalf("non-owner must not delete report, got %v", err) }
	if err := repository.Delete(ctx, saved.Name, "user-1", false); err != nil { t.Fatal(err) }
}

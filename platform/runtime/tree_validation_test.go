package runtime

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/metadata"
	_ "modernc.org/sqlite"
)

type treeTestFixture struct {
	runtime *Runtime
	service *documents.Service
	ctx     context.Context
}

func newTreeTestFixture(t *testing.T) *treeTestFixture {
	t.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.MigrateFramework(ctx, db, "sqlite"); err != nil {
		t.Fatal(err)
	}

	statements := []string{
		`CREATE TABLE tbl_company (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, owner TEXT, created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL, revision INTEGER NOT NULL DEFAULT 1, docstatus INTEGER NOT NULL DEFAULT 0, company_name TEXT NOT NULL)`,
		`CREATE TABLE tbl_account (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, owner TEXT, created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL, revision INTEGER NOT NULL DEFAULT 1, docstatus INTEGER NOT NULL DEFAULT 0, company TEXT NOT NULL, account_name TEXT NOT NULL, parent_account TEXT, is_group BOOLEAN NOT NULL)`,
		`CREATE TABLE tbl_payment (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, owner TEXT, created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL, revision INTEGER NOT NULL DEFAULT 1, docstatus INTEGER NOT NULL DEFAULT 0, company TEXT NOT NULL, account TEXT NOT NULL)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	definitions := []metadata.Definition{
		{Name: "Company", Module: "Base", Fields: []metadata.Field{
			{Fieldname: "company_name", Label: "Company Name", Fieldtype: "Data", Required: true},
		}},
		{Name: "Account", Module: "Accounting", IsTree: true, Fields: []metadata.Field{
			{Fieldname: "company", Label: "Company", Fieldtype: "Link", Options: "Company", Required: true},
			{Fieldname: "account_name", Label: "Account Name", Fieldtype: "Data", Required: true},
			{Fieldname: "parent_account", Label: "Parent Account", Fieldtype: "Link", Options: "Account"},
			{Fieldname: "is_group", Label: "Is Group", Fieldtype: "Check"},
		}},
		{Name: "Payment", Module: "Accounting", Fields: []metadata.Field{
			{Fieldname: "company", Label: "Company", Fieldtype: "Link", Options: "Company", Required: true},
			{Fieldname: "account", Label: "Account", Fieldtype: "Link", Options: "Account", Required: true},
		}},
	}

	metadataRepo := metadata.NewRepository(db, "sqlite")
	for _, definition := range definitions {
		if _, err := metadataRepo.EnsurePublished(ctx, definition); err != nil {
			t.Fatalf("publish %s: %v", definition.Name, err)
		}
	}
	metadataService, err := metadata.NewService(ctx, metadataRepo)
	if err != nil {
		t.Fatal(err)
	}
	docRepo := documents.NewRepository(db, "sqlite")
	docService := documents.NewService(docRepo)
	return &treeTestFixture{runtime: New(nil, nil, metadataService, nil, docService, nil), service: docService, ctx: ctx}
}

func (f *treeTestFixture) save(t *testing.T, docType, name string, values map[string]any) {
	t.Helper()
	doc := documents.NewDocument(docType, values)
	doc.Name = name
	definition, err := f.runtime.metadata.GetPublished(docType)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.service.CreateForDefinition(f.ctx, definition.Definition, doc); err != nil {
		t.Fatalf("save %s %s: %v", docType, name, err)
	}
}

func TestTreeValidationRejectsInvalidParentRelationships(t *testing.T) {
	f := newTreeTestFixture(t)
	f.save(t, "Company", "CO-A", map[string]any{"company_name": "Company A"})
	f.save(t, "Company", "CO-B", map[string]any{"company_name": "Company B"})
	f.save(t, "Account", "ROOT-A", map[string]any{"company": "CO-A", "account_name": "Assets", "is_group": true})
	f.save(t, "Account", "LEDGER-A", map[string]any{"company": "CO-A", "account_name": "Cash", "parent_account": "ROOT-A", "is_group": false})
	f.save(t, "Account", "ROOT-B", map[string]any{"company": "CO-B", "account_name": "Liabilities", "is_group": true})

	definition, _ := f.runtime.metadata.GetPublished("Account")
	tests := []struct {
		name   string
		doc    documents.Document
		needle string
	}{
		{"self parent", documents.NewDocument("Account", map[string]any{"company": "CO-A", "parent_account": "NEW"}), "own parent"},
		{"parent is ledger", documents.NewDocument("Account", map[string]any{"company": "CO-A", "parent_account": "LEDGER-A"}), "must be a group"},
		{"different company", documents.NewDocument("Account", map[string]any{"company": "CO-A", "parent_account": "ROOT-B"}), "same company"},
	}
	tests[0].doc.Name = "NEW"
	tests[1].doc.Name = "NEW-2"
	tests[2].doc.Name = "NEW-3"
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := f.runtime.validateTreeRules(f.ctx, definition.Definition, test.doc)
			if err == nil || !strings.Contains(err.Error(), test.needle) {
				t.Fatalf("validateTreeRules() error = %v, want %q", err, test.needle)
			}
		})
	}
}

func TestTreeValidationRejectsCircularHierarchy(t *testing.T) {
	f := newTreeTestFixture(t)
	f.save(t, "Company", "CO-A", map[string]any{"company_name": "Company A"})
	f.save(t, "Account", "ROOT", map[string]any{"company": "CO-A", "account_name": "Root", "is_group": true})
	f.save(t, "Account", "CHILD", map[string]any{"company": "CO-A", "account_name": "Child", "parent_account": "ROOT", "is_group": true})

	definition, _ := f.runtime.metadata.GetPublished("Account")
	doc := documents.NewDocument("Account", map[string]any{"company": "CO-A", "account_name": "Root", "parent_account": "CHILD", "is_group": true})
	doc.Name = "ROOT"
	err := f.runtime.validateTreeRules(f.ctx, definition.Definition, doc)
	if err == nil || !strings.Contains(err.Error(), "circular") {
		t.Fatalf("validateTreeRules() error = %v, want circular hierarchy error", err)
	}
}

func TestTreeValidationPreventsPostingToGroupAccounts(t *testing.T) {
	f := newTreeTestFixture(t)
	f.save(t, "Company", "CO-A", map[string]any{"company_name": "Company A"})
	f.save(t, "Company", "CO-B", map[string]any{"company_name": "Company B"})
	f.save(t, "Account", "GROUP-A", map[string]any{"company": "CO-A", "account_name": "Assets", "is_group": true})
	f.save(t, "Account", "CASH-A", map[string]any{"company": "CO-A", "account_name": "Cash", "parent_account": "GROUP-A", "is_group": false})
	f.save(t, "Account", "CASH-B", map[string]any{"company": "CO-B", "account_name": "Cash", "is_group": false})

	definition, _ := f.runtime.metadata.GetPublished("Payment")
	groupPayment := documents.NewDocument("Payment", map[string]any{"company": "CO-A", "account": "GROUP-A"})
	if err := f.runtime.validateTreeRules(f.ctx, definition.Definition, groupPayment); err == nil || !strings.Contains(err.Error(), "group account") {
		t.Fatalf("group account validation error = %v, want group account rejection", err)
	}

	crossCompanyPayment := documents.NewDocument("Payment", map[string]any{"company": "CO-A", "account": "CASH-B"})
	if err := f.runtime.validateTreeRules(f.ctx, definition.Definition, crossCompanyPayment); err == nil || !strings.Contains(err.Error(), "different company") {
		t.Fatalf("company validation error = %v, want cross-company rejection", err)
	}

	validPayment := documents.NewDocument("Payment", map[string]any{"company": "CO-A", "account": "CASH-A"})
	if err := f.runtime.validateTreeRules(f.ctx, definition.Definition, validPayment); err != nil {
		t.Fatalf("ledger account from same company should be accepted: %v", err)
	}
}

func TestTreeValueHelpers(t *testing.T) {
	if got := treeString("  ACC-001  "); got != "ACC-001" {
		t.Fatalf("treeString() = %q, want trimmed account name", got)
	}
	if treeString(nil) != "" {
		t.Fatal("treeString(nil) should be empty")
	}
	for _, value := range []any{true, 1, int64(1), float64(1), "true", "1"} {
		if !treeBool(value) {
			t.Errorf("treeBool(%v) = false, want true", value)
		}
	}
	for _, value := range []any{false, 0, int64(0), float64(0), "false", nil} {
		if treeBool(value) {
			t.Errorf("treeBool(%v) = true, want false", value)
		}
	}
}

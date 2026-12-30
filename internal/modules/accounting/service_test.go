package accounting

import (
	"context"
	"database/sql"
	"testing"

	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/hooks"
	_ "modernc.org/sqlite"
)

func newAccountingTestService(t *testing.T) (*Service, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil { t.Fatal(err) }
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
		CREATE TABLE name_series (doctype TEXT NOT NULL, series_key TEXT NOT NULL, current_value BIGINT NOT NULL, PRIMARY KEY(doctype, series_key));
		CREATE TABLE tbl_account (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE, company TEXT NOT NULL, is_group BOOLEAN NOT NULL, is_active BOOLEAN NOT NULL, account_type TEXT);
		CREATE TABLE tbl_accountledgerentry (
			id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, owner TEXT,
			created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL, revision INTEGER NOT NULL,
			docstatus INTEGER NOT NULL, company TEXT NOT NULL, account TEXT NOT NULL, posting_date TEXT NOT NULL,
			voucher_type TEXT NOT NULL, voucher_no TEXT NOT NULL, voucher_detail_no INTEGER NOT NULL,
			debit NUMERIC NOT NULL, credit NUMERIC NOT NULL, is_reversal BOOLEAN NOT NULL,
			reversal_of TEXT, remarks TEXT
		);
		INSERT INTO tbl_account(name, company, is_group, is_active, account_type) VALUES
			('CASH', 'COMP-1', 0, 1, 'Cash'), ('BANK', 'COMP-1', 0, 1, 'Bank'),
			('SALES', 'COMP-1', 0, 1, 'Income'), ('GROUP', 'COMP-1', 1, 1, 'Cash'),
			('INACTIVE', 'COMP-1', 0, 0, 'Cash'), ('OTHER', 'COMP-2', 0, 1, 'Cash');
	`)
	if err != nil { db.Close(); t.Fatal(err) }
	service, err := NewService(db, "sqlite")
	if err != nil { db.Close(); t.Fatal(err) }
	t.Cleanup(func(){ _ = db.Close() })
	return service, db
}

func transactionDocument() *documents.Document {
	return &documents.Document{
		Name: "JV-26-00001", DocType: accountTransactionDocType, Owner: "admin",
		Values: map[string]any{
			"company": "COMP-1", "posting_date": "2026-12-30", "remarks": "Journal test",
			"items": []any{
				map[string]any{"account": "CASH", "debit": float64(125.50), "credit": float64(0), "description": "Cash received"},
				map[string]any{"account": "SALES", "debit": float64(0), "credit": float64(125.50), "description": "Sales income"},
			},
		},
	}
}

func TestPostAndReverseAccountTransaction(t *testing.T) {
	ctx := context.Background()
	service, db := newAccountingTestService(t)
	doc := transactionDocument()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	if err := service.post(ctx, tx, doc); err != nil { tx.Rollback(); t.Fatalf("post: %v", err) }
	if err := tx.Commit(); err != nil { t.Fatal(err) }

	var posted int
	if err := db.QueryRow("SELECT COUNT(*) FROM tbl_accountledgerentry WHERE is_reversal = 0").Scan(&posted); err != nil { t.Fatal(err) }
	if posted != 2 { t.Fatalf("posted entries = %d, want 2", posted) }

	balance, err := service.GetBalance(ctx, "COMP-1", "CASH")
	if err != nil { t.Fatal(err) }
	if balance.DebitMinor != 12550 || balance.CreditMinor != 0 || balance.NetMinor != 12550 {
		t.Fatalf("unexpected cash balance: %+v", balance)
	}

	tx, err = db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	if err := service.reverse(ctx, tx, doc); err != nil { tx.Rollback(); t.Fatalf("reverse: %v", err) }
	if err := tx.Commit(); err != nil { t.Fatal(err) }

	balance, err = service.GetBalance(ctx, "COMP-1", "CASH")
	if err != nil { t.Fatal(err) }
	if balance.DebitMinor != 12550 || balance.CreditMinor != 12550 || balance.NetMinor != 0 {
		t.Fatalf("unexpected reversed cash balance: %+v", balance)
	}
	var reversals int
	if err := db.QueryRow("SELECT COUNT(*) FROM tbl_accountledgerentry WHERE is_reversal = 1 AND reversal_of IS NOT NULL").Scan(&reversals); err != nil { t.Fatal(err) }
	if reversals != 2 { t.Fatalf("reversal entries = %d, want 2", reversals) }
}

func TestPostRejectsUnbalancedAndInvalidAccounts(t *testing.T) {
	ctx := context.Background()
	service, db := newAccountingTestService(t)

	cases := []struct{name string; mutate func(*documents.Document)}{
		{name:"unbalanced", mutate:func(doc *documents.Document){ doc.Values["items"].([]any)[1].(map[string]any)["credit"] = float64(100) }},
		{name:"group account", mutate:func(doc *documents.Document){ doc.Values["items"].([]any)[0].(map[string]any)["account"] = "GROUP" }},
		{name:"inactive account", mutate:func(doc *documents.Document){ doc.Values["items"].([]any)[0].(map[string]any)["account"] = "INACTIVE" }},
		{name:"wrong company", mutate:func(doc *documents.Document){ doc.Values["items"].([]any)[0].(map[string]any)["account"] = "OTHER" }},
		{name:"both debit and credit", mutate:func(doc *documents.Document){ doc.Values["items"].([]any)[0].(map[string]any)["credit"] = float64(1) }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T){
			doc := transactionDocument()
			test.mutate(doc)
			tx, err := db.BeginTx(ctx, nil)
			if err != nil { t.Fatal(err) }
			err = service.post(ctx, tx, doc)
			_ = tx.Rollback()
			if err == nil { t.Fatal("expected posting validation error") }
			var count int
			if err := db.QueryRow("SELECT COUNT(*) FROM tbl_accountledgerentry").Scan(&count); err != nil { t.Fatal(err) }
			if count != 0 { t.Fatalf("invalid transaction wrote %d ledger entries", count) }
		})
	}
}

func TestRegisterHooksPostsOnlyAccountTransactions(t *testing.T) {
	service, db := newAccountingTestService(t)
	registry := hooks.NewRegistry()
	if err := service.RegisterHooks(registry); err != nil { t.Fatal(err) }

	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	defer tx.Rollback()
	if err := registry.RunTransactional(ctx, tx, "before_submit", map[string]any{"doctype":"Other"}); err != nil {
		t.Fatalf("unrelated DocType should be ignored: %v", err)
	}
}


func TestAccountingGuardsProtectLedgerAndPostedTransactions(t *testing.T) {
	service, _ := newAccountingTestService(t)
	registry := hooks.NewRegistry()
	if err := service.RegisterHooks(registry); err != nil { t.Fatal(err) }

	ledger := &documents.Document{DocType: accountLedgerEntryDocType, Name: "ALE-TEST", Values: map[string]any{}}
	if err := registry.Run("before_create", ledger); err == nil {
		t.Fatal("direct ledger creation should be blocked")
	}
	if err := registry.Run("before_update", ledger); err == nil {
		t.Fatal("ledger updates should be blocked")
	}
	if err := registry.Run("before_delete", ledger); err == nil {
		t.Fatal("ledger deletion should be blocked")
	}

	submitted := &documents.Document{DocType: accountTransactionDocType, DocStatus: int(documents.DocStatusSubmitted), Values: map[string]any{}}
	if err := registry.Run("before_update", submitted); err == nil {
		t.Fatal("submitted accounting transaction updates should be blocked")
	}
	if err := registry.Run("before_delete", submitted); err == nil {
		t.Fatal("submitted accounting transaction deletion should be blocked")
	}

	draft := &documents.Document{DocType: accountTransactionDocType, DocStatus: int(documents.DocStatusDraft), Values: map[string]any{}}
	if err := registry.Run("before_update", draft); err != nil {
		t.Fatalf("draft accounting transaction should remain editable: %v", err)
	}
	if err := registry.Run("before_delete", draft); err != nil {
		t.Fatalf("draft accounting transaction should remain deletable: %v", err)
	}
}


func TestPostingFailureRollsBackPartialLedgerWrites(t *testing.T) {
	ctx := context.Background()
	service, db := newAccountingTestService(t)
	if _, err := db.Exec(`CREATE TRIGGER reject_sales_ledger BEFORE INSERT ON tbl_accountledgerentry
		WHEN NEW.account = 'SALES' BEGIN SELECT RAISE(ABORT, 'forced ledger failure'); END;`); err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	err = service.post(ctx, tx, transactionDocument())
	if err == nil { t.Fatal("expected forced ledger insert failure") }
	if rollbackErr := tx.Rollback(); rollbackErr != nil { t.Fatal(rollbackErr) }
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tbl_accountledgerentry").Scan(&count); err != nil { t.Fatal(err) }
	if count != 0 { t.Fatalf("partial ledger entries remained after rollback: %d", count) }
}


func TestReverseHandlesNullRemarks(t *testing.T) {
	ctx := context.Background()
	service, db := newAccountingTestService(t)
	doc := transactionDocument()
	doc.Values["remarks"] = ""
	for _, row := range doc.Values["items"].([]any) {
		row.(map[string]any)["description"] = ""
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	if err := service.post(ctx, tx, doc); err != nil { tx.Rollback(); t.Fatalf("post: %v", err) }
	if err := tx.Commit(); err != nil { t.Fatal(err) }

	tx, err = db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	if err := service.reverse(ctx, tx, doc); err != nil { tx.Rollback(); t.Fatalf("reverse entries with NULL remarks: %v", err) }
	if err := tx.Commit(); err != nil { t.Fatal(err) }
}

func TestMinorValueRejectsMoreThanTwoDecimalPlaces(t *testing.T) {
	if _, err := minorValue("12.345"); err == nil {
		t.Fatal("expected precision validation error")
	}
	got, err := minorValue("12.34")
	if err != nil { t.Fatal(err) }
	if got != 1234 { t.Fatalf("minor value = %d, want 1234", got) }
}


func receiptDocument() *documents.Document {
	return &documents.Document{
		Name: "RCP-26-00001", DocType: receiptEntryDocType, Owner: "admin",
		Values: map[string]any{
			"company": "COMP-1",
			"posting_date": "2026-12-30",
			"cash_bank_account": "CASH",
			"received_from_account": "SALES",
			"amount": float64(250.75),
			"reference_number": "BANK-REF-1",
			"remarks": "Receipt test",
		},
	}
}

func TestPostAndReverseReceiptEntry(t *testing.T) {
	ctx := context.Background()
	service, db := newAccountingTestService(t)
	doc := receiptDocument()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	if err := service.postReceipt(ctx, tx, doc); err != nil { tx.Rollback(); t.Fatalf("post receipt: %v", err) }
	if err := tx.Commit(); err != nil { t.Fatal(err) }

	var debit, credit int64
	if err := db.QueryRow("SELECT COUNT(*) FROM tbl_accountledgerentry WHERE voucher_type = ? AND voucher_no = ? AND is_reversal = 0 AND debit = 250.75 AND credit = 0", receiptEntryDocType, doc.Name).Scan(&debit); err != nil { t.Fatal(err) }
	if debit != 1 { t.Fatalf("cash debit entries = %d, want 1", debit) }
	if err := db.QueryRow("SELECT COUNT(*) FROM tbl_accountledgerentry WHERE voucher_type = ? AND voucher_no = ? AND is_reversal = 0 AND credit = 250.75 AND debit = 0", receiptEntryDocType, doc.Name).Scan(&credit); err != nil { t.Fatal(err) }
	if credit != 1 { t.Fatalf("received-from credit entries = %d, want 1", credit) }

	balance, err := service.GetBalance(ctx, "COMP-1", "CASH")
	if err != nil { t.Fatal(err) }
	if balance.DebitMinor != 25075 || balance.CreditMinor != 0 || balance.NetMinor != 25075 {
		t.Fatalf("unexpected receipt cash balance: %+v", balance)
	}

	tx, err = db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	if err := service.reverseVoucher(ctx, tx, doc, receiptEntryDocType); err != nil { tx.Rollback(); t.Fatalf("reverse receipt: %v", err) }
	if err := tx.Commit(); err != nil { t.Fatal(err) }

	balance, err = service.GetBalance(ctx, "COMP-1", "CASH")
	if err != nil { t.Fatal(err) }
	if balance.NetMinor != 0 { t.Fatalf("cash balance after receipt reversal = %d, want 0", balance.NetMinor) }
	var reversals int
	if err := db.QueryRow("SELECT COUNT(*) FROM tbl_accountledgerentry WHERE voucher_type = ? AND voucher_no = ? AND is_reversal = 1 AND reversal_of IS NOT NULL", receiptEntryDocType, doc.Name).Scan(&reversals); err != nil { t.Fatal(err) }
	if reversals != 2 { t.Fatalf("receipt reversal entries = %d, want 2", reversals) }
}

func TestPostReceiptRejectsInvalidValuesAndAccounts(t *testing.T) {
	ctx := context.Background()
	service, db := newAccountingTestService(t)
	cases := []struct {
		name string
		mutate func(*documents.Document)
	}{
		{"zero amount", func(doc *documents.Document) { doc.Values["amount"] = float64(0) }},
		{"negative amount", func(doc *documents.Document) { doc.Values["amount"] = float64(-1) }},
		{"cash account is not cash or bank", func(doc *documents.Document) { doc.Values["cash_bank_account"] = "SALES" }},
		{"group cash account", func(doc *documents.Document) { doc.Values["cash_bank_account"] = "GROUP" }},
		{"inactive cash account", func(doc *documents.Document) { doc.Values["cash_bank_account"] = "INACTIVE" }},
		{"different company", func(doc *documents.Document) { doc.Values["received_from_account"] = "OTHER" }},
		{"same account", func(doc *documents.Document) { doc.Values["received_from_account"] = "CASH" }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			doc := receiptDocument()
			test.mutate(doc)
			tx, err := db.BeginTx(ctx, nil)
			if err != nil { t.Fatal(err) }
			err = service.postReceipt(ctx, tx, doc)
			_ = tx.Rollback()
			if err == nil { t.Fatal("expected receipt validation error") }
			var count int
			if err := db.QueryRow("SELECT COUNT(*) FROM tbl_accountledgerentry WHERE voucher_type = ?", receiptEntryDocType).Scan(&count); err != nil { t.Fatal(err) }
			if count != 0 { t.Fatalf("invalid receipt wrote %d ledger entries", count) }
		})
	}
}

func TestReceiptEntryHooksAndGuards(t *testing.T) {
	service, db := newAccountingTestService(t)
	registry := hooks.NewRegistry()
	if err := service.RegisterHooks(registry); err != nil { t.Fatal(err) }

	ctx := context.Background()
	doc := receiptDocument()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	if err := registry.RunTransactional(ctx, tx, "before_submit", doc); err != nil { tx.Rollback(); t.Fatalf("receipt submit hook: %v", err) }
	if err := tx.Commit(); err != nil { t.Fatal(err) }

	submitted := &documents.Document{DocType: receiptEntryDocType, DocStatus: int(documents.DocStatusSubmitted)}
	if err := registry.Run("before_update", submitted); err == nil { t.Fatal("submitted receipt updates should be blocked") }
	if err := registry.Run("before_delete", submitted); err == nil { t.Fatal("submitted receipt deletion should be blocked") }
}

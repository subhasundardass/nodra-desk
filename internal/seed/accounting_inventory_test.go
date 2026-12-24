package seed

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestAccountingInventoryCreatesStarterMastersAndIsIdempotent(t *testing.T) {
	runtime := newFakeRuntime()
	first, err := AccountingInventory(context.Background(), runtime)
	if err != nil {
		t.Fatalf("seed first run: %v", err)
	}
	if first.Created == 0 || first.Skipped != 0 {
		t.Fatalf("unexpected first summary: %#v", first)
	}
	if got := runtime.records["LED-CASH"].Values["account_group"]; got != "AG-CASH-BANK" {
		t.Fatalf("cash ledger group = %#v", got)
	}
	now := time.Now()
	startYear := now.Year()
	if now.Month() < time.April { startYear-- }
	periodID := fmt.Sprintf("AP-%04d-01", startYear)
	if got := runtime.records[periodID].Values["fiscal_year"]; got == nil {
		t.Fatal("accounting period should link to a fiscal year")
	}
	if got := runtime.records["UOMC-KG-GRAM"].Values["conversion_factor"]; got != float64(1000) {
		t.Fatalf("kg-to-gram conversion = %#v", got)
	}
	if got := runtime.records["WH-MAIN"].Values["parent_warehouse"]; got != "WH-ALL" {
		t.Fatalf("main warehouse parent = %#v", got)
	}

	second, err := AccountingInventory(context.Background(), runtime)
	if err != nil {
		t.Fatalf("seed second run: %v", err)
	}
	if second.Created != 0 || second.Skipped != first.Created {
		t.Fatalf("unexpected second summary: first=%#v second=%#v", first, second)
	}
}

func TestAccountingInventoryRequiresRuntime(t *testing.T) {
	if _, err := AccountingInventory(context.Background(), nil); err == nil {
		t.Fatal("expected nil runtime to be rejected")
	}
}

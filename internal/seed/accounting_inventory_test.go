package seed

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/platform/documents"
	"testing"
	"time"
)

func findSeedRecord(t *testing.T, runtime *fakeRuntime, doctype, field, value string) documents.Document {
	t.Helper()
	for _, document := range runtime.records {
		if document.DocType == doctype && document.Values[field] == value {
			return document
		}
	}
	t.Fatalf("missing %s seed with %s=%q", doctype, field, value)
	return documents.Document{}
}

func findSeedRecordByFields(t *testing.T, runtime *fakeRuntime, doctype string, fields map[string]any) documents.Document {
	t.Helper()
	for _, document := range runtime.records {
		if document.DocType != doctype {
			continue
		}
		matches := true
		for field, value := range fields {
			if document.Values[field] != value {
				matches = false
				break
			}
		}
		if matches {
			return document
		}
	}
	t.Fatalf("missing %s seed with fields %#v", doctype, fields)
	return documents.Document{}
}

func TestAccountingInventoryCreatesStarterMastersAndIsIdempotent(t *testing.T) {
	runtime := newFakeRuntime()
	first, err := AccountingInventory(context.Background(), runtime)
	if err != nil {
		t.Fatalf("seed first run: %v", err)
	}
	if first.Created == 0 || first.Skipped != 0 {
		t.Fatalf("unexpected first summary: %#v", first)
	}
	cash := findSeedRecord(t, runtime, "AccountLedger", "ledger_name", "Cash")
	cashGroup := findSeedRecord(t, runtime, "AccountGroup", "group_name", "Cash and Bank")
	if cash.Values["account_group"] != cashGroup.Name {
		t.Fatalf("cash ledger group = %#v, want %q", cash.Values["account_group"], cashGroup.Name)
	}

	now := time.Now()
	startYear := now.Year()
	if now.Month() < time.April {
		startYear--
	}
	fyName := fmt.Sprintf("%d-%02d", startYear, (startYear+1)%100)
	fiscalYear := findSeedRecord(t, runtime, "FiscalYear", "year_name", fyName)
	period := findSeedRecord(t, runtime, "AccountingPeriod", "period_name", time.Date(startYear, time.April, 1, 0, 0, 0, 0, time.UTC).Format("January 2006"))
	if period.Values["fiscal_year"] != fiscalYear.Name {
		t.Fatalf("period fiscal year = %#v, want %q", period.Values["fiscal_year"], fiscalYear.Name)
	}

	kg := findSeedRecord(t, runtime, "UnitOfMeasure", "symbol", "kg")
	gram := findSeedRecord(t, runtime, "UnitOfMeasure", "symbol", "g")
	conversion := findSeedRecordByFields(t, runtime, "UnitOfMeasureConversion", map[string]any{"from_unit": kg.Name, "to_unit": gram.Name})
	if conversion.Values["to_unit"] != gram.Name || conversion.Values["conversion_factor"] != float64(1000) {
		t.Fatalf("kg-to-gram conversion = %#v", conversion.Values)
	}

	mainWarehouse := findSeedRecord(t, runtime, "Warehouse", "warehouse_name", "Main Warehouse")
	allWarehouses := findSeedRecord(t, runtime, "Warehouse", "warehouse_name", "All Warehouses")
	if mainWarehouse.Values["parent_warehouse"] != allWarehouses.Name {
		t.Fatalf("main warehouse parent = %#v", mainWarehouse.Values["parent_warehouse"])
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

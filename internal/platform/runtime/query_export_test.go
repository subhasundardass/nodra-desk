package runtime

import (
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/query"
)

func TestSafeCSVValueNeutralizesSpreadsheetFormulas(t *testing.T) {
	for _, value := range []string{"=1+1", "+SUM(A1:A2)", "-cmd", "@SUM(A1)", "\tformula", "\rformula"} {
		if got := safeCSVValue(value); len(got) == 0 || got[0] != '\'' {
			t.Fatalf("expected formula-like value %q to be prefixed, got %q", value, got)
		}
	}
	if got := safeCSVValue(float64(-42)); got != "-42" {
		t.Fatalf("numeric values should remain numeric, got %q", got)
	}
}

func TestReportColumnsAreDeterministicForAggregates(t *testing.T) {
	def := metadata.Normalize(metadata.Definition{Name: "SalesInvoice", Module: "Accounts"})
	columns := reportColumns(def, query.Request{
		GroupBy: []string{"customer"},
		Aggregates: []query.Aggregate{
			{Field: "*", Function: "COUNT"},
			{Field: "amount", Function: "SUM", Alias: "total_amount"},
		},
	})
	want := []string{"customer", "count_all", "total_amount"}
	if len(columns) != len(want) {
		t.Fatalf("unexpected columns: %#v", columns)
	}
	for i := range want {
		if columns[i] != want[i] { t.Fatalf("columns = %#v, want %#v", columns, want) }
	}
}

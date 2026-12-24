package seed

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/incurl/nodra-desk/platform/documents"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

// AccountingInventory creates repeatable starter master data for the Accounting
// and Inventory modules. It deliberately does not create posted transactions,
// company registrations, or statutory tax rates.
func AccountingInventory(ctx context.Context, runtime DocumentRuntime) (Summary, error) {
	if runtime == nil {
		return Summary{}, errors.New("document runtime is required")
	}

	summary := Summary{}
	create := func(doctype, name string, values map[string]any) error {
		request := platformruntime.Request{
			Resource: doctype,
			Method:   doctype + ".get",
			Role:     "Administrator",
			Document: name,
		}
		_, err := runtime.Get(ctx, request)
		if err == nil {
			summary.Skipped++
			return nil
		}
		if !errors.Is(err, documents.ErrNotFound) {
			return fmt.Errorf("check %s %s: %w", doctype, name, err)
		}
		request.Method = doctype + ".create"
		request.Values = values
		if err := runtime.Create(ctx, request); err != nil {
			return fmt.Errorf("create %s %s: %w", doctype, name, err)
		}
		summary.Created++
		return nil
	}

	// Chart of accounts: parent groups are created before their children.
	groups := []struct {
		name, title, root, parent string
	}{
		{"AG-ASSETS", "Assets", "Asset", ""},
		{"AG-CURRENT-ASSETS", "Current Assets", "Asset", "AG-ASSETS"},
		{"AG-CASH-BANK", "Cash and Bank", "Asset", "AG-CURRENT-ASSETS"},
		{"AG-RECEIVABLES", "Accounts Receivable", "Asset", "AG-CURRENT-ASSETS"},
		{"AG-STOCK", "Stock in Hand", "Asset", "AG-CURRENT-ASSETS"},
		{"AG-FIXED-ASSETS", "Fixed Assets", "Asset", "AG-ASSETS"},
		{"AG-LIABILITIES", "Liabilities", "Liability", ""},
		{"AG-CURRENT-LIABILITIES", "Current Liabilities", "Liability", "AG-LIABILITIES"},
		{"AG-PAYABLES", "Accounts Payable", "Liability", "AG-CURRENT-LIABILITIES"},
		{"AG-STATUTORY", "Duties and Taxes", "Liability", "AG-CURRENT-LIABILITIES"},
		{"AG-EQUITY", "Equity", "Equity", ""},
		{"AG-INCOME", "Income", "Income", ""},
		{"AG-SALES", "Sales Accounts", "Income", "AG-INCOME"},
		{"AG-OTHER-INCOME", "Other Income", "Income", "AG-INCOME"},
		{"AG-EXPENSES", "Expenses", "Expense", ""},
		{"AG-DIRECT-EXPENSES", "Direct Expenses", "Expense", "AG-EXPENSES"},
		{"AG-PURCHASES", "Purchase Accounts", "Expense", "AG-DIRECT-EXPENSES"},
		{"AG-INDIRECT-EXPENSES", "Indirect Expenses", "Expense", "AG-EXPENSES"},
	}
	for _, group := range groups {
		values := map[string]any{
			"group_name": group.title, "root_type": group.root,
			"is_group": true, "affects_gross_profit": false,
		}
		if group.parent != "" {
			values["parent_group"] = group.parent
		}
		if err := create("AccountGroup", group.name, values); err != nil {
			return summary, err
		}
	}

	ledgers := []struct {
		name, title, group, accountType, normal string
	}{
		{"LED-CASH", "Cash", "AG-CASH-BANK", "Asset", "Debit"},
		{"LED-BANK", "Main Bank", "AG-CASH-BANK", "Asset", "Debit"},
		{"LED-DEBTORS", "Sundry Debtors", "AG-RECEIVABLES", "Asset", "Debit"},
		{"LED-STOCK", "Stock in Hand", "AG-STOCK", "Asset", "Debit"},
		{"LED-FIXED-ASSETS", "Fixed Assets", "AG-FIXED-ASSETS", "Asset", "Debit"},
		{"LED-CREDITORS", "Sundry Creditors", "AG-PAYABLES", "Liability", "Credit"},
		{"LED-OUTPUT-TAX", "Output GST Payable", "AG-STATUTORY", "Liability", "Credit"},
		{"LED-INPUT-TAX", "Input GST Credit", "AG-CURRENT-ASSETS", "Asset", "Debit"},
		{"LED-TDS-PAYABLE", "TDS Payable", "AG-STATUTORY", "Liability", "Credit"},
		{"LED-TCS-PAYABLE", "TCS Payable", "AG-STATUTORY", "Liability", "Credit"},
		{"LED-CAPITAL", "Owner Capital", "AG-EQUITY", "Equity", "Credit"},
		{"LED-SALES", "Sales", "AG-SALES", "Income", "Credit"},
		{"LED-OTHER-INCOME", "Other Income", "AG-OTHER-INCOME", "Income", "Credit"},
		{"LED-PURCHASES", "Purchases", "AG-PURCHASES", "Expense", "Debit"},
		{"LED-COGS", "Cost of Goods Sold", "AG-DIRECT-EXPENSES", "Expense", "Debit"},
		{"LED-FREIGHT", "Freight and Carriage", "AG-DIRECT-EXPENSES", "Expense", "Debit"},
		{"LED-OFFICE-EXP", "Office Expenses", "AG-INDIRECT-EXPENSES", "Expense", "Debit"},
	}
	for _, ledger := range ledgers {
		if err := create("AccountLedger", ledger.name, map[string]any{
			"ledger_name": ledger.title, "account_group": ledger.group,
			"account_type": ledger.accountType, "normal_balance": ledger.normal,
			"opening_balance": 0, "opening_balance_side": ledger.normal,
			"party_type": "None", "is_bill_wise": false,
			"is_reconciliation_enabled": false, "is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	if err := create("CostCenter", "CC-MAIN", map[string]any{
		"cost_center_name": "Main Cost Center", "is_group": false, "is_active": true,
	}); err != nil {
		return summary, err
	}

	voucherTypes := []struct{ name, title, category, prefix string }{
		{"VT-JOURNAL", "Journal", "Journal", "JV"},
		{"VT-PAYMENT", "Payment", "Payment", "PAY"},
		{"VT-RECEIPT", "Receipt", "Receipt", "REC"},
		{"VT-CONTRA", "Contra", "Contra", "CON"},
		{"VT-SALES", "Sales", "Sales", "SAL"},
		{"VT-PURCHASE", "Purchase", "Purchase", "PUR"},
		{"VT-DEBIT-NOTE", "Debit Note", "Debit Note", "DN"},
		{"VT-CREDIT-NOTE", "Credit Note", "Credit Note", "CN"},
	}
	for _, voucher := range voucherTypes {
		if err := create("VoucherType", voucher.name, map[string]any{
			"voucher_type_name": voucher.title, "category": voucher.category,
			"prefix": voucher.prefix, "next_number": 1, "number_width": 5, "is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	// India financial year (April-March) and its twelve posting periods.
	now := time.Now()
	startYear := now.Year()
	if now.Month() < time.April {
		startYear--
	}
	start := time.Date(startYear, time.April, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(startYear+1, time.March, 31, 0, 0, 0, 0, time.UTC)
	fyName := fmt.Sprintf("%d-%02d", startYear, (startYear+1)%100)
	fyID := "FY-" + fmt.Sprintf("%04d", startYear)
	if err := create("FiscalYear", fyID, map[string]any{
		"year_name": fyName, "start_date": start.Format("2006-01-02"),
		"end_date": end.Format("2006-01-02"), "status": "Open", "is_current": true,
	}); err != nil {
		return summary, err
	}
	for month := 0; month < 12; month++ {
		periodStart := start.AddDate(0, month, 0)
		periodEnd := periodStart.AddDate(0, 1, -1)
		periodID := fmt.Sprintf("AP-%04d-%02d", startYear, month+1)
		if err := create("AccountingPeriod", periodID, map[string]any{
			"period_name": periodStart.Format("January 2006"), "fiscal_year": fyID,
			"start_date": periodStart.Format("2006-01-02"),
			"end_date": periodEnd.Format("2006-01-02"), "status": "Open",
		}); err != nil {
			return summary, err
		}
	}

	units := []struct {
		name, title, symbol string
		places int
	}{
		{"UOM-NOS", "Numbers", "Nos", 0},
		{"UOM-KG", "Kilogram", "kg", 3},
		{"UOM-GRAM", "Gram", "g", 3},
		{"UOM-TON", "Metric Tonne", "MT", 3},
		{"UOM-LTR", "Litre", "L", 3},
		{"UOM-MTR", "Metre", "m", 3},
		{"UOM-BOX", "Box", "Box", 0},
		{"UOM-BAG", "Bag", "Bag", 0},
	}
	for _, unit := range units {
		if err := create("UnitOfMeasure", unit.name, map[string]any{
			"unit_name": unit.title, "symbol": unit.symbol,
			"decimal_places": unit.places, "is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	conversions := []struct {
		name, from, to string
		factor float64
	}{
		{"UOMC-GRAM-KG", "UOM-GRAM", "UOM-KG", 0.001},
		{"UOMC-KG-GRAM", "UOM-KG", "UOM-GRAM", 1000},
		{"UOMC-TON-KG", "UOM-TON", "UOM-KG", 1000},
		{"UOMC-KG-TON", "UOM-KG", "UOM-TON", 0.001},
	}
	for _, conversion := range conversions {
		if err := create("UnitOfMeasureConversion", conversion.name, map[string]any{
			"from_unit": conversion.from, "to_unit": conversion.to,
			"conversion_factor": conversion.factor, "is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	itemGroups := []struct{ name, title, parent string; group bool }{
		{"IG-STOCK", "Stock Items", "", true},
		{"IG-RAW", "Raw Materials", "IG-STOCK", false},
		{"IG-FINISHED", "Finished Goods", "IG-STOCK", false},
		{"IG-CONSUMABLES", "Consumables", "IG-STOCK", false},
	}
	for _, itemGroup := range itemGroups {
		values := map[string]any{"item_group_name": itemGroup.title, "is_group": itemGroup.group, "is_active": true}
		if itemGroup.parent != "" {
			values["parent_item_group"] = itemGroup.parent
		}
		if err := create("ItemGroup", itemGroup.name, values); err != nil {
			return summary, err
		}
	}

	if err := create("Warehouse", "WH-ALL", map[string]any{
		"warehouse_name": "All Warehouses", "is_group": true, "is_active": true,
	}); err != nil {
		return summary, err
	}
	if err := create("Warehouse", "WH-MAIN", map[string]any{
		"warehouse_name": "Main Warehouse", "parent_warehouse": "WH-ALL",
		"is_group": false, "is_active": true,
	}); err != nil {
		return summary, err
	}

	gstCategories := []struct{ name, title, code, treatment string; credit bool }{
		{"GSTCAT-TAXABLE", "Taxable", "TAXABLE", "Taxable", true},
		{"GSTCAT-EXEMPT", "Exempt", "EXEMPT", "Exempt", false},
		{"GSTCAT-NIL", "Nil Rated", "NIL", "Nil Rated", false},
		{"GSTCAT-ZERO", "Zero Rated", "ZERO", "Zero Rated", true},
		{"GSTCAT-NON-GST", "Non GST", "NON-GST", "Non GST", false},
	}
	for _, category := range gstCategories {
		if err := create("GSTTaxCategory", category.name, map[string]any{
			"category_name": category.title, "category_code": category.code,
			"treatment": category.treatment, "input_tax_credit_eligible": category.credit,
			"is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	taxTypes := []struct{ name, title, code, family string }{
		{"TAX-GST", "Goods and Services Tax", "GST", "GST"},
		{"TAX-TDS", "Tax Deducted at Source", "TDS", "TDS"},
		{"TAX-TCS", "Tax Collected at Source", "TCS", "TCS"},
		{"TAX-CUSTOM", "Other / Custom Tax", "CUSTOM", "Custom"},
	}
	for _, taxType := range taxTypes {
		if err := create("TaxType", taxType.name, map[string]any{
			"tax_name": taxType.title, "tax_code": taxType.code,
			"tax_family": taxType.family, "calculation_method": "Percentage",
			"default_rate": 0, "recoverable": false, "is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	return summary, nil
}

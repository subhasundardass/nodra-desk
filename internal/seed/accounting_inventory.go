package seed

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/incurl/nodra-desk/platform/documents"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

// AccountingInventoryRuntime exposes only the runtime operations required by
// the starter master-data seeder.
type AccountingInventoryRuntime interface {
	List(context.Context, platformruntime.Request, documents.ListOptions) (documents.ListResult, error)
	CreateWithResult(context.Context, platformruntime.Request) (string, error)
}

// AccountingInventory creates repeatable starter master data for Accounting
// and Inventory. It does not fabricate company registrations, statutory rates,
// opening balances, or posted transactions.
func AccountingInventory(ctx context.Context, runtime AccountingInventoryRuntime) (Summary, error) {
	if runtime == nil {
		return Summary{}, errors.New("accounting and inventory runtime is required")
	}

	summary := Summary{}
	create := func(doctype string, filters map[string]string, values map[string]any) (string, error) {
		request := platformruntime.WithRolePermissions(platformruntime.Request{
			Resource: doctype,
			Method:   doctype + ".get",
			Role:     "Administrator",
		}, map[string][]string{
			"Administrator": {doctype + ":read", doctype + ":create"},
		})
		found, err := runtime.List(ctx, request, documents.ListOptions{Filters: filters, Limit: 2})
		if err != nil {
			return "", fmt.Errorf("check existing %s seed: %w", doctype, err)
		}
		if found.Total > 1 {
			return "", fmt.Errorf("seed key for %s is not unique: %v", doctype, filters)
		}
		if len(found.Items) == 1 {
			summary.Skipped++
			return found.Items[0].Name, nil
		}
		request.Method = doctype + ".create"
		request.Values = values
		name, err := runtime.CreateWithResult(ctx, request)
		if err != nil {
			return "", fmt.Errorf("create %s seed: %w", doctype, err)
		}
		summary.Created++
		return name, nil
	}

	groups := []struct {
		key, title, root, parent string
	}{
		{"assets", "Assets", "Asset", ""},
		{"current_assets", "Current Assets", "Asset", "assets"},
		{"cash_bank", "Cash and Bank", "Asset", "current_assets"},
		{"receivables", "Accounts Receivable", "Asset", "current_assets"},
		{"stock", "Stock in Hand", "Asset", "current_assets"},
		{"fixed_assets", "Fixed Assets", "Asset", "assets"},
		{"liabilities", "Liabilities", "Liability", ""},
		{"current_liabilities", "Current Liabilities", "Liability", "liabilities"},
		{"payables", "Accounts Payable", "Liability", "current_liabilities"},
		{"statutory", "Duties and Taxes", "Liability", "current_liabilities"},
		{"equity", "Equity", "Equity", ""},
		{"income", "Income", "Income", ""},
		{"sales", "Sales Accounts", "Income", "income"},
		{"other_income", "Other Income", "Income", "income"},
		{"expenses", "Expenses", "Expense", ""},
		{"direct_expenses", "Direct Expenses", "Expense", "expenses"},
		{"purchases", "Purchase Accounts", "Expense", "direct_expenses"},
		{"indirect_expenses", "Indirect Expenses", "Expense", "expenses"},
	}
	groupNames := make(map[string]string, len(groups))
	for _, group := range groups {
		values := map[string]any{"group_name": group.title, "root_type": group.root, "is_group": true}
		if group.parent != "" {
			values["parent_group"] = groupNames[group.parent]
		}
		name, err := create("AccountGroup", map[string]string{"group_name": group.title}, values)
		if err != nil {
			return summary, err
		}
		groupNames[group.key] = name
	}

	ledgers := []struct {
		key, title, group, accountType, normal string
	}{
		{"cash", "Cash", "cash_bank", "Asset", "Debit"},
		{"bank", "Main Bank", "cash_bank", "Asset", "Debit"},
		{"debtors", "Sundry Debtors", "receivables", "Asset", "Debit"},
		{"stock", "Stock in Hand", "stock", "Asset", "Debit"},
		{"fixed_assets", "Fixed Assets", "fixed_assets", "Asset", "Debit"},
		{"creditors", "Sundry Creditors", "payables", "Liability", "Credit"},
		{"output_gst", "Output GST Payable", "statutory", "Liability", "Credit"},
		{"input_gst", "Input GST Credit", "current_assets", "Asset", "Debit"},
		{"tds", "TDS Payable", "statutory", "Liability", "Credit"},
		{"tcs", "TCS Payable", "statutory", "Liability", "Credit"},
		{"capital", "Owner Capital", "equity", "Equity", "Credit"},
		{"sales", "Sales", "sales", "Income", "Credit"},
		{"other_income", "Other Income", "other_income", "Income", "Credit"},
		{"purchases", "Purchases", "purchases", "Expense", "Debit"},
		{"cogs", "Cost of Goods Sold", "direct_expenses", "Expense", "Debit"},
		{"freight", "Freight and Carriage", "direct_expenses", "Expense", "Debit"},
		{"office_expenses", "Office Expenses", "indirect_expenses", "Expense", "Debit"},
	}
	ledgerNames := make(map[string]string, len(ledgers))
	for _, ledger := range ledgers {
		name, err := create("AccountLedger", map[string]string{"ledger_name": ledger.title}, map[string]any{
			"ledger_name": ledger.title, "account_group": groupNames[ledger.group],
			"account_type": ledger.accountType, "normal_balance": ledger.normal,
			"opening_balance": 0, "opening_balance_side": ledger.normal,
			"party_type": "None", "is_bill_wise": false,
			"is_reconciliation_enabled": false, "is_active": true,
		})
		if err != nil {
			return summary, err
		}
		ledgerNames[ledger.key] = name
	}

	if _, err := create("CostCenter", map[string]string{"cost_center_name": "Main Cost Center"}, map[string]any{
		"cost_center_name": "Main Cost Center", "is_group": false, "is_active": true,
	}); err != nil {
		return summary, err
	}

	voucherTypes := []struct{ title, category, prefix string }{
		{"Journal", "Journal", "JV"}, {"Payment", "Payment", "PAY"},
		{"Receipt", "Receipt", "REC"}, {"Contra", "Contra", "CON"},
		{"Sales", "Sales", "SAL"}, {"Purchase", "Purchase", "PUR"},
		{"Debit Note", "Debit Note", "DN"}, {"Credit Note", "Credit Note", "CN"},
	}
	for _, voucher := range voucherTypes {
		if _, err := create("VoucherType", map[string]string{"voucher_type_name": voucher.title}, map[string]any{
			"voucher_type_name": voucher.title, "category": voucher.category,
			"prefix": voucher.prefix, "next_number": 1, "number_width": 5, "is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	now := time.Now()
	startYear := now.Year()
	if now.Month() < time.April {
		startYear--
	}
	start := time.Date(startYear, time.April, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(startYear+1, time.March, 31, 0, 0, 0, 0, time.UTC)
	fyName := fmt.Sprintf("%d-%02d", startYear, (startYear+1)%100)
	fyID, err := create("FiscalYear", map[string]string{"year_name": fyName}, map[string]any{
		"year_name": fyName, "start_date": start.Format("2006-01-02"),
		"end_date": end.Format("2006-01-02"), "status": "Open", "is_current": true,
	})
	if err != nil {
		return summary, err
	}
	for month := 0; month < 12; month++ {
		periodStart := start.AddDate(0, month, 0)
		periodEnd := periodStart.AddDate(0, 1, -1)
		periodName := periodStart.Format("January 2006")
		if _, err := create("AccountingPeriod", map[string]string{
			"period_name": periodName, "fiscal_year": fyID,
		}, map[string]any{
			"period_name": periodName, "fiscal_year": fyID,
			"start_date": periodStart.Format("2006-01-02"),
			"end_date": periodEnd.Format("2006-01-02"), "status": "Open",
		}); err != nil {
			return summary, err
		}
	}

	units := []struct {
		title, symbol string
		places int
	}{
		{"Numbers", "Nos", 0}, {"Kilogram", "kg", 3}, {"Gram", "g", 3},
		{"Metric Tonne", "MT", 3}, {"Litre", "L", 3}, {"Metre", "m", 3},
		{"Box", "Box", 0}, {"Bag", "Bag", 0},
	}
	unitNames := make(map[string]string, len(units))
	for _, unit := range units {
		name, err := create("UnitOfMeasure", map[string]string{"symbol": unit.symbol}, map[string]any{
			"unit_name": unit.title, "symbol": unit.symbol,
			"decimal_places": unit.places, "is_active": true,
		})
		if err != nil {
			return summary, err
		}
		unitNames[unit.symbol] = name
	}
	conversions := []struct {
		from, to string
		factor float64
	}{
		{"g", "kg", 0.001}, {"kg", "g", 1000},
		{"MT", "kg", 1000}, {"kg", "MT", 0.001},
	}
	for _, conversion := range conversions {
		if _, err := create("UnitOfMeasureConversion", map[string]string{
			"from_unit": unitNames[conversion.from], "to_unit": unitNames[conversion.to],
		}, map[string]any{
			"from_unit": unitNames[conversion.from], "to_unit": unitNames[conversion.to],
			"conversion_factor": conversion.factor, "is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	itemGroups := []struct {
		title, parent string
		group bool
	}{
		{"Stock Items", "", true}, {"Raw Materials", "Stock Items", false},
		{"Finished Goods", "Stock Items", false}, {"Consumables", "Stock Items", false},
	}
	itemGroupNames := make(map[string]string, len(itemGroups))
	for _, itemGroup := range itemGroups {
		values := map[string]any{"item_group_name": itemGroup.title, "is_group": itemGroup.group, "is_active": true}
		if itemGroup.parent != "" {
			values["parent_item_group"] = itemGroupNames[itemGroup.parent]
		}
		name, err := create("ItemGroup", map[string]string{"item_group_name": itemGroup.title}, values)
		if err != nil {
			return summary, err
		}
		itemGroupNames[itemGroup.title] = name
	}

	allWarehouses, err := create("Warehouse", map[string]string{"warehouse_name": "All Warehouses"}, map[string]any{
		"warehouse_name": "All Warehouses", "is_group": true, "is_active": true,
	})
	if err != nil {
		return summary, err
	}
	if _, err := create("Warehouse", map[string]string{"warehouse_name": "Main Warehouse"}, map[string]any{
		"warehouse_name": "Main Warehouse", "parent_warehouse": allWarehouses,
		"is_group": false, "is_active": true,
	}); err != nil {
		return summary, err
	}

	gstCategories := []struct {
		title, code, treatment string
		credit bool
	}{
		{"Taxable", "TAXABLE", "Taxable", true},
		{"Exempt", "EXEMPT", "Exempt", false},
		{"Nil Rated", "NIL", "Nil Rated", false},
		{"Zero Rated", "ZERO", "Zero Rated", true},
		{"Non GST", "NON-GST", "Non GST", false},
	}
	for _, category := range gstCategories {
		if _, err := create("GSTTaxCategory", map[string]string{"category_code": category.code}, map[string]any{
			"category_name": category.title, "category_code": category.code,
			"treatment": category.treatment, "input_tax_credit_eligible": category.credit,
			"is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	taxTypes := []struct{ title, code, family string }{
		{"Goods and Services Tax", "GST", "GST"},
		{"Tax Deducted at Source", "TDS", "TDS"},
		{"Tax Collected at Source", "TCS", "TCS"},
		{"Other / Custom Tax", "CUSTOM", "Custom"},
	}
	for _, taxType := range taxTypes {
		if _, err := create("TaxType", map[string]string{"tax_code": taxType.code}, map[string]any{
			"tax_name": taxType.title, "tax_code": taxType.code,
			"tax_family": taxType.family, "calculation_method": "Percentage",
			"default_rate": 0, "recoverable": false, "is_active": true,
		}); err != nil {
			return summary, err
		}
	}

	_ = ledgerNames // Keep the generated ledger references available for future seed extensions.
	return summary, nil
}

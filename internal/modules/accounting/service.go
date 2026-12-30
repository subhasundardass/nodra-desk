package accounting

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"


	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/hooks"
)

const (
	accountTransactionDocType = "AccountTransaction"
	receiptEntryDocType      = "ReceiptEntry"
	accountLedgerEntryDocType = "AccountLedgerEntry"
	accountTable               = "tbl_account"
	ledgerTable                = "tbl_accountledgerentry"
	ledgerSeriesPattern        = "ALE-YY-########"
)

// Service posts submitted accounting vouchers to the append-only account ledger.
type Service struct {
	db      *sql.DB
	dialect string
}

// Balance contains account totals in minor currency units (for INR, paise).
type Balance struct {
	DebitMinor  int64
	CreditMinor int64
	NetMinor    int64 // DebitMinor - CreditMinor.
}

// NewService creates an AccountingService backed by the application's shared SQL pool.
func NewService(db *sql.DB, dialect string) (*Service, error) {
	if db == nil {
		return nil, errors.New("accounting database is required")
	}
	if dialect != "sqlite" && dialect != "postgres" {
		return nil, fmt.Errorf("unsupported accounting database dialect %q", dialect)
	}
	return &Service{db: db, dialect: dialect}, nil
}

// RegisterHooks connects posting and reversal to the transactional document lifecycle.
func (s *Service) RegisterHooks(registry *hooks.Registry) error {
	if s == nil || s.db == nil {
		return errors.New("accounting service is not configured")
	}
	if registry == nil {
		return errors.New("accounting hook registry is required")
	}
	if err := registry.RegisterTransactional("before_submit", s.beforeSubmit); err != nil {
		return fmt.Errorf("register accounting submit hook: %w", err)
	}
	if err := registry.RegisterTransactional("before_cancel", s.beforeCancel); err != nil {
		return fmt.Errorf("register accounting cancel hook: %w", err)
	}
	if err := registry.Register("before_create", s.protectLedgerCreate); err != nil {
		return fmt.Errorf("register ledger create guard: %w", err)
	}
	if err := registry.Register("before_update", s.protectUpdates); err != nil {
		return fmt.Errorf("register accounting update guard: %w", err)
	}
	if err := registry.Register("before_delete", s.protectDeletes); err != nil {
		return fmt.Errorf("register accounting delete guard: %w", err)
	}
	return nil
}

func (s *Service) protectLedgerCreate(value any) error {
	doc, ok := value.(*documents.Document)
	if ok && doc != nil && doc.DocType == accountLedgerEntryDocType {
		return errors.New("AccountLedgerEntry is system-managed and cannot be created directly")
	}
	return nil
}

func (s *Service) protectUpdates(value any) error {
	doc, ok := value.(*documents.Document)
	if !ok || doc == nil {
		return nil
	}
	if doc.DocType == accountLedgerEntryDocType {
		return errors.New("AccountLedgerEntry is append-only and cannot be modified")
	}
	if (doc.DocType == accountTransactionDocType || doc.DocType == receiptEntryDocType) && doc.DocStatus != documents.DocStatusDraft {
		return errors.New("submitted or cancelled accounting transactions cannot be modified")
	}
	return nil
}

func (s *Service) protectDeletes(value any) error {
	doc, ok := value.(*documents.Document)
	if !ok || doc == nil {
		return nil
	}
	if doc.DocType == accountLedgerEntryDocType {
		return errors.New("AccountLedgerEntry is append-only and cannot be deleted")
	}
	if (doc.DocType == accountTransactionDocType || doc.DocType == receiptEntryDocType) && doc.DocStatus != documents.DocStatusDraft {
		return errors.New("submitted or cancelled accounting transactions cannot be deleted")
	}
	return nil
}

func (s *Service) beforeSubmit(ctx context.Context, tx *sql.Tx, value any) error {
	doc, ok := value.(*documents.Document)
	if !ok || doc == nil {
		return nil
	}
	if doc.DocType == accountLedgerEntryDocType {
		return errors.New("AccountLedgerEntry is system-managed and cannot be submitted directly")
	}
	switch doc.DocType {
	case accountTransactionDocType:
		return s.post(ctx, tx, doc)
	case receiptEntryDocType:
		return s.postReceipt(ctx, tx, doc)
	default:
		return nil
	}
}

func (s *Service) beforeCancel(ctx context.Context, tx *sql.Tx, value any) error {
	doc, ok := value.(*documents.Document)
	if !ok || doc == nil {
		return nil
	}
	if doc.DocType == accountLedgerEntryDocType {
		return errors.New("AccountLedgerEntry is system-managed and cannot be cancelled directly")
	}
	switch doc.DocType {
	case accountTransactionDocType:
		return s.reverse(ctx, tx, doc)
	case receiptEntryDocType:
		return s.reverseVoucher(ctx, tx, doc, receiptEntryDocType)
	default:
		return nil
	}
}

type transactionLine struct {
	account string
	debit   int64
	credit  int64
	remarks string
}

func (s *Service) post(ctx context.Context, tx *sql.Tx, doc *documents.Document) error {
	company, ok := doc.Values["company"].(string)
	if !ok || strings.TrimSpace(company) == "" {
		return errors.New("accounting transaction company is required")
	}
	postingDate, err := dateValue(doc.Values["posting_date"])
	if err != nil {
		return fmt.Errorf("accounting transaction posting date: %w", err)
	}
	lines, err := parseLines(doc.Values["items"])
	if err != nil {
		return err
	}
	if len(lines) < 2 {
		return errors.New("accounting transaction requires at least two account lines")
	}

	var totalDebit, totalCredit int64
	for i, line := range lines {
		if line.account == "" {
			return fmt.Errorf("account line %d: account is required", i+1)
		}
		if line.debit < 0 || line.credit < 0 {
			return fmt.Errorf("account line %d: debit and credit cannot be negative", i+1)
		}
		if (line.debit > 0) == (line.credit > 0) {
			return fmt.Errorf("account line %d: enter either a debit or a credit amount", i+1)
		}
		if line.debit > 0 && totalDebit > int64(^uint64(0)>>1)-line.debit {
			return errors.New("total debit exceeds supported amount")
		}
		if line.credit > 0 && totalCredit > int64(^uint64(0)>>1)-line.credit {
			return errors.New("total credit exceeds supported amount")
		}
		totalDebit += line.debit
		totalCredit += line.credit
		if err := s.validateAccount(ctx, tx, company, line.account); err != nil {
			return fmt.Errorf("account line %d: %w", i+1, err)
		}
	}
	if totalDebit == 0 || totalDebit != totalCredit {
		return fmt.Errorf("accounting transaction is not balanced: debit %s, credit %s", formatMinor(totalDebit), formatMinor(totalCredit))
	}

	var existing int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM "+ledgerTable+" WHERE voucher_type = "+s.placeholder(1)+" AND voucher_no = "+s.placeholder(2)+" AND is_reversal = "+s.falseLiteral(),
		accountTransactionDocType, doc.Name,
	).Scan(&existing); err != nil {
		return fmt.Errorf("check existing account ledger entries: %w", err)
	}
	if existing != 0 {
		return fmt.Errorf("account ledger entries already exist for %s %q", accountTransactionDocType, doc.Name)
	}

	parentRemarks, _ := doc.Values["remarks"].(string)
	for i, line := range lines {
		name, err := s.nextLedgerName(ctx, tx)
		if err != nil {
			return err
		}
		remarks := line.remarks
		if remarks == "" {
			remarks = parentRemarks
		}
		if err := s.insertLedgerEntry(ctx, tx, ledgerInsert{
			name: name, owner: doc.Owner, company: company, account: line.account,
			postingDate: postingDate, voucherType: accountTransactionDocType,
			voucherNo: doc.Name, detailNo: i + 1, debit: line.debit, credit: line.credit,
			remarks: remarks,
		}); err != nil {
			return fmt.Errorf("post account line %d: %w", i+1, err)
		}
	}
	return nil
}

func (s *Service) reverse(ctx context.Context, tx *sql.Tx, doc *documents.Document) error {
	return s.reverseVoucher(ctx, tx, doc, accountTransactionDocType)
}

func (s *Service) reverseVoucher(ctx context.Context, tx *sql.Tx, doc *documents.Document, voucherType string) error {
	rows, err := tx.QueryContext(ctx,
		"SELECT name, company, account, posting_date, voucher_detail_no, debit, credit, remarks FROM "+ledgerTable+
			" WHERE voucher_type = "+s.placeholder(1)+" AND voucher_no = "+s.placeholder(2)+" AND is_reversal = "+s.falseLiteral()+
			" ORDER BY voucher_detail_no",
		voucherType, doc.Name,
	)
	if err != nil {
		return fmt.Errorf("load original account ledger entries: %w", err)
	}
	type originalEntry struct {
		name, company, account, postingDate, remarks string
		detailNo int
		debit, credit int64
	}
	originals := make([]originalEntry, 0)
	for rows.Next() {
		var entry originalEntry
		var debitValue, creditValue any
		var remarks sql.NullString
		if err := rows.Scan(&entry.name, &entry.company, &entry.account, &entry.postingDate, &entry.detailNo, &debitValue, &creditValue, &remarks); err != nil {
			rows.Close()
			return fmt.Errorf("read original account ledger entry: %w", err)
		}
		entry.remarks = remarks.String
		entry.debit, err = minorValue(debitValue)
		if err != nil {
			rows.Close()
			return fmt.Errorf("read original ledger debit: %w", err)
		}
		entry.credit, err = minorValue(creditValue)
		if err != nil {
			rows.Close()
			return fmt.Errorf("read original ledger credit: %w", err)
		}
		originals = append(originals, entry)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if len(originals) == 0 {
		return fmt.Errorf("cannot cancel %s %q: no original account ledger entries were found", accountTransactionDocType, doc.Name)
	}

	var reversed int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM "+ledgerTable+" WHERE voucher_type = "+s.placeholder(1)+" AND voucher_no = "+s.placeholder(2)+" AND is_reversal = "+s.trueLiteral(),
		voucherType, doc.Name,
	).Scan(&reversed); err != nil {
		return fmt.Errorf("check existing reversal entries: %w", err)
	}
	if reversed != 0 {
		return fmt.Errorf("reversal entries already exist for %s %q", accountTransactionDocType, doc.Name)
	}

	for _, original := range originals {
		name, err := s.nextLedgerName(ctx, tx)
		if err != nil {
			return err
		}
		if err := s.insertLedgerEntry(ctx, tx, ledgerInsert{
			name: name, owner: doc.Owner, company: original.company, account: original.account,
			postingDate: original.postingDate, voucherType: accountTransactionDocType,
			voucherNo: doc.Name, detailNo: original.detailNo, debit: original.credit,
			credit: original.debit, isReversal: true, reversalOf: original.name,
			remarks: "Reversal of " + original.name,
		}); err != nil {
			return fmt.Errorf("reverse account ledger entry %q: %w", original.name, err)
		}
	}
	return nil
}

func (s *Service) postReceipt(ctx context.Context, tx *sql.Tx, doc *documents.Document) error {
	company, ok := doc.Values["company"].(string)
	if !ok || strings.TrimSpace(company) == "" {
		return errors.New("receipt company is required")
	}
	postingDate, err := dateValue(doc.Values["posting_date"])
	if err != nil {
		return fmt.Errorf("receipt posting date: %w", err)
	}
	cashAccount, _ := doc.Values["cash_bank_account"].(string)
	cashAccount = strings.TrimSpace(cashAccount)
	receivedFrom, _ := doc.Values["received_from_account"].(string)
	receivedFrom = strings.TrimSpace(receivedFrom)
	if cashAccount == "" || receivedFrom == "" {
		return errors.New("cash/bank account and received-from account are required")
	}
	if cashAccount == receivedFrom {
		return errors.New("cash/bank account and received-from account must be different")
	}
	amount, err := minorValue(doc.Values["amount"])
	if err != nil {
		return fmt.Errorf("receipt amount: %w", err)
	}
	if amount <= 0 {
		return errors.New("receipt amount must be greater than zero")
	}
	if err := s.validateAccount(ctx, tx, company, cashAccount); err != nil {
		return fmt.Errorf("cash/bank account: %w", err)
	}
	var accountType string
	if err := tx.QueryRowContext(ctx,
		"SELECT account_type FROM "+accountTable+" WHERE name = "+s.placeholder(1), cashAccount,
	).Scan(&accountType); err != nil {
		return fmt.Errorf("load cash/bank account type: %w", err)
	}
	if accountType != "Cash" && accountType != "Bank" {
		return fmt.Errorf("account %q must have Account Type Cash or Bank", cashAccount)
	}
	if err := s.validateAccount(ctx, tx, company, receivedFrom); err != nil {
		return fmt.Errorf("received-from account: %w", err)
	}
	var existing int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM "+ledgerTable+" WHERE voucher_type = "+s.placeholder(1)+" AND voucher_no = "+s.placeholder(2)+" AND is_reversal = "+s.falseLiteral(),
		receiptEntryDocType, doc.Name,
	).Scan(&existing); err != nil {
		return fmt.Errorf("check existing receipt ledger entries: %w", err)
	}
	if existing != 0 {
		return fmt.Errorf("account ledger entries already exist for %s %q", receiptEntryDocType, doc.Name)
	}
	remarks, _ := doc.Values["remarks"].(string)
	lines := []ledgerInsert{
		{owner: doc.Owner, company: company, account: cashAccount, postingDate: postingDate, voucherType: receiptEntryDocType, voucherNo: doc.Name, detailNo: 1, debit: amount, remarks: remarks},
		{owner: doc.Owner, company: company, account: receivedFrom, postingDate: postingDate, voucherType: receiptEntryDocType, voucherNo: doc.Name, detailNo: 2, credit: amount, remarks: remarks},
	}
	for i := range lines {
		name, err := s.nextLedgerName(ctx, tx)
		if err != nil {
			return err
		}
		lines[i].name = name
		if err := s.insertLedgerEntry(ctx, tx, lines[i]); err != nil {
			return fmt.Errorf("post receipt ledger line %d: %w", i+1, err)
		}
	}
	return nil
}

func (s *Service) validateAccount(ctx context.Context, tx *sql.Tx, company, account string) error {
	var accountCompany string
	var isGroup, isActive bool
	err := tx.QueryRowContext(ctx,
		"SELECT company, is_group, is_active FROM "+accountTable+" WHERE name = "+s.placeholder(1),
		account,
	).Scan(&accountCompany, &isGroup, &isActive)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("account %q does not exist", account)
	}
	if err != nil {
		return fmt.Errorf("load account %q: %w", account, err)
	}
	if accountCompany != company {
		return fmt.Errorf("account %q belongs to company %q, not %q", account, accountCompany, company)
	}
	if isGroup {
		return fmt.Errorf("account %q is a group account; select a ledger account", account)
	}
	if !isActive {
		return fmt.Errorf("account %q is inactive", account)
	}
	return nil
}

type ledgerInsert struct {
	name, owner, company, account, postingDate, voucherType, voucherNo string
	detailNo int
	debit, credit int64
	isReversal bool
	reversalOf, remarks string
}

func (s *Service) insertLedgerEntry(ctx context.Context, tx *sql.Tx, entry ledgerInsert) error {
	columns := "name, owner, created_at, updated_at, revision, docstatus, company, account, posting_date, voucher_type, voucher_no, voucher_detail_no, debit, credit, is_reversal, reversal_of, remarks"
	values := []string{
		s.placeholder(1), s.placeholder(2), "CURRENT_TIMESTAMP", "CURRENT_TIMESTAMP", "1", "0",
		s.placeholder(3), s.placeholder(4), s.placeholder(5), s.placeholder(6), s.placeholder(7),
		s.placeholder(8), s.placeholder(9), s.placeholder(10), s.placeholder(11), s.placeholder(12), s.placeholder(13),
	}
	args := []any{
		entry.name, nullable(entry.owner), entry.company, entry.account, entry.postingDate,
		entry.voucherType, entry.voucherNo, entry.detailNo, formatMinor(entry.debit),
		formatMinor(entry.credit), entry.isReversal, nullable(entry.reversalOf), nullable(entry.remarks),
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO "+ledgerTable+" ("+columns+") VALUES ("+strings.Join(values, ", ")+")", args...)
	if err != nil {
		return fmt.Errorf("insert ledger entry %q: %w", entry.name, err)
	}
	return nil
}

func (s *Service) nextLedgerName(ctx context.Context, tx *sql.Tx) (string, error) {
	now := time.Now()
	_, key, err := documents.FormatNameSeries(ledgerSeriesPattern, now, 1)
	if err != nil {
		return "", err
	}
	var next int64
	statement := "INSERT INTO name_series (doctype, series_key, current_value) VALUES ("+
		s.placeholder(1)+", "+s.placeholder(2)+", 1) ON CONFLICT (doctype, series_key) DO UPDATE SET current_value = name_series.current_value + 1 RETURNING current_value"
	if err := tx.QueryRowContext(ctx, statement, accountLedgerEntryDocType, key).Scan(&next); err != nil {
		return "", fmt.Errorf("allocate AccountLedgerEntry name: %w", err)
	}
	name, _, err := documents.FormatNameSeries(ledgerSeriesPattern, now, next)
	if err != nil {
		return "", err
	}
	return name, nil
}

// GetBalance returns posted debit, credit and net totals for one company ledger account.
// Amounts are expressed in minor currency units (paise for INR).
func (s *Service) GetBalance(ctx context.Context, company, account string) (Balance, error) {
	if s == nil || s.db == nil {
		return Balance{}, errors.New("accounting service is not configured")
	}
	if strings.TrimSpace(company) == "" || strings.TrimSpace(account) == "" {
		return Balance{}, errors.New("company and account are required")
	}
	var accountCompany string
	var isGroup bool
	err := s.db.QueryRowContext(ctx, "SELECT company, is_group FROM "+accountTable+" WHERE name = "+s.placeholder(1), account).Scan(&accountCompany, &isGroup)
	if errors.Is(err, sql.ErrNoRows) {
		return Balance{}, fmt.Errorf("account %q does not exist", account)
	}
	if err != nil {
		return Balance{}, fmt.Errorf("load account for balance: %w", err)
	}
	if accountCompany != company {
		return Balance{}, fmt.Errorf("account %q does not belong to company %q", account, company)
	}
	if isGroup {
		return Balance{}, fmt.Errorf("account %q is a group account", account)
	}

	var debitValue, creditValue any
	err = s.db.QueryRowContext(ctx,
		"SELECT COALESCE(SUM(debit), 0), COALESCE(SUM(credit), 0) FROM "+ledgerTable+" WHERE company = "+s.placeholder(1)+" AND account = "+s.placeholder(2),
		company, account,
	).Scan(&debitValue, &creditValue)
	if err != nil {
		return Balance{}, fmt.Errorf("calculate account balance: %w", err)
	}
	debit, err := minorValue(debitValue)
	if err != nil {
		return Balance{}, err
	}
	credit, err := minorValue(creditValue)
	if err != nil {
		return Balance{}, err
	}
	return Balance{DebitMinor: debit, CreditMinor: credit, NetMinor: debit - credit}, nil
}

func parseLines(value any) ([]transactionLine, error) {
	var rows []map[string]any
	switch typed := value.(type) {
	case []map[string]any:
		rows = typed
	case []any:
		rows = make([]map[string]any, 0, len(typed))
		for i, item := range typed {
			row, ok := item.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("account line %d must be an object", i+1)
			}
			rows = append(rows, row)
		}
	default:
		return nil, errors.New("accounting transaction must contain account lines")
	}
	lines := make([]transactionLine, 0, len(rows))
	for i, row := range rows {
		account, _ := row["account"].(string)
		debit, err := minorValue(row["debit"])
		if err != nil {
			return nil, fmt.Errorf("account line %d debit: %w", i+1, err)
		}
		credit, err := minorValue(row["credit"])
		if err != nil {
			return nil, fmt.Errorf("account line %d credit: %w", i+1, err)
		}
		description, _ := row["description"].(string)
		lines = append(lines, transactionLine{account: strings.TrimSpace(account), debit: debit, credit: credit, remarks: strings.TrimSpace(description)})
	}
	return lines, nil
}

func minorValue(value any) (int64, error) {
	if value == nil {
		return 0, nil
	}
	var text string
	switch typed := value.(type) {
	case string:
		text = strings.TrimSpace(typed)
	case []byte:
		text = strings.TrimSpace(string(typed))
	case float64:
		text = strconv.FormatFloat(typed, 'f', -1, 64)
	case float32:
		text = strconv.FormatFloat(float64(typed), 'f', -1, 32)
	case int:
		text = strconv.Itoa(typed)
	case int64:
		text = strconv.FormatInt(typed, 10)
	case int32:
		text = strconv.FormatInt(int64(typed), 10)
	case int16:
		text = strconv.FormatInt(int64(typed), 10)
	case int8:
		text = strconv.FormatInt(int64(typed), 10)
	default:
		text = fmt.Sprint(value)
	}
	if text == "" {
		return 0, nil
	}
	rational, ok := new(big.Rat).SetString(text)
	if !ok {
		return 0, fmt.Errorf("invalid currency amount %q", text)
	}
	scaled := new(big.Rat).Mul(rational, big.NewRat(100, 1))
	if !scaled.IsInt() {
		return 0, fmt.Errorf("amount %q supports at most two decimal places", text)
	}
	if !scaled.Num().IsInt64() {
		return 0, fmt.Errorf("amount %q exceeds supported range", text)
	}
	return scaled.Num().Int64(), nil
}

func dateValue(value any) (string, error) {
	switch typed := value.(type) {
	case string:
		if _, err := time.Parse("2006-01-02", typed); err != nil {
			return "", errors.New("must use YYYY-MM-DD format")
		}
		return typed, nil
	case time.Time:
		return typed.Format("2006-01-02"), nil
	default:
		return "", errors.New("is required and must use YYYY-MM-DD format")
	}
}

func (s *Service) placeholder(index int) string {
	if s.dialect == "postgres" {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

func (s *Service) falseLiteral() string {
	if s.dialect == "postgres" { return "FALSE" }
	return "0"
}

func (s *Service) trueLiteral() string {
	if s.dialect == "postgres" { return "TRUE" }
	return "1"
}

func nullable(value string) any {
	if strings.TrimSpace(value) == "" { return nil }
	return value
}

func formatMinor(value int64) string {
	negative := value < 0
	if negative { value = -value }
	formatted := fmt.Sprintf("%d.%02d", value/100, value%100)
	if negative { return "-" + formatted }
	return formatted
}


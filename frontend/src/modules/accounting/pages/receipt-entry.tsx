import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { CheckCircle2, LoaderCircle, ReceiptText, Save, Send } from "lucide-react";

import {
  createDocument,
  getApiErrorMessage,
  listDocuments,
  submitDocument,
  updateDocument,
} from "../../../api";
import type { DocumentRecord } from "../../../api";
import { WorkspaceHeader } from "../../../components/ui/workspace";

type AccountOption = {
  name: string;
  label: string;
  accountType: string;
};

function isGroup(value: unknown): boolean {
  return value === true || value === 1 || value === "1" || value === "true";
}

function isActive(value: unknown): boolean {
  return value !== false && value !== 0 && value !== "0" && value !== "false";
}

function localDate(): string {
  const date = new Date();
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function accountLabel(account: DocumentRecord): string {
  const accountName = String(account.values.account_name ?? account.name);
  const number = String(account.values.account_number ?? "").trim();
  return number ? `${number} · ${accountName}` : accountName;
}

export function ReceiptEntryPage() {
  const companiesQuery = useQuery({
    queryKey: ["documents", "Company", "receipt-entry"],
    queryFn: () => listDocuments("Company", { limit: 500, sortBy: "name", sortOrder: "asc" }),
  });
  const companies = companiesQuery.data?.items ?? [];
  const [company, setCompany] = useState("");
  const selectedCompany = company || (companies.length === 1 ? companies[0].name : "");

  const accountsQuery = useQuery({
    queryKey: ["documents", "Account", "receipt-entry", selectedCompany],
    queryFn: () => listDocuments("Account", {
      filters: { company__eq: selectedCompany },
      sortBy: "account_number",
      sortOrder: "asc",
      limit: 500,
    }),
    enabled: Boolean(selectedCompany),
  });

  const accounts = useMemo(() => (accountsQuery.data?.items ?? [])
    .filter((account) => !isGroup(account.values.is_group) && isActive(account.values.is_active))
    .map((account): AccountOption => ({
      name: account.name,
      label: accountLabel(account),
      accountType: String(account.values.account_type ?? ""),
    })), [accountsQuery.data?.items]);

  const cashAccounts = accounts.filter((account) => account.accountType === "Cash" || account.accountType === "Bank");

  const [postingDate, setPostingDate] = useState(localDate);
  const [cashAccount, setCashAccount] = useState("");
  const [receivedFrom, setReceivedFrom] = useState("");
  const [amount, setAmount] = useState("");
  const [referenceNumber, setReferenceNumber] = useState("");
  const [remarks, setRemarks] = useState("");
  const [documentName, setDocumentName] = useState("");
  const [isSubmitted, setIsSubmitted] = useState(false);
  const [busy, setBusy] = useState(false);
  const [feedback, setFeedback] = useState<{ kind: "success" | "error"; message: string } | null>(null);

  const availableReceivedAccounts = accounts.filter((account) => account.name !== cashAccount);

  function resetForm() {
    setPostingDate(localDate());
    setCashAccount("");
    setReceivedFrom("");
    setAmount("");
    setReferenceNumber("");
    setRemarks("");
    setDocumentName("");
    setIsSubmitted(false);
    setFeedback(null);
  }

  async function saveReceipt(submit: boolean) {
    if (busy) return;
    if (!selectedCompany || !postingDate || !cashAccount || !receivedFrom || !amount.trim()) {
      setFeedback({ kind: "error", message: "Complete all required fields before continuing." });
      return;
    }
    const numericAmount = Number(amount);
    if (!Number.isFinite(numericAmount) || numericAmount <= 0 || !/^\d+(\.\d{1,2})?$/.test(amount.trim())) {
      setFeedback({ kind: "error", message: "Enter a positive amount with no more than two decimal places." });
      return;
    }
    if (cashAccount === receivedFrom) {
      setFeedback({ kind: "error", message: "Cash / Bank and Received From accounts must be different." });
      return;
    }

    setBusy(true);
    setFeedback(null);
    try {
      const values = {
        company: selectedCompany,
        posting_date: postingDate,
        cash_bank_account: cashAccount,
        received_from_account: receivedFrom,
        amount: numericAmount,
        reference_number: referenceNumber.trim(),
        remarks: remarks.trim(),
      };
      let name = documentName;
      if (name) {
        await updateDocument("ReceiptEntry", name, values);
      } else {
        name = await createDocument("ReceiptEntry", "", values);
        setDocumentName(name);
      }
      if (submit && !isSubmitted) {
        await submitDocument("ReceiptEntry", name);
        setIsSubmitted(true);
        setFeedback({ kind: "success", message: `Receipt ${name} submitted and posted to the account ledger.` });
      } else {
        setFeedback({ kind: "success", message: `Receipt ${name} saved as draft.` });
      }
    } catch (error) {
      setFeedback({ kind: "error", message: getApiErrorMessage(error, "Could not save the receipt.") });
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="page-stack">
      <WorkspaceHeader
        eyebrow="ACCOUNTING"
        title="Receipt Entry"
        description="Record money received into a cash or bank account and post it to the account ledger."
      />

      <section className="content-panel">
        <div className="panel-heading flex items-center justify-between gap-3">
          <div>
            <p className="eyebrow">MONEY RECEIVED</p>
            <h2 className="flex items-center gap-2"><ReceiptText size={17} /> New Receipt</h2>
          </div>
          {documentName ? (
            <span className="rounded border border-[#dedede] bg-[#f7f7f7] px-2.5 py-1 text-[11px] font-medium text-[#555]">
              {documentName} · {isSubmitted ? "Submitted" : "Draft"}
            </span>
          ) : null}
        </div>

        {companiesQuery.isLoading ? <p className="p-4 text-xs text-[#777]">Loading companies…</p> :
          companiesQuery.isError ? <p className="p-4 text-xs text-red-700">{getApiErrorMessage(companiesQuery.error, "Could not load companies.")}</p> :
          companies.length === 0 ? <p className="p-4 text-xs text-[#777]">Create a Company and its Chart of Accounts before entering receipts.</p> :
          <div className="space-y-4 p-4">
            <div className="grid gap-3 sm:grid-cols-2">
              <label className="block space-y-1.5">
                <span className="text-xs font-medium text-[#444]">Company <span className="text-red-600">*</span></span>
                <select className="erp-input h-9 w-full px-2 text-xs" value={selectedCompany} onChange={(event) => { setCompany(event.target.value); setCashAccount(""); setReceivedFrom(""); }} disabled={busy || Boolean(documentName)}>
                  <option value="">Select company</option>
                  {companies.map((item) => <option key={item.name} value={item.name}>{String(item.values.company_name ?? item.name)}</option>)}
                </select>
              </label>
              <label className="block space-y-1.5">
                <span className="text-xs font-medium text-[#444]">Posting Date <span className="text-red-600">*</span></span>
                <input className="erp-input h-9 w-full px-2 text-xs" type="date" value={postingDate} onChange={(event) => setPostingDate(event.target.value)} disabled={busy || isSubmitted} />
              </label>
            </div>

            {!selectedCompany ? <p className="text-xs text-[#777]">Select a company to load its ledger accounts.</p> :
              accountsQuery.isLoading ? <p className="text-xs text-[#777]">Loading company accounts…</p> :
              accountsQuery.isError ? <p className="text-xs text-red-700">{getApiErrorMessage(accountsQuery.error, "Could not load company accounts.")}</p> :
              <div className="grid gap-3 sm:grid-cols-2">
                <label className="block space-y-1.5">
                  <span className="text-xs font-medium text-[#444]">Cash / Bank Account <span className="text-red-600">*</span></span>
                  <select className="erp-input h-9 w-full px-2 text-xs" value={cashAccount} onChange={(event) => { setCashAccount(event.target.value); if (event.target.value === receivedFrom) setReceivedFrom(""); }} disabled={busy || isSubmitted}>
                    <option value="">Select cash or bank ledger</option>
                    {cashAccounts.map((account) => <option key={account.name} value={account.name}>{account.label} · {account.accountType}</option>)}
                  </select>
                  {cashAccounts.length === 0 ? <span className="block text-[11px] text-[#888]">Create an active Ledger Account with Account Type Cash or Bank.</span> : null}
                </label>
                <label className="block space-y-1.5">
                  <span className="text-xs font-medium text-[#444]">Received From Account <span className="text-red-600">*</span></span>
                  <select className="erp-input h-9 w-full px-2 text-xs" value={receivedFrom} onChange={(event) => setReceivedFrom(event.target.value)} disabled={busy || isSubmitted}>
                    <option value="">Select ledger account</option>
                    {availableReceivedAccounts.map((account) => <option key={account.name} value={account.name}>{account.label}</option>)}
                  </select>
                </label>
              </div>
            }

            <div className="grid gap-3 sm:grid-cols-2">
              <label className="block space-y-1.5">
                <span className="text-xs font-medium text-[#444]">Amount <span className="text-red-600">*</span></span>
                <input className="erp-input h-9 w-full px-2 text-xs tabular-nums" type="number" min="0.01" step="0.01" placeholder="0.00" value={amount} onChange={(event) => setAmount(event.target.value)} disabled={busy || isSubmitted} />
              </label>
              <label className="block space-y-1.5">
                <span className="text-xs font-medium text-[#444]">Reference Number</span>
                <input className="erp-input h-9 w-full px-2 text-xs" value={referenceNumber} onChange={(event) => setReferenceNumber(event.target.value)} placeholder="Cheque / UTR / transaction reference" disabled={busy || isSubmitted} />
              </label>
            </div>

            <label className="block space-y-1.5">
              <span className="text-xs font-medium text-[#444]">Remarks</span>
              <textarea className="erp-input min-h-20 w-full resize-y px-2 py-2 text-xs" value={remarks} onChange={(event) => setRemarks(event.target.value)} placeholder="Optional receipt details" disabled={busy || isSubmitted} />
            </label>

            {cashAccount && receivedFrom && amount && Number(amount) > 0 ? (
              <div className="rounded border border-[#e5e5e5] bg-[#fafafa] p-3">
                <p className="text-[10px] font-semibold uppercase tracking-wide text-[#777]">Posting Preview</p>
                <div className="mt-2 grid grid-cols-[1fr_auto_auto] gap-x-4 gap-y-1.5 text-xs">
                  <span className="text-[#444]">{cashAccounts.find((account) => account.name === cashAccount)?.label ?? cashAccount}</span>
                  <span className="text-[#777]">Debit</span>
                  <span className="text-right font-semibold tabular-nums">{numericCurrency(amount)}</span>
                  <span className="text-[#444]">{availableReceivedAccounts.find((account) => account.name === receivedFrom)?.label ?? receivedFrom}</span>
                  <span className="text-[#777]">Credit</span>
                  <span className="text-right font-semibold tabular-nums">{numericCurrency(amount)}</span>
                </div>
              </div>
            ) : null}

            {feedback ? (
              <div className={`flex items-start gap-2 rounded border px-3 py-2 text-xs ${feedback.kind === "error" ? "border-red-200 bg-red-50 text-red-700" : "border-green-200 bg-green-50 text-green-800"}`} role="status">
                {feedback.kind === "success" ? <CheckCircle2 size={14} className="mt-0.5 shrink-0" /> : null}
                <span>{feedback.message}</span>
              </div>
            ) : null}

            <div className="flex flex-wrap items-center justify-between gap-2 border-t border-[#e5e5e5] pt-3">
              <p className="text-[11px] text-[#777]">Only submitted receipts affect account balances.</p>
              <div className="flex items-center gap-2">
                {documentName ? <button type="button" className="inline-flex h-9 items-center gap-1.5 rounded border border-[#d5d5d5] px-3 text-xs font-medium text-[#444] hover:bg-[#f5f5f5]" onClick={resetForm} disabled={busy}>New Receipt</button> : null}
                {!isSubmitted ? <button type="button" className="inline-flex h-9 items-center gap-1.5 rounded border border-[#d5d5d5] px-3 text-xs font-medium text-[#444] hover:bg-[#f5f5f5] disabled:opacity-50" onClick={() => void saveReceipt(false)} disabled={busy || !selectedCompany}>
                  {busy ? <LoaderCircle size={14} className="animate-spin" /> : <Save size={14} />} Save Draft
                </button> : null}
                {!isSubmitted ? <button type="button" className="inline-flex h-9 items-center gap-1.5 rounded bg-[#242424] px-3 text-xs font-medium text-white hover:bg-[#444] disabled:opacity-50" onClick={() => void saveReceipt(true)} disabled={busy || !selectedCompany}>
                  {busy ? <LoaderCircle size={14} className="animate-spin" /> : <Send size={14} />} {documentName ? "Submit Receipt" : "Save & Submit"}
                </button> : null}
              </div>
            </div>
          </div>
        }
      </section>
    </div>
  );
}

function numericCurrency(value: string): string {
  const amount = Number(value);
  return Number.isFinite(amount)
    ? new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR", minimumFractionDigits: 2 }).format(amount)
    : "₹0.00";
}

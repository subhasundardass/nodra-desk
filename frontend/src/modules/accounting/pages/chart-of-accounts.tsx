import { useMemo, useState } from "react";
import { Link } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { ChevronDown, ChevronRight, CircleDot, Folder, FolderOpen, Plus, RefreshCw } from "lucide-react";
import { getApiErrorMessage, listDocuments } from "../../../api";
import type { DocumentRecord } from "../../../api";
import { WorkspaceHeader } from "../../../components/ui/workspace";

type AccountNode = DocumentRecord & { children: AccountNode[] };

function buildTree(documents: DocumentRecord[]): AccountNode[] {
  const nodes = new Map<string, AccountNode>();
  for (const document of documents) nodes.set(document.name, { ...document, children: [] });
  const roots: AccountNode[] = [];
  for (const node of nodes.values()) {
    const parentName = String(node.values.parent_account ?? "").trim();
    const parent = parentName ? nodes.get(parentName) : undefined;
    if (parent && parent.name !== node.name) parent.children.push(node);
    else roots.push(node);
  }
  const sort = (items: AccountNode[]) => {
    items.sort((a, b) =>
      String(a.values.account_number ?? "").localeCompare(String(b.values.account_number ?? "")) ||
      String(a.values.account_name ?? "").localeCompare(String(b.values.account_name ?? "")),
    );
    items.forEach((item) => sort(item.children));
  };
  sort(roots);
  return roots;
}

function AccountBranch({ nodes, depth = 0 }: { nodes: AccountNode[]; depth?: number }) {
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});
  return (
    <ul className="space-y-0.5">
      {nodes.map((node) => {
        const isGroup = node.values.is_group === true || node.values.is_group === 1 || node.values.is_group === "1";
        const hasChildren = node.children.length > 0;
        const isExpanded = expanded[node.name] ?? depth < 1;
        const label = String(node.values.account_name ?? node.name);
        const number = String(node.values.account_number ?? "");
        return (
          <li key={node.name}>
            <div className="flex min-h-9 items-center gap-2 rounded px-2 hover:bg-[#f3f4f6]" style={{ paddingLeft: 8 + depth * 20 }}>
              {hasChildren || isGroup ? (
                <button type="button" className="grid size-5 shrink-0 place-items-center text-[#666]" aria-label={isExpanded ? `Collapse ${label}` : `Expand ${label}`} onClick={() => setExpanded((current) => ({ ...current, [node.name]: !isExpanded }))}>
                  {isExpanded ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                </button>
              ) : <span className="w-5 shrink-0" />}
              {isGroup ? (isExpanded ? <FolderOpen size={15} className="shrink-0 text-[#8a6b32]" /> : <Folder size={15} className="shrink-0 text-[#8a6b32]" />) : <CircleDot size={13} className="shrink-0 text-[#6b7280]" />}
              <Link to="/doctype-form" search={{ doctype: "Account", name: node.name }} className="min-w-0 flex-1 truncate text-xs font-medium text-[#292929] hover:underline">{label}</Link>
              {number ? <span className="text-[11px] tabular-nums text-[#777]">{number}</span> : null}
              <span className="text-[10px] text-[#888]">{isGroup ? "Group" : "Ledger"}</span>
            </div>
            {hasChildren && isExpanded ? <AccountBranch nodes={node.children} depth={depth + 1} /> : null}
          </li>
        );
      })}
    </ul>
  );
}

export function ChartOfAccountsPage() {
  const companiesQuery = useQuery({
    queryKey: ["documents", "Company", "chart-of-accounts"],
    queryFn: () => listDocuments("Company", { limit: 500, sortBy: "name", sortOrder: "asc" }),
  });
  const companies = companiesQuery.data?.items ?? [];
  const [selectedCompany, setSelectedCompany] = useState("");
  const companyName = selectedCompany || (companies.length === 1 ? companies[0].name : "");
  const accountsQuery = useQuery({
    queryKey: ["documents", "Account", "chart-of-accounts", companyName],
    queryFn: () => listDocuments("Account", {
      filters: { company__eq: companyName },
      sortBy: "account_number",
      sortOrder: "asc",
      limit: 500,
    }),
    enabled: Boolean(companyName),
  });
  const tree = useMemo(() => buildTree(accountsQuery.data?.items ?? []), [accountsQuery.data?.items]);

  return (
    <div className="page-stack">
      <WorkspaceHeader eyebrow="ACCOUNTING" title="Chart of Accounts" description="Manage the company-wise hierarchy of group and ledger accounts." />
      <section className="content-panel">
        <div className="panel-heading flex flex-wrap items-center justify-between gap-3">
          <div><p className="eyebrow">COMPANY ACCOUNTS</p><h2>Account hierarchy</h2></div>
          <div className="flex flex-wrap items-center gap-2">
            <select aria-label="Select company" className="erp-input h-9 min-w-52 px-2 text-xs" value={companyName} onChange={(event) => setSelectedCompany(event.target.value)} disabled={companiesQuery.isLoading || companies.length === 0}>
              <option value="">Select company</option>
              {companies.map((company) => <option key={company.name} value={company.name}>{String(company.values.company_name ?? company.name)}</option>)}
            </select>
            <Link to="/doctype-form" search={{ doctype: "Account", name: undefined, company: companyName }} className="inline-flex h-9 items-center gap-1.5 rounded bg-[#242424] px-3 text-xs font-medium text-white hover:bg-[#444]"><Plus size={14} /> New Account</Link>
          </div>
        </div>
        {companiesQuery.isLoading ? <p className="p-5 text-xs text-[#777]">Loading companies…</p> :
          companiesQuery.isError ? <p className="p-5 text-xs text-red-700">{getApiErrorMessage(companiesQuery.error, "Could not load companies.")}</p> :
          companies.length === 0 ? <p className="p-5 text-xs text-[#777]">Create a Company in Base before setting up its chart of accounts.</p> :
          !companyName ? <p className="p-5 text-xs text-[#777]">Select a company to view its account hierarchy.</p> :
          accountsQuery.isLoading ? <p className="p-5 text-xs text-[#777]">Loading accounts…</p> :
          accountsQuery.isError ? <div className="p-5"><p className="text-xs text-red-700">{getApiErrorMessage(accountsQuery.error, "Could not load accounts.")}</p><button type="button" className="mt-2 inline-flex items-center gap-1 text-xs underline" onClick={() => void accountsQuery.refetch()}><RefreshCw size={12} /> Retry</button></div> :
          tree.length === 0 ? <div className="p-8 text-center"><p className="text-sm font-medium text-[#333]">No accounts created yet</p><p className="mt-1 text-xs text-[#777]">Start by creating a group account, then add ledger accounts under it.</p><Link to="/doctype-form" search={{ doctype: "Account", name: undefined }} className="mt-3 inline-flex items-center gap-1 text-xs font-medium underline"><Plus size={13} /> Create first account</Link></div> :
          <div className="px-2 py-3"><AccountBranch nodes={tree} /></div>}
        {accountsQuery.data ? <p className="border-t border-[#e5e5e5] px-3 py-2 text-[11px] text-[#777]">{accountsQuery.data.total} accounts · Group accounts organize the tree; ledger accounts are used for transactions.</p> : null}
      </section>
    </div>
  );
}

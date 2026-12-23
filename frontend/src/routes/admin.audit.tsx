import { useMemo, useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Activity, ChevronLeft, ChevronRight, LoaderCircle, RefreshCw, Search, ShieldCheck } from "lucide-react";

import { listAuditEntries, type AuditFilters } from "../api/audit";
import { getApiErrorMessage } from "../api/client";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/admin/audit")({
  component: AuditLogPage,
});

const pageSize = 50;
const emptyFilters: AuditFilters = {
  actor: "", action: "", resource: "", document: "", from: "", to: "", limit: pageSize, offset: 0,
};

function AuditLogPage() {
  const [draft, setDraft] = useState(emptyFilters);
  const [filters, setFilters] = useState(emptyFilters);
  const query = useQuery({
    queryKey: ["admin", "audit", filters],
    queryFn: () => listAuditEntries(filters),
    staleTime: 15000,
  });
  const result = query.data;
  const page = Math.floor(filters.offset / pageSize) + 1;
  const pageCount = Math.max(1, Math.ceil((result?.total ?? 0) / pageSize));
  const visibleRange = useMemo(() => {
    if (!result?.total) return "0 entries";
    return `${filters.offset + 1}–${Math.min(filters.offset + (result.entries.length), result.total)} of ${result.total}`;
  }, [filters.offset, result]);

  function applyFilters(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setFilters({ ...draft, limit: pageSize, offset: 0 });
  }

  function clearFilters() {
    setDraft(emptyFilters);
    setFilters(emptyFilters);
  }

  function updatePage(nextOffset: number) {
    setFilters((current) => ({ ...current, offset: Math.max(0, nextOffset) }));
  }

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="ADMINISTRATION / AUDIT"
        title="Audit log"
        description="Review recorded account and document activity. Only Administrators can access this log."
        actions={
          <Button type="button" variant="secondary" disabled={query.isFetching} onClick={() => void query.refetch()}>
            <RefreshCw size={13} /> Refresh
          </Button>
        }
      />

      <WorkspaceSection className="workspace-form-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2><Search size={15} /> Filter activity</h2>
            <p>Search by actor, action, resource, document, or date range.</p>
          </div>
        </div>
        <form onSubmit={applyFilters} className="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-4">
          <label className="erp-form-field">
            <span className="erp-form-field-label">Actor</span>
            <Input value={draft.actor} onChange={(event) => setDraft({ ...draft, actor: event.target.value })} placeholder="user:12" maxLength={120} />
          </label>
          <label className="erp-form-field">
            <span className="erp-form-field-label">Action</span>
            <Input value={draft.action} onChange={(event) => setDraft({ ...draft, action: event.target.value })} placeholder="create, update, submit…" maxLength={64} />
          </label>
          <label className="erp-form-field">
            <span className="erp-form-field-label">Resource</span>
            <Input value={draft.resource} onChange={(event) => setDraft({ ...draft, resource: event.target.value })} placeholder="SalesInvoice" maxLength={128} />
          </label>
          <label className="erp-form-field">
            <span className="erp-form-field-label">Document</span>
            <Input value={draft.document} onChange={(event) => setDraft({ ...draft, document: event.target.value })} placeholder="Document name" maxLength={160} />
          </label>
          <label className="erp-form-field">
            <span className="erp-form-field-label">From date</span>
            <Input type="date" value={draft.from} onChange={(event) => setDraft({ ...draft, from: event.target.value })} />
          </label>
          <label className="erp-form-field">
            <span className="erp-form-field-label">To date</span>
            <Input type="date" value={draft.to} onChange={(event) => setDraft({ ...draft, to: event.target.value })} min={draft.from || undefined} />
          </label>
          <div className="flex items-end gap-2 md:col-span-2">
            <Button type="submit"><Search size={13} /> Apply filters</Button>
            <Button type="button" variant="secondary" onClick={clearFilters}>Clear</Button>
          </div>
        </form>
      </WorkspaceSection>

      <WorkspaceSection className="workspace-form-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2><Activity size={15} /> Activity history</h2>
            <p>{visibleRange} · newest first</p>
          </div>
          <span className="erp-badge erp-badge--outline inline-flex items-center gap-1"><ShieldCheck size={12} /> Administrator</span>
        </div>
        {query.isLoading ? (
          <p className="metadata-form-state"><LoaderCircle size={14} className="animate-spin" /> Loading audit entries…</p>
        ) : query.isError ? (
          <p className="metadata-form-error" role="alert">{getApiErrorMessage(query.error, "Could not load the audit log.")}</p>
        ) : (
          <>
            <div className="erp-data-table-container">
              <table className="erp-data-table">
                <thead><tr><th>Date & time</th><th>Actor</th><th>Action</th><th>Resource</th><th>Document</th><th>Changes</th></tr></thead>
                <tbody>
                  {(result?.entries ?? []).map((entry) => (
                    <tr className="erp-data-table-row" key={entry.id}>
                      <td className="erp-data-table-cell whitespace-nowrap">{new Date(entry.created_at).toLocaleString()}</td>
                      <td className="erp-data-table-cell">{entry.actor}</td>
                      <td className="erp-data-table-cell"><span className="erp-badge erp-badge--outline">{entry.action}</span></td>
                      <td className="erp-data-table-cell font-medium">{entry.resource}</td>
                      <td className="erp-data-table-cell">{entry.document || "—"}</td>
                      <td className="erp-data-table-cell">
                        {entry.changes && Object.keys(entry.changes).length > 0 ? (
                          <details className="max-w-[320px]">
                            <summary className="cursor-pointer text-xs font-medium text-primary">View details</summary>
                            <pre className="mt-2 max-h-48 overflow-auto whitespace-pre-wrap break-all rounded bg-muted p-2 text-[11px]">{JSON.stringify(entry.changes, null, 2)}</pre>
                          </details>
                        ) : "—"}
                      </td>
                    </tr>
                  ))}
                  {!result?.entries.length && <tr><td className="erp-data-table-empty" colSpan={6}>No audit entries match these filters.</td></tr>}
                </tbody>
              </table>
            </div>
            <div className="mt-3 flex items-center justify-between gap-3">
              <span className="text-xs text-muted-foreground">Page {page} of {pageCount}</span>
              <div className="flex gap-2">
                <Button type="button" size="sm" variant="secondary" disabled={filters.offset === 0 || query.isFetching} onClick={() => updatePage(filters.offset - pageSize)}>
                  <ChevronLeft size={13} /> Previous
                </Button>
                <Button type="button" size="sm" variant="secondary" disabled={filters.offset + pageSize >= (result?.total ?? 0) || query.isFetching} onClick={() => updatePage(filters.offset + pageSize)}>
                  Next <ChevronRight size={13} />
                </Button>
              </div>
            </div>
          </>
        )}
      </WorkspaceSection>
    </div>
  );
}

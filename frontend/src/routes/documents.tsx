import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { ArrowUpRight, Database, FilePlus2, LoaderCircle } from "lucide-react";

import { getApiErrorMessage, listDocTypes } from "../api";
import { DocumentList } from "../components/documents/document-list";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";
import "./documents.css";

export const Route = createFileRoute("/documents")({
  validateSearch: (search: Record<string, unknown>) => ({
    doctype: typeof search.doctype === "string" ? search.doctype : undefined,
  }),
  component: DocumentsPage,
});

function DocumentsPage() {
  const { doctype: requestedDocType } = Route.useSearch();
  const navigate = useNavigate();
  const query = useQuery({
    queryKey: ["metadata", "doctypes"],
    queryFn: listDocTypes,
  });

  const resources = useMemo(
    () => (query.data ?? []).filter(
      (item) => !item.definition.is_child && !item.definition.is_virtual && !item.definition.is_single,
    ),
    [query.data],
  );
  const activeName = resources.some((item) => item.definition.name === requestedDocType)
    ? requestedDocType!
    : resources[0]?.definition.name ?? "";
  const active = resources.find((item) => item.definition.name === activeName);

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="WORKSPACE / BUSINESS RECORDS"
        title="Documents"
        description="Browse and manage records across your published DocTypes."
        actions={
          <div className="erp-toolbar documents-header-toolbar">
            <label className="documents-doctype-label" htmlFor="documents-doctype">DocType</label>
            <select
              id="documents-doctype"
              className="documents-doctype-select"
              value={activeName}
              onChange={(event) => void navigate({ to: "/documents", search: { doctype: event.target.value } })}
              disabled={query.isLoading || !resources.length}
            >
              {resources.map((item) => (
                <option key={item.definition.name} value={item.definition.name}>
                  {item.definition.name}
                </option>
              ))}
            </select>
            {active && <span className="documents-version">v{active.version}</span>}
            {active && (
              <Link
                to="/doctype-form"
                search={{ doctype: activeName, name: undefined }}
                className="erp-toolbar-button documents-new-button"
              >
                <FilePlus2 size={14} /> New document
              </Link>
            )}
          </div>
        }
      />
      <WorkspaceSection className="workspace-form-panel documents-list-panel">
        {query.isLoading ? (
          <p className="metadata-form-state"><LoaderCircle size={15} className="animate-spin" /> Loading published DocTypes…</p>
        ) : query.isError ? (
          <p className="metadata-form-error" role="alert">{getApiErrorMessage(query.error, "Could not load published DocTypes.")}</p>
        ) : !resources.length ? (
          <p className="metadata-form-state">
            <Database size={15} className="inline" /> No published document DocTypes are available.{" "}
            <Link to="/doctype-manager" className="font-medium text-[#005fb8] hover:underline">Open DocType Manager</Link> to publish one.
          </p>
        ) : active ? (
          <>
            <div className="document-list-context">
              <div>
                <h2 className="text-sm font-semibold text-[#292929]">{active.definition.name}</h2>
                <p className="text-[11px] text-[#777]">{active.definition.description || `Module: ${active.definition.module}`}</p>
              </div>
              <Link to="/doctype-detail" search={{ doctype: activeName }} className="inline-flex items-center gap-1 text-xs text-[#005fb8] hover:underline">
                DocType details <ArrowUpRight size={12} />
              </Link>
            </div>
            <DocumentList
              key={activeName}
              doctype={activeName}
              fields={active.definition.fields}
              onOpen={(name) => void navigate({ to: "/doctype-form", search: { doctype: activeName, name } })}
            />
          </>
        ) : null}
      </WorkspaceSection>
    </div>
  );
}

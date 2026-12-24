import { createFileRoute, Link } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import {
  ArrowLeft, CheckCircle2, FileText, GitBranch, KeyRound, Layers3,
  LoaderCircle, ShieldCheck,
} from "lucide-react";

import { getApiErrorMessage, listDocTypeCatalog } from "../api";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/doctype-detail")({
  validateSearch: (search: Record<string, unknown>) => ({
    doctype: typeof search.doctype === "string" ? search.doctype : "",
  }),
  component: DocTypeDetailPage,
});

function DetailRow({ label, value }: { label: string; value: ReactNode }) {
  return (
    <div className="grid grid-cols-[150px_minmax(0,1fr)] gap-3 border-b border-[#ededed] px-3 py-2 text-sm last:border-b-0">
      <dt className="text-[#666]">{label}</dt>
      <dd className="min-w-0 break-words font-medium text-[#222]">{value || "—"}</dd>
    </div>
  );
}

function flag(value?: boolean) {
  return value ? "Yes" : "No";
}

function DocTypeDetailPage() {
  const { doctype } = Route.useSearch();
  const catalogQuery = useQuery({
    queryKey: ["metadata", "doctype-catalog"],
    queryFn: listDocTypeCatalog,
    enabled: Boolean(doctype),
  });
  const entry = catalogQuery.data?.find((item) => item.definition?.name === doctype);
  const definition = entry?.definition;
  const kind = definition
    ? definition.is_child ? "Child" : definition.is_virtual ? "Virtual" : definition.is_single ? "Single" : "Document"
    : "—";

  if (!doctype) {
    return (
      <div className="workspace-page doctype-detail-page">
        <WorkspaceHeader eyebrow="DEVELOPMENT / METADATA" title="DocType details" description="Choose a DocType from the manager to inspect its metadata." />
        <WorkspaceSection><Link to="/doctype-manager" className="font-medium text-[#005fb8] hover:underline">Back to DocType Manager</Link></WorkspaceSection>
      </div>
    );
  }

  if (catalogQuery.isLoading) {
    return <div className="workspace-page doctype-detail-page"><p className="metadata-form-state"><LoaderCircle size={15} className="animate-spin" /> Loading DocType metadata…</p></div>;
  }

  if (catalogQuery.isError) {
    return (
      <div className="workspace-page doctype-detail-page">
        <WorkspaceHeader eyebrow="DEVELOPMENT / METADATA" title={doctype} description="Could not load the project DocType catalog." />
        <WorkspaceSection><p className="metadata-form-error">{getApiErrorMessage(catalogQuery.error, "Could not load DocType metadata.")}</p><Link to="/doctype-manager" className="mt-3 inline-flex items-center gap-1 text-sm text-[#005fb8]"><ArrowLeft size={14} /> Back to DocType Manager</Link></WorkspaceSection>
      </div>
    );
  }

  if (!entry || !definition) {
    return (
      <div className="workspace-page doctype-detail-page">
        <WorkspaceHeader eyebrow="DEVELOPMENT / METADATA" title={doctype} description="This DocType definition is not present in the configured project directory." />
        <WorkspaceSection><Link to="/doctype-manager" className="inline-flex items-center gap-1 text-sm text-[#005fb8]"><ArrowLeft size={14} /> Back to DocType Manager</Link></WorkspaceSection>
      </div>
    );
  }

  const statusLabel = entry.status === "update_available"
    ? "Update available"
    : entry.status === "published"
      ? "Published"
      : entry.status === "invalid"
        ? "Invalid"
        : "Draft";

  return (
    <div className="workspace-page doctype-detail-page">
      <WorkspaceHeader
        eyebrow="DEVELOPMENT / METADATA"
        title={definition.name}
        description={definition.description || `DocType metadata · ${definition.module}`}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <Link to="/doctype-manager" className="inline-flex items-center gap-1 border border-[#d6d6d6] bg-white px-3 py-2 text-xs font-medium text-[#333] hover:bg-[#f7f7f7]"><ArrowLeft size={14} /> DocType Manager</Link>
            {entry.status === "published" && !definition.is_child && !definition.is_virtual && (
              <Link to="/doctype-form" search={{ doctype, name: undefined }} className="inline-flex items-center border border-[#0a0a0a] bg-[#0a0a0a] px-3 py-2 text-xs font-medium text-white hover:bg-[#333]">Open records</Link>
            )}
          </div>
        }
      />

      <div className="doctype-detail-metrics">
        {[
          ["Published version", entry.published_version ? `v${entry.published_version}` : "Not published"],
          ["Status", statusLabel],
          ["Fields", String(definition.fields.length)],
          ["Kind", kind],
        ].map(([label, value]) => (
          <div key={label} className="workspace-section doctype-detail-metric">
            <p className="text-xs text-[#777]">{label}</p>
            <p className="mt-1 text-sm font-semibold text-[#222]">{value}</p>
          </div>
        ))}
      </div>

      <WorkspaceSection className="workspace-form-panel doctype-detail-section">
        <div className="workspace-panel-heading"><div><h2><FileText size={15} /> General</h2><p>Core DocType configuration</p></div></div>
        <dl>
          <DetailRow label="Name" value={definition.name} />
          <DetailRow label="Module" value={definition.module} />
          <DetailRow label="Description" value={definition.description} />
          <DetailRow label="Kind" value={kind} />
          <DetailRow label="Naming rule" value={definition.naming_rule} />
          <DetailRow label="Naming series" value={definition.naming_series} />
          <DetailRow label="Naming field" value={definition.naming_field} />
          <DetailRow label="Title field" value={definition.title_field} />
          <DetailRow label="Search fields" value={definition.search_fields?.join(", ")} />
          <DetailRow label="Submittable" value={flag(definition.is_submittable)} />
          <DetailRow label="Tree" value={flag(definition.is_tree)} />
        </dl>
        <p className="metadata-form-note">Definition file: <code>{entry.path}</code></p>
        {entry.status === "update_available" && <p className="metadata-form-state"><GitBranch size={14} /> The project definition differs from the published version. Publish the update from DocType Manager.</p>}
        {entry.error && <p className="metadata-form-error">{entry.error}</p>}
      </WorkspaceSection>

      <WorkspaceSection className="workspace-form-panel doctype-detail-section">
        <div className="workspace-panel-heading"><div><h2><Layers3 size={15} /> Fields</h2><p>{definition.fields.length} field definitions</p></div></div>
        <div className="max-w-full overflow-x-auto">
          <table className="form-catalogue-table erp-data-table doctype-detail-table">
            <thead><tr><th>Fieldname</th><th>Label</th><th>Type</th><th>Required</th><th>Read only</th><th>Hidden</th><th>Depends on</th><th>Default</th><th>List view</th><th>Options</th></tr></thead>
            <tbody>
              {definition.fields.map((field) => (
                <tr key={field.fieldname}>
                  <td className="font-mono text-xs">{field.fieldname}</td>
                  <td>{field.label}</td>
                  <td>{field.fieldtype}</td>
                  <td>{field.reqd ? "Yes" : "No"}</td>
                  <td>{field.read_only ? "Yes" : "No"}</td>
                  <td>{field.hidden ? "Yes" : "No"}</td>
                  <td className="text-xs">{field.depends_on ? `${field.depends_on}${field.depends_on_value !== undefined ? ` = ${field.depends_on_value}` : " is set"}` : "—"}</td>
                  <td className="max-w-[180px] whitespace-normal text-xs">{field.default === undefined ? "—" : JSON.stringify(field.default)}</td>
                  <td>{field.in_list_view ? "Yes" : "No"}</td>
                  <td className="max-w-[240px] whitespace-normal text-xs">{Array.isArray(field.options) ? field.options.join(", ") : typeof field.options === "string" ? field.options : "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </WorkspaceSection>

      <WorkspaceSection className="workspace-form-panel doctype-detail-section">
        <div className="workspace-panel-heading"><div><h2><ShieldCheck size={15} /> Role permissions</h2><p>Permissions declared in the project definition</p></div></div>
        {definition.permissions?.length ? (
          <div className="max-w-full overflow-x-auto">
            <table className="form-catalogue-table erp-data-table doctype-detail-table">
              <thead><tr><th>Role</th><th>Read</th><th>Write</th><th>Create</th><th>Delete</th><th>Submit</th><th>Cancel</th></tr></thead>
              <tbody>{definition.permissions.map((permission) => <tr key={permission.role}><td className="font-medium">{permission.role}</td><td>{flag(permission.read)}</td><td>{flag(permission.write)}</td><td>{flag(permission.create)}</td><td>{flag(permission.delete)}</td><td>{flag(permission.submit)}</td><td>{flag(permission.cancel)}</td></tr>)}</tbody>
            </table>
          </div>
        ) : <p className="metadata-form-state"><KeyRound size={14} /> No role permissions are declared in this definition.</p>}
      </WorkspaceSection>

      <WorkspaceSection className="workspace-form-panel doctype-detail-section">
        <div className="workspace-panel-heading"><div><h2><GitBranch size={15} /> Workflow</h2><p>Document states and allowed transitions</p></div></div>
        {definition.workflow ? (
          <>
            <p className="px-3 py-2 text-sm">State field: <strong>{definition.workflow.state_field}</strong></p>
            <div className="max-w-full overflow-x-auto">
              <table className="form-catalogue-table erp-data-table doctype-detail-table">
                <thead><tr><th>State</th><th>Document status</th><th>Initial</th><th>Final</th></tr></thead>
                <tbody>{definition.workflow.states.map((state) => <tr key={state.state}><td>{state.state}</td><td>{state.doc_status}</td><td>{flag(state.is_initial)}</td><td>{flag(state.is_final)}</td></tr>)}</tbody>
              </table>
            </div>
            <div className="max-w-full overflow-x-auto">
              <table className="form-catalogue-table erp-data-table doctype-detail-table">
                <thead><tr><th>From</th><th>Action</th><th>To</th><th>Roles</th></tr></thead>
                <tbody>{(definition.workflow.transitions ?? []).map((transition, index) => <tr key={`${transition.from}-${transition.action}-${index}`}><td>{transition.from}</td><td>{transition.action}</td><td>{transition.to}</td><td>{transition.roles?.join(", ") || "—"}</td></tr>)}</tbody>
              </table>
            </div>
          </>
        ) : <p className="metadata-form-state"><CheckCircle2 size={14} /> No custom workflow is defined.</p>}
      </WorkspaceSection>
    </div>
  );
}

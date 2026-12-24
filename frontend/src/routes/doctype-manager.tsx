import { createFileRoute, Link } from "@tanstack/react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AlertCircle, CheckCircle2, Layers3, LoaderCircle, RefreshCw, Upload } from "lucide-react";

import { getApiErrorMessage, listDocTypeCatalog, publishDocType } from "../api";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";
import type { DocTypeCatalogEntry } from "../api/types";

export const Route = createFileRoute("/doctype-manager")({
  component: DocTypeManagerPage,
});

function statusLabel(entry: DocTypeCatalogEntry) {
  if (entry.status === "published") return `Published · v${entry.published_version}`;
  if (entry.status === "update_available") return `Update available · v${entry.published_version}`;
  if (entry.status === "invalid") return "Invalid";
  return "Draft";
}

function DocTypeManagerPage() {
  const queryClient = useQueryClient();
  const query = useQuery({
    queryKey: ["metadata", "doctype-catalog"],
    queryFn: listDocTypeCatalog,
  });
  const publish = useMutation({
    mutationFn: publishDocType,
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["metadata", "doctype-catalog"] }),
        queryClient.invalidateQueries({ queryKey: ["metadata", "doctypes"] }),
      ]);
    },
  });

  const entries = query.data ?? [];
  const publishedCount = entries.filter((item) => item.status === "published").length;
  const draftCount = entries.filter((item) => item.status === "draft" || item.status === "update_available").length;
  const invalidCount = entries.filter((item) => item.status === "invalid").length;

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="DEVELOPMENT / METADATA"
        title="DocType Manager"
        description="Discover project DocType definitions, validate them, and publish them into this workspace."
      />
      <WorkspaceSection className="workspace-form-panel doctype-manager-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2>Project DocTypes</h2>
            <p>
              {query.isLoading
                ? "Scanning the project DocTypes directory…"
                : `${entries.length} definitions · ${publishedCount} published · ${draftCount} drafts or updates · ${invalidCount} invalid`}
            </p>
          </div>
          <button
            type="button"
            className="doctype-manager-refresh-button"
            onClick={() => void query.refetch()}
            disabled={query.isFetching}
          >
            <RefreshCw size={14} className={query.isFetching ? "animate-spin" : ""} />
            Refresh
          </button>
        </div>

        {query.isLoading ? (
          <p className="metadata-form-state"><LoaderCircle size={15} className="animate-spin" /> Scanning DocTypes…</p>
        ) : query.isError ? (
          <p className="metadata-form-error" role="alert">{getApiErrorMessage(query.error, "Could not scan DocTypes.")}</p>
        ) : entries.length === 0 ? (
          <p className="metadata-form-state">
            No doctype.json files were found. Add a DocType under the project doctypes/ directory.
          </p>
        ) : (
          <div className="max-w-full overflow-x-auto">
            <table className="form-catalogue-table erp-data-table">
              <thead>
                <tr><th>DocType</th><th>Module</th><th>Definition file</th><th>Fields</th><th>Kind</th><th>Status</th><th /></tr>
              </thead>
              <tbody>
                {entries.map((entry) => {
                  const definition = entry.definition;
                  return (
                    <tr key={entry.path}>
                      <td>
                        <span className="inline-flex items-center gap-2 font-medium">
                          {entry.status === "invalid" ? <AlertCircle size={14} className="text-red-600" /> : <Layers3 size={14} className="text-[#666]" />}
                          {definition ? <Link to="/doctype-detail" search={{ doctype: definition.name }} className="text-[#005fb8] hover:underline">{definition.name}</Link> : "Unreadable definition"}
                        </span>
                        {entry.error && <p className="mt-1 max-w-[360px] text-xs text-red-600">{entry.error}</p>}
                      </td>
                      <td>{definition?.module ?? "—"}</td>
                      <td className="text-xs text-[#666]">{entry.path}</td>
                      <td>{definition?.fields.length ?? "—"}</td>
                      <td>{definition ? definition.is_child ? "Child" : definition.is_virtual ? "Virtual" : definition.is_single ? "Single" : "Document" : "—"}</td>
                      <td>
                        <span className="inline-flex items-center gap-1 text-xs">
                          {entry.status === "published" && <CheckCircle2 size={13} className="text-green-700" />}
                          {statusLabel(entry)}
                        </span>
                      </td>
                      <td className="whitespace-nowrap">
                        {definition && entry.status !== "invalid" && entry.status !== "published" && (
                          <button
                            type="button"
                            className="font-medium text-[#005fb8] hover:underline disabled:opacity-50"
                            disabled={publish.isPending}
                            onClick={() => publish.mutate(definition)}
                          >
                            <span className="inline-flex items-center gap-1"><Upload size={13} /> Publish</span>
                          </button>
                        )}
                        {definition && entry.status === "published" && !definition.is_child && !definition.is_virtual && (
                          <Link to="/doctype-form" search={{ doctype: definition.name, name: undefined }} className="font-medium text-[#005fb8] hover:underline">Open</Link>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
        {publish.isError && <p className="metadata-form-error mt-3" role="alert">{getApiErrorMessage(publish.error, "Could not publish DocType.")}</p>}
        {publish.isSuccess && <p className="metadata-form-state mt-3">Published {publish.data.definition.name} as version {publish.data.version}. Run <code>nodra db migrate</code> to synchronize its physical table.</p>}
      </WorkspaceSection>
    </div>
  );
}

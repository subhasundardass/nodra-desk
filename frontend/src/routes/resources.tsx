import { createFileRoute, Link } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Database, LoaderCircle } from "lucide-react";

import { getApiErrorMessage, listDocTypes } from "../api";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/resources")({
  component: ResourcesPage,
});

function ResourcesPage() {
  const query = useQuery({
    queryKey: ["metadata", "doctypes"],
    queryFn: listDocTypes,
  });

  const resources = (query.data ?? []).filter(
    (item) => !item.definition.is_child && !item.definition.is_virtual,
  );

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="WORKSPACE / APPLICATION RESOURCES"
        title="Resources"
        description="Browse published DocTypes and open their document lists or single settings."
      />

      <WorkspaceSection className="workspace-form-panel resources-panel">
        <div className="workspace-panel-heading">
          <div className="workspace-panel-heading-content">
            <Database className="workspace-panel-heading-icon" size={21} />
            <div className="workspace-panel-heading-copy">
              <h2>Published Resources</h2>
              <p>{query.isLoading ? "Checking access…" : query.isError ? "Resources unavailable" : `${resources.length} available resources`}</p>
            </div>
          </div>
        </div>

        {query.isLoading ? (
          <p className="metadata-form-state">
            <LoaderCircle size={15} className="animate-spin" /> Loading resources…
          </p>
        ) : query.isError ? (
          <p className="metadata-form-error" role="alert">
            {getApiErrorMessage(query.error, "Could not load resources.")}
          </p>
        ) : resources.length === 0 ? (
          <p className="metadata-form-state">No published resources are available. <Link to="/doctype-manager" className="resources-open-link">Open DocType Manager</Link> to discover and publish project definitions.</p>
        ) : (
          <div className="max-w-full overflow-x-auto">
            <table className="form-catalogue-table erp-data-table resources-table">
              <thead>
                <tr>
                  <th>Resource</th>
                  <th>Module</th>
                  <th>Description</th>
                  <th>Fields</th>
                  <th>Type</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {resources.map(({ definition, version }) => (
                  <tr key={definition.name}>
                    <td>
                      <span className="inline-flex items-center gap-2 font-medium">
                        <Database size={14} className="text-[#666]" />
                        {definition.name}
                      </span>
                    </td>
                    <td>{definition.module}</td>
                    <td>{definition.description || "—"}</td>
                    <td>{definition.fields.length}</td>
                    <td>{definition.is_single ? "Single" : "Document"}</td>
                    <td>
                      <Link
                        to={definition.is_single ? "/doctype-form" : "/documents"}
                        search={definition.is_single ? { doctype: definition.name } : { doctype: definition.name }}
                        className="font-medium text-[#005fb8] hover:underline"
                      >
                        {definition.is_single ? "Open settings" : "Browse documents"}
                      </Link>
                      <span className="ml-2 text-[10px] text-[#777]">v{version}</span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </WorkspaceSection>
    </div>
  );
}

import { createFileRoute } from "@tanstack/react-router";

import { DocumentWorkspace } from "../components/documents/document-workspace";

export const Route = createFileRoute("/doctype-form")({
  validateSearch: (search: Record<string, unknown>) => ({
    doctype: typeof search.doctype === "string" ? search.doctype : undefined,
  }),
  component: DocTypeFormRoute,
});

function DocTypeFormRoute() {
  const { doctype } = Route.useSearch();
  return <DocumentWorkspace initialDocType={doctype} showDocTypeSelector={!doctype} />;
}

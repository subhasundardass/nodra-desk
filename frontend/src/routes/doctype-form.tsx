import { createFileRoute } from "@tanstack/react-router";

import { DocumentWorkspace } from "../components/documents/document-workspace";

export const Route = createFileRoute("/doctype-form")({
  validateSearch: (search: Record<string, unknown>) => ({
    doctype: typeof search.doctype === "string" ? search.doctype : undefined,
    name: typeof search.name === "string" ? search.name : undefined,
    company: typeof search.company === "string" ? search.company : undefined,
  }),
  component: DocTypeFormRoute,
});

function DocTypeFormRoute() {
  const { doctype, name, company } = Route.useSearch();
  return (
    <DocumentWorkspace
      initialDocType={doctype}
      initialDocumentName={name}
      initialFieldValues={company ? { company } : undefined}
      showDocTypeSelector={!doctype}
      showDocumentList={false}
    />
  );
}

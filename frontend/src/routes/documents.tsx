import { createFileRoute } from "@tanstack/react-router";
import { DocumentsPage } from "../system/pages/documents";

export const Route = createFileRoute("/documents")({
  validateSearch: (search: Record<string, unknown>) => ({
    doctype: typeof search.doctype === "string" ? search.doctype : undefined,
  }),
  component: DocumentsRoute,
});

function DocumentsRoute() {
  const { doctype } = Route.useSearch();
  return <DocumentsPage requestedDocType={doctype} />;
}

import { createFileRoute } from "@tanstack/react-router";
import { DocTypeDetailPage } from "../system/pages/doctype-detail";

export const Route = createFileRoute("/doctype-detail")({
  validateSearch: (search: Record<string, unknown>) => ({
    doctype: typeof search.doctype === "string" ? search.doctype : "",
  }),
  component: DocTypeDetailRoute,
});

function DocTypeDetailRoute() {
  const { doctype } = Route.useSearch();
  return <DocTypeDetailPage doctype={doctype} />;
}

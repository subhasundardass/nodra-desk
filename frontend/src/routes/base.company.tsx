import { createFileRoute } from "@tanstack/react-router";
import { DocumentWorkspace } from "../components/documents/document-workspace";

export const Route = createFileRoute("/base/company")({
  component: CompanyRoute,
});

function CompanyRoute() {
  return (
    <DocumentWorkspace
      initialDocType="Company"
      showDocTypeSelector={false}
      showDocumentList={false}
    />
  );
}

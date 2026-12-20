import { createFileRoute } from "@tanstack/react-router";

import { DocumentWorkspace } from "../components/documents/document-workspace";

export const Route = createFileRoute("/doctype-form")({
  component: () => <DocumentWorkspace />,
});

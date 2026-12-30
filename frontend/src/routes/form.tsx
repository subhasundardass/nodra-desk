import { createFileRoute } from "@tanstack/react-router";
import { InlineDocumentFormPage } from "../system/pages/inline-document-form";

export const Route = createFileRoute("/form")({
  component: InlineDocumentFormPage,
});

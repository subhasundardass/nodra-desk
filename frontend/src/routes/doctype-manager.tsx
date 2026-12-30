import { createFileRoute } from "@tanstack/react-router";
import { DocTypeManagerPage } from "../system/pages/doctype-manager";

export const Route = createFileRoute("/doctype-manager")({
  component: DocTypeManagerPage,
});

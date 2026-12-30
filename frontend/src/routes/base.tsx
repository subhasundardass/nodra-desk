import { createFileRoute } from "@tanstack/react-router";
import { BaseDashboardPage } from "../modules/base/pages/base-dashboard";

export const Route = createFileRoute("/base")({
  component: BaseDashboardPage,
});

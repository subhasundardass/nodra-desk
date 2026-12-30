import { createFileRoute } from "@tanstack/react-router";
import { OverviewPage } from "../system/pages/overview";

export const Route = createFileRoute("/")({
  component: OverviewPage,
});

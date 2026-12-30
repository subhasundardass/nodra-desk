import { createFileRoute } from "@tanstack/react-router";
import { AccountingDashboardPage } from "../modules/accounting/pages/accounting-dashboard";

export const Route = createFileRoute("/accounting")({
  component: AccountingDashboardPage,
});

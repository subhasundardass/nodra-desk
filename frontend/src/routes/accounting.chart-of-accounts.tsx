import { createFileRoute } from "@tanstack/react-router";
import { ChartOfAccountsPage } from "../modules/accounting/pages/chart-of-accounts";

export const Route = createFileRoute("/accounting/chart-of-accounts")({
  component: ChartOfAccountsPage,
});

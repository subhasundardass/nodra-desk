import { createFileRoute } from "@tanstack/react-router";
import { ReceiptEntryPage } from "../modules/accounting/pages/receipt-entry";

export const Route = createFileRoute("/accounting/receipt-entry")({
  component: ReceiptEntryPage,
});

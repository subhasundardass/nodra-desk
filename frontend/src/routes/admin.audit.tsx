import { createFileRoute } from "@tanstack/react-router";
import { AuditLogPage } from "../system/pages/admin-audit";

export const Route = createFileRoute("/admin/audit")({
  component: AuditLogPage,
});

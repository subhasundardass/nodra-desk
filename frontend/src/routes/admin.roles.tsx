import { createFileRoute } from "@tanstack/react-router";
import { AdminRolesPage } from "../system/pages/admin-roles";

export const Route = createFileRoute("/admin/roles")({
  component: AdminRolesPage,
});

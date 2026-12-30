import { createFileRoute } from "@tanstack/react-router";
import { AdminUsersPage } from "../system/pages/admin-users";

export const Route = createFileRoute("/admin/users")({
  component: AdminUsersPage,
});

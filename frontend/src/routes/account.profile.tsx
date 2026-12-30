import { createFileRoute } from "@tanstack/react-router";
import { AccountProfilePage } from "../system/pages/account-profile";

export const Route = createFileRoute("/account/profile")({
  component: AccountProfilePage,
});

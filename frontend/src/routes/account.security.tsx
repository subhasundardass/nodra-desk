import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { AccountSecurityPage } from "../system/pages/account-security";

export const Route = createFileRoute("/account/security")({
  component: AccountSecurityRoute,
});

function AccountSecurityRoute() {
  const navigate = useNavigate();
  return <AccountSecurityPage onPasswordChanged={() => navigate({ to: "/login", search: { redirect: undefined } })} />;
}

import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { LoginPage } from "../core/auth/pages/login-page";

export const Route = createFileRoute("/login")({
  validateSearch: (search: Record<string, unknown>) => ({
    redirect: typeof search.redirect === "string" ? search.redirect : undefined,
  }),
  component: LoginRoute,
});

function LoginRoute() {
  const navigate = useNavigate();
  const { redirect } = Route.useSearch();
  return <LoginPage redirect={redirect} onNavigateHome={() => navigate({ to: "/" })} />;
}

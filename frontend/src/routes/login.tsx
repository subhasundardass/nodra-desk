import { useState, type FormEvent } from "react";
import { createFileRoute, useNavigate, useSearch } from "@tanstack/react-router";
import { ArrowRight, Eye, EyeOff, LockKeyhole, Mail, ShieldCheck } from "lucide-react";

import { login } from "../api/auth";
import { getApiErrorMessage } from "../api/client";
import { saveSession } from "../auth/session";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";

export const Route = createFileRoute("/login")({
  validateSearch: (search: Record<string, unknown>) => ({
    redirect: typeof search.redirect === "string" ? search.redirect : undefined,
  }),
  component: LoginPage,
});

function LoginPage() {
  const navigate = useNavigate();
  const { redirect } = useSearch({ from: "/login" });
  const [email, setEmail] = useState("admin@example.com");
  const [password, setPassword] = useState("admin123");
  const [showPassword, setShowPassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submitting) return;
    setError("");
    setSubmitting(true);
    try {
      const session = await login(email, password);
      saveSession(session.token, session.user, session.expires_at);
      const destination = redirect?.startsWith("/") && redirect !== "/login" ? redirect : "/";
      if (destination === "/") await navigate({ to: "/" });
      else window.location.assign(destination);
    } catch (cause) {
      setError(getApiErrorMessage(cause, "Sign in failed. Check your details and try again."));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="auth-page">
      <section className="auth-panel">
        <div className="auth-brand">
          <span className="auth-brand-mark">N</span>
          <div>
            <strong>Nodra Desk</strong>
            <span>Business workspace</span>
          </div>
        </div>

        <div className="auth-heading">
          <span className="auth-eyebrow"><ShieldCheck size={13} /> SECURE WORKSPACE</span>
          <h1>Sign in to Nodra Desk</h1>
          <p>Enter your account details to continue to your workspace.</p>
        </div>

        <form className="auth-form" onSubmit={submit}>
          <label className="auth-field" htmlFor="login-email">
            <span>Email address</span>
            <span className="auth-input-wrap">
              <Mail size={15} aria-hidden="true" />
              <Input
                id="login-email"
                type="email"
                autoComplete="username"
                autoFocus
                required
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                placeholder="you@company.com"
              />
            </span>
          </label>

          <label className="auth-field" htmlFor="login-password">
            <span>Password</span>
            <span className="auth-input-wrap">
              <LockKeyhole size={15} aria-hidden="true" />
              <Input
                id="login-password"
                type={showPassword ? "text" : "password"}
                autoComplete="current-password"
                required
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                placeholder="Enter your password"
              />
              <button
                className="auth-password-toggle"
                type="button"
                onClick={() => setShowPassword((value) => !value)}
                aria-label={showPassword ? "Hide password" : "Show password"}
              >
                {showPassword ? <EyeOff size={15} /> : <Eye size={15} />}
              </button>
            </span>
          </label>

          {error && <p className="auth-error" role="alert">{error}</p>}

          <Button type="submit" variant="primary" className="auth-submit" disabled={submitting || !email.trim() || !password}>
            {submitting ? "Signing in…" : "Sign in"}
            {!submitting && <ArrowRight size={15} />}
          </Button>
        </form>

        <div className="auth-security-note">
          <LockKeyhole size={13} />
          <span>Your session is protected and expires automatically.</span>
        </div>
      </section>
      <footer className="auth-footer">
        <span>NODRA DESK</span>
        <span>Business workspace · Secure sign in</span>
      </footer>
    </main>
  );
}

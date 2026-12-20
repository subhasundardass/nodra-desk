import { useEffect, useState, type FormEvent } from "react";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useAuth } from "../auth/provider";
import { getApiErrorMessage } from "../api";

export const Route = createFileRoute("/login")({ component: LoginPage });

function LoginPage() {
  const { user, isLoading, login } = useAuth();
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!isLoading && user) void navigate({ to: "/" });
  }, [isLoading, user, navigate]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      await login(email, password);
      await navigate({ to: "/" });
    } catch (cause) {
      setError(getApiErrorMessage(cause, "Sign in failed. Check your email and password."));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="login-screen">
      <section className="login-panel">
        <div className="login-brand"><span className="brand-mark">N</span><div><strong>Nodra Desk</strong><small>Business workspace</small></div></div>
        <h1>Sign in</h1>
        <p className="login-description">Sign in with your Nodra Desk account to continue.</p>
        <form onSubmit={submit} className="login-form">
          <label htmlFor="login-email">Email</label>
          <input id="login-email" type="email" autoComplete="username" required value={email} onChange={(event) => setEmail(event.target.value)} />
          <label htmlFor="login-password">Password</label>
          <input id="login-password" type="password" autoComplete="current-password" required value={password} onChange={(event) => setPassword(event.target.value)} />
          {error && <p className="login-error" role="alert">{error}</p>}
          <button type="submit" disabled={submitting || isLoading}>{submitting ? "Signing in…" : "Sign in"}</button>
        </form>
      </section>
    </main>
  );
}

import { useState, type FormEvent } from "react";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { CheckCircle2, KeyRound, LockKeyhole } from "lucide-react";

import { changePassword } from "../api/auth";
import { getApiErrorMessage } from "../api/client";
import { clearSession } from "../auth/session";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/account/security")({
  component: AccountSecurityPage,
});

function AccountSecurityPage() {
  const navigate = useNavigate();
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSuccess(false);
    if (newPassword !== confirmPassword) {
      setError("The new passwords do not match.");
      return;
    }
    if (newPassword.length < 8) {
      setError("Use at least 8 characters for your new password.");
      return;
    }

    setBusy(true);
    try {
      await changePassword({
        current_password: currentPassword,
        new_password: newPassword,
      });
      setSuccess(true);
      clearSession();
      await navigate({
        to: "/login",
        search: { redirect: undefined },
      });
    } catch (cause) {
      setError(getApiErrorMessage(cause, "Could not change your password."));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="ACCOUNT / SECURITY"
        title="Change password"
        description="Update your password. Other active sessions will be signed out."
      />
      <WorkspaceSection className="workspace-form-panel account-security-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2>
              <KeyRound size={15} /> Password details
            </h2>
            <p>Choose a strong password that you do not use elsewhere.</p>
          </div>
        </div>
        <form className="account-security-form" onSubmit={submit}>
          <label className="auth-field" htmlFor="current-password">
            <span>Current password</span>
            <Input
              id="current-password"
              type="password"
              autoComplete="current-password"
              required
              value={currentPassword}
              onChange={(event) => setCurrentPassword(event.target.value)}
            />
          </label>
          <label className="auth-field" htmlFor="new-password">
            <span>New password</span>
            <Input
              id="new-password"
              type="password"
              autoComplete="new-password"
              minLength={8}
              required
              value={newPassword}
              onChange={(event) => setNewPassword(event.target.value)}
            />
            <small className="account-security-help">
              Use at least 8 characters.
            </small>
          </label>
          <label className="auth-field" htmlFor="confirm-password">
            <span>Confirm new password</span>
            <Input
              id="confirm-password"
              type="password"
              autoComplete="new-password"
              minLength={8}
              required
              value={confirmPassword}
              onChange={(event) => setConfirmPassword(event.target.value)}
            />
          </label>
          {error && (
            <p className="auth-error" role="alert">
              {error}
            </p>
          )}
          {success && (
            <p className="account-security-success" role="status">
              <CheckCircle2 size={14} /> Password updated.
            </p>
          )}
          <div className="account-security-actions">
            <Button
              type="submit"
              disabled={
                busy || !currentPassword || !newPassword || !confirmPassword
              }
            >
              <LockKeyhole size={14} /> {busy ? "Updating…" : "Update password"}
            </Button>
          </div>
        </form>
      </WorkspaceSection>
    </div>
  );
}

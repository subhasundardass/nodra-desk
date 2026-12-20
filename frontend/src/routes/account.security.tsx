import { useCallback, useEffect, useState, type FormEvent } from "react";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { CheckCircle2, KeyRound, LockKeyhole, Monitor, ShieldCheck, X } from "lucide-react";

import { changePassword, listSessions, revokeSession, type SessionInfo } from "../api/auth";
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
  const [sessions, setSessions] = useState<SessionInfo[]>([]);
  const [sessionsBusy, setSessionsBusy] = useState(true);
  const [revokingSession, setRevokingSession] = useState<number | null>(null);
  const [sessionsError, setSessionsError] = useState("");

  const refreshSessions = useCallback(async () => {
    setSessionsBusy(true);
    setSessionsError("");
    try {
      setSessions(await listSessions());
    } catch (cause) {
      setSessionsError(getApiErrorMessage(cause, "Could not load active sessions."));
    } finally {
      setSessionsBusy(false);
    }
  }, []);

  useEffect(() => {
    void refreshSessions();
  }, [refreshSessions]);

  async function revokeActiveSession(session: SessionInfo) {
    setRevokingSession(session.id);
    setSessionsError("");
    try {
      await revokeSession(session.id);
      setSessions((current) => current.filter((item) => item.id !== session.id));
    } catch (cause) {
      setSessionsError(getApiErrorMessage(cause, "Could not revoke this session."));
    } finally {
      setRevokingSession(null);
    }
  }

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

      <WorkspaceSection className="workspace-form-panel account-sessions-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2><ShieldCheck size={15} /> Active sessions</h2>
            <p>Review sign-ins for this account and revoke sessions you no longer recognize.</p>
          </div>
          <Button type="button" variant="secondary" disabled={sessionsBusy} onClick={() => void refreshSessions()}>
            Refresh
          </Button>
        </div>
        {sessionsError && <p className="auth-error" role="alert">{sessionsError}</p>}
        {sessionsBusy ? (
          <p className="account-sessions-empty">Loading active sessions…</p>
        ) : sessions.length === 0 ? (
          <p className="account-sessions-empty">No active sessions found.</p>
        ) : (
          <div className="account-sessions-list">
            {sessions.map((session) => (
              <div className="account-session-row" key={session.id}>
                <div className="account-session-icon"><Monitor size={16} /></div>
                <div className="account-session-details">
                  <strong>Session #{session.id} {session.current && <span className="account-session-current">Current session</span>}</strong>
                  <span>Signed in: {new Date(session.created_at).toLocaleString()}</span>
                  <span>Idle expiry: {new Date(session.expires_at).toLocaleString()}</span>
                </div>
                {!session.current && (
                  <Button type="button" variant="secondary" disabled={revokingSession === session.id} onClick={() => void revokeActiveSession(session)}>
                    <X size={13} /> {revokingSession === session.id ? "Revoking…" : "Revoke"}
                  </Button>
                )}
              </div>
            ))}
          </div>
        )}
      </WorkspaceSection>
    </div>
  );
}

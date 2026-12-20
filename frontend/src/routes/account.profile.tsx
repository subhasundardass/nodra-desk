import { useState, type FormEvent } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { CheckCircle2, ShieldCheck, UserRound } from "lucide-react";

import { updateProfile, type AuthUser } from "../api/auth";
import { getApiErrorMessage } from "../api/client";
import { readSession, updateSessionUser } from "../auth/session";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/account/profile")({
  component: AccountProfilePage,
});

function AccountProfilePage() {
  const session = readSession();
  const [user, setUser] = useState<AuthUser | null>(session.user);
  const [name, setName] = useState(session.user?.name ?? "");
  const [phone, setPhone] = useState(session.user?.phone ?? "");
  const [timezone, setTimezone] = useState(session.user?.timezone || "UTC");
  const [language, setLanguage] = useState(session.user?.language || "en");
  const [profileImage, setProfileImage] = useState(session.user?.profile_image ?? "");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSuccess(false);
    setBusy(true);

    try {
      const updated = await updateProfile({
        name,
        phone,
        timezone,
        language,
        profile_image: profileImage,
      });
      setUser(updated);
      setName(updated.name);
      setPhone(updated.phone);
      setTimezone(updated.timezone);
      setLanguage(updated.language);
      setProfileImage(updated.profile_image);
      updateSessionUser(updated);
      setSuccess(true);
    } catch (cause) {
      setError(getApiErrorMessage(cause, "Could not update your profile."));
    } finally {
      setBusy(false);
    }
  }

  const initials = (user?.name || user?.email || "U").trim().charAt(0).toUpperCase();

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="ACCOUNT / PROFILE"
        title="Profile"
        description="Manage the personal details associated with your Nodra Desk account."
      />
      <WorkspaceSection className="account-profile-panel">
        <div className="account-profile-summary">
          {user?.profile_image ? (
            <img className="account-profile-avatar-image" src={user.profile_image} alt="" />
          ) : (
            <span className="account-profile-avatar" aria-hidden="true">{initials}</span>
          )}
          <div>
            <h2>{user?.name || user?.email || "Signed-in user"}</h2>
            <p>Account profile</p>
          </div>
        </div>

        <form className="account-profile-form" onSubmit={submit}>
          <div className="account-profile-edit-grid">
            <label className="auth-field" htmlFor="profile-name">
              <span>Full name</span>
              <Input
                id="profile-name"
                autoComplete="name"
                maxLength={120}
                required
                value={name}
                onChange={(event) => setName(event.target.value)}
              />
            </label>
            <label className="auth-field" htmlFor="profile-email">
              <span>Email address</span>
              <Input id="profile-email" type="email" value={user?.email ?? ""} disabled />
              <small className="account-profile-help">Email is managed by the administrator.</small>
            </label>
            <label className="auth-field" htmlFor="profile-phone">
              <span>Phone</span>
              <Input
                id="profile-phone"
                type="tel"
                autoComplete="tel"
                maxLength={32}
                value={phone}
                onChange={(event) => setPhone(event.target.value)}
              />
            </label>
            <label className="auth-field" htmlFor="profile-timezone">
              <span>Timezone</span>
              <Input
                id="profile-timezone"
                placeholder="Asia/Kolkata"
                value={timezone}
                onChange={(event) => setTimezone(event.target.value)}
              />
              <small className="account-profile-help">Use an IANA timezone, e.g. Asia/Kolkata.</small>
            </label>
            <label className="auth-field" htmlFor="profile-language">
              <span>Language</span>
              <Input
                id="profile-language"
                placeholder="en"
                value={language}
                onChange={(event) => setLanguage(event.target.value)}
              />
              <small className="account-profile-help">Language tag, e.g. en or en-US.</small>
            </label>
            <label className="auth-field" htmlFor="profile-image">
              <span>Profile image URL</span>
              <Input
                id="profile-image"
                type="url"
                placeholder="https://example.com/avatar.jpg"
                value={profileImage}
                onChange={(event) => setProfileImage(event.target.value)}
              />
            </label>
          </div>

          <div className="account-profile-readonly">
            <div className="account-profile-field">
              <span>Account ID</span>
              <strong>{user?.id ?? "Not available"}</strong>
            </div>
            <div className="account-profile-field account-profile-roles">
              <span>Assigned roles</span>
              <div>
                {user?.roles?.length ? (
                  user.roles.map((role) => (
                    <span className="account-role-chip" key={role}>
                      <ShieldCheck size={12} aria-hidden="true" />
                      {role}
                    </span>
                  ))
                ) : (
                  <span className="account-profile-muted">No roles assigned</span>
                )}
              </div>
            </div>
          </div>

          {error && <p className="auth-error" role="alert">{error}</p>}
          {success && (
            <p className="account-profile-success" role="status">
              <CheckCircle2 size={14} /> Profile updated successfully.
            </p>
          )}
          <div className="account-profile-actions">
            <Button type="submit" disabled={busy || !name.trim()}>
              {busy ? "Saving…" : "Save changes"}
            </Button>
          </div>
        </form>
        <p className="account-profile-note">
          <UserRound size={13} aria-hidden="true" />
          Email, account ID, and assigned roles cannot be changed from this page.
        </p>
      </WorkspaceSection>
    </div>
  );
}

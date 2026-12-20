import { createFileRoute } from "@tanstack/react-router";
import { ShieldCheck, UserRound } from "lucide-react";

import { readSession } from "../auth/session";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/account/profile")({
  component: AccountProfilePage,
});

function AccountProfilePage() {
  const { user } = readSession();

  return (
    <div className="workspace-page">
      <WorkspaceHeader
        eyebrow="ACCOUNT / PROFILE"
        title="Profile"
        description="View your Nodra Desk account details and assigned roles."
      />
      <WorkspaceSection className="account-profile-panel">
        <div className="account-profile-summary">
          <span className="account-profile-avatar" aria-hidden="true">
            {(user?.email?.[0] ?? "U").toUpperCase()}
          </span>
          <div>
            <h2>{user?.email ?? "Signed-in user"}</h2>
            <p>Account profile</p>
          </div>
        </div>
        <div className="account-profile-details">
          <div className="account-profile-field">
            <span>Email address</span>
            <strong>{user?.email ?? "Not available"}</strong>
          </div>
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
        <p className="account-profile-note">
          <UserRound size={13} aria-hidden="true" />
          Profile details are managed by your Nodra Desk administrator.
        </p>
      </WorkspaceSection>
    </div>
  );
}

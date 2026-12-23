import { apiRequest, desktopService, platformRequest, readJSON, readVoid, sessionToken } from "./client";

export type AuthUser = {
  id: number; name: string; email: string; phone: string; timezone: string;
  language: string; profile_image: string; roles: string[];
};
export type LoginResponse = { token: string; expires_at: string; user: AuthUser };
export type CurrentSession = { id: number; user: AuthUser; created_at: string; expires_at: string };
export type SessionInfo = { id: number; created_at: string; expires_at: string; current: boolean };
export type UpdateProfileRequest = {
  name: string; phone: string; timezone: string; language: string; profile_image: string;
};
export type ChangePasswordRequest = { current_password: string; new_password: string };

export function login(email: string, password: string): Promise<LoginResponse> {
  const request = { email: email.trim().toLowerCase(), password };
  return platformRequest(
    async () => (await desktopService()).Login(request),
    async () => readJSON<LoginResponse>(
      await apiRequest("/api/v1/auth/login", {
        method: "POST", auth: false, body: JSON.stringify(request),
      }),
      "Could not sign in.",
    ),
  );
}

export function getCurrentSession(token: string): Promise<CurrentSession> {
  return platformRequest(
    async () => (await desktopService()).GetCurrentSession(token),
    async () => readJSON<CurrentSession>(
      await apiRequest("/api/v1/auth/me", { token }), "Could not validate your session.",
    ),
  );
}

export function updateProfile(request: UpdateProfileRequest): Promise<AuthUser> {
  return platformRequest(
    async () => (await desktopService()).UpdateProfile(sessionToken(), request),
    async () => readJSON<AuthUser>(
      await apiRequest("/api/v1/auth/profile", { method: "PUT", body: JSON.stringify(request) }),
      "Could not update your profile.",
    ),
  );
}

export function changePassword(request: ChangePasswordRequest): Promise<void> {
  return platformRequest(
    async () => { await (await desktopService()).ChangePassword(sessionToken(), request); },
    async () => readVoid(
      await apiRequest("/api/v1/auth/change-password", { method: "POST", body: JSON.stringify(request) }),
      "Could not change password.",
    ),
  );
}

export function logout(token: string): Promise<void> {
  return platformRequest(
    async () => { await (await desktopService()).Logout(token); },
    async () => readVoid(
      await apiRequest("/api/v1/auth/logout", { method: "POST", token }), "Could not sign out.",
    ),
  );
}

export function listSessions(): Promise<SessionInfo[]> {
  return platformRequest(
    async () => (await desktopService()).ListSessions(sessionToken()),
    async () => readJSON<SessionInfo[]>(
      await apiRequest("/api/v1/auth/sessions"), "Could not load active sessions.",
    ),
  );
}

export function revokeSession(sessionId: number): Promise<void> {
  return platformRequest(
    async () => { await (await desktopService()).RevokeSession(sessionToken(), sessionId); },
    async () => readVoid(
      await apiRequest("/api/v1/auth/sessions/" + sessionId, { method: "DELETE" }),
      "Could not revoke the session.",
    ),
  );
}

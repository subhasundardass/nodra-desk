import { nodra } from "./nodra";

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
  return nodra.call<LoginResponse>("Auth", "login", {
    email: email.trim().toLowerCase(),
    password,
  }, "");
}

export function getCurrentSession(token: string): Promise<CurrentSession> {
  return nodra.call<CurrentSession>("Auth", "me", {}, token);
}

export function updateProfile(request: UpdateProfileRequest): Promise<AuthUser> {
  return nodra.call<AuthUser>("Auth", "update_profile", {
    name: request.name,
    phone: request.phone,
    timezone: request.timezone,
    language: request.language,
    profile_image: request.profile_image,
  });
}

export function changePassword(request: ChangePasswordRequest): Promise<void> {
  return nodra.call<void>("Auth", "change_password", {
    current_password: request.current_password,
    new_password: request.new_password,
  });
}

export function logout(token: string): Promise<void> {
  return nodra.call<void>("Auth", "logout", {}, token);
}

export function listSessions(): Promise<SessionInfo[]> {
  return nodra.call<SessionInfo[]>("Auth", "list_sessions");
}

export function revokeSession(sessionId: number): Promise<void> {
  return nodra.call<void>("Auth", "revoke_session", { session_id: sessionId });
}

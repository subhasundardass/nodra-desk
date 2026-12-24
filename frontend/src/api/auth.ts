import { nodra } from "./nodra";

export type AuthUser = {
  id: number; name: string; email: string; phone: string; timezone: string;
  language: string; profile_image: string; roles: string[]; active: boolean;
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


export type AdminUser = AuthUser;
export type AdminRole = { name: string; permissions: string[]; user_count: number };
export type CreateUserRequest = {
  name: string; email: string; password: string; phone: string;
  timezone: string; language: string; roles: string[];
};
export type UpdateUserRequest = {
  user_id: number; name: string; email: string; phone: string;
  timezone: string; language: string; profile_image: string;
  active?: boolean; roles: string[];
};

export function listAdminUsers(): Promise<AdminUser[]> {
  return nodra.call<AdminUser[]>("Auth", "list_users");
}
export function createAdminUser(request: CreateUserRequest): Promise<AdminUser> {
  return nodra.call<AdminUser>("Auth", "create_user", request);
}
export function updateAdminUser(request: UpdateUserRequest): Promise<AdminUser> {
  return nodra.call<AdminUser>("Auth", "update_user", request);
}
function normalizeAdminRole(role: AdminRole): AdminRole {
  return {
    ...role,
    permissions: Array.isArray(role.permissions) ? role.permissions : [],
    user_count: Number.isFinite(role.user_count) ? role.user_count : 0,
  };
}

export async function listAdminRoles(): Promise<AdminRole[]> {
  const roles = await nodra.call<AdminRole[]>("Auth", "list_roles");
  return Array.isArray(roles) ? roles.map(normalizeAdminRole) : [];
}
export async function createAdminRole(name: string, permissions: string[]): Promise<AdminRole> {
  const role = await nodra.call<AdminRole>("Auth", "create_role", { name, permissions });
  return normalizeAdminRole(role);
}
export async function updateAdminRole(roleName: string, permissions: string[]): Promise<AdminRole> {
  const role = await nodra.call<AdminRole>("Auth", "update_role", { role_name: roleName, permissions });
  return normalizeAdminRole(role);
}
export function deleteAdminRole(roleName: string): Promise<void> {
  return nodra.call<void>("Auth", "delete_role", { role_name: roleName });
}

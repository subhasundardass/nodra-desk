import { apiRequest, desktopService, isDesktop, readJSON, readVoid, sessionToken } from "./client";
import type { CurrentSession, LoginResponse } from "./types";

export async function login(email: string, password: string): Promise<LoginResponse> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.Login({ email, password }) as Promise<LoginResponse>;
  }
  return readJSON(await apiRequest("/api/v1/auth/login", {
    method: "POST", auth: false, body: JSON.stringify({ email, password }),
  }), "Could not sign in");
}

export async function currentSession(): Promise<CurrentSession> {
  const token = sessionToken();
  if (!token) throw new Error("No active session");
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetCurrentSession(token) as Promise<CurrentSession>;
  }
  return readJSON(await apiRequest("/api/v1/auth/me"), "Could not restore session");
}

export async function logout(): Promise<void> {
  const token = sessionToken();
  if (!token) return;
  if (isDesktop()) {
    const service = await desktopService();
    await service.Logout(token);
    return;
  }
  await readVoid(await apiRequest("/api/v1/auth/logout", { method: "POST" }), "Could not sign out");
}

export async function changePassword(currentPassword: string, newPassword: string): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.ChangePassword(sessionToken(), { current_password: currentPassword, new_password: newPassword });
    return;
  }
  await readVoid(await apiRequest("/api/v1/auth/change-password", {
    method: "POST",
    body: JSON.stringify({ current_password: currentPassword, new_password: newPassword }),
  }), "Could not change password");
}

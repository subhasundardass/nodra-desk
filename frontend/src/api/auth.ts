import { apiRequest, desktopService, isDesktop, readJSON, readVoid } from "./client";

export type AuthUser = {
  id: number;
  email: string;
  roles: string[];
};

export type LoginResponse = {
  token: string;
  expires_at: string;
  user: AuthUser;
};

export type CurrentSession = { user: AuthUser; expires_at: string };\n\nexport type ChangePasswordRequest = {
  current_password: string;
  new_password: string;
};

export async function login(email: string, password: string): Promise<LoginResponse> {
  const request = { email: email.trim().toLowerCase(), password };
  if (isDesktop()) {
    const service = await desktopService();
    return service.Login(request);
  }
  return readJSON(
    await apiRequest("/api/v1/auth/login", {
      method: "POST",
      auth: false,
      body: JSON.stringify(request),
    }),
    "Could not sign in.",
  );
}

export async function changePassword(request: ChangePasswordRequest): Promise<void> {
  if (isDesktop()) {
    throw new Error("Password changes are not available in the desktop client yet.");
  }
  return readVoid(
    await apiRequest("/api/v1/auth/change-password", {
      method: "POST",
      body: JSON.stringify(request),
    }),
    "Could not change password.",
  );
}

export async function logout(token: string): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.Logout(token);
  }
  if (!isDesktop()) {\n    await readVoid(await apiRequest("/api/v1/auth/logout", { method: "POST" }), "Could not sign out.");\n  }
}

import {
  apiRequest,
  desktopService,
  isDesktop,
  readJSON,
  readVoid,
  sessionToken,
} from "./client";

export type AuthUser = {
  id: number;
  name: string;
  email: string;
  phone: string;
  timezone: string;
  language: string;
  profile_image: string;
  roles: string[];
};

export type LoginResponse = {
  token: string;
  expires_at: string;
  user: AuthUser;
};

export type CurrentSession = {
  user: AuthUser;
  expires_at: string;
};

export type UpdateProfileRequest = {
  name: string;
  phone: string;
  timezone: string;
  language: string;
  profile_image: string;
};

export type ChangePasswordRequest = {
  current_password: string;
  new_password: string;
};

export async function login(
  email: string,
  password: string,
): Promise<LoginResponse> {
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

export async function getCurrentSession(
  token: string,
): Promise<CurrentSession> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetCurrentSession(token);
  }
  return readJSON(
    await apiRequest("/api/v1/auth/me"),
    "Could not validate your session.",
  );
}

export async function updateProfile(
  request: UpdateProfileRequest,
): Promise<AuthUser> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.UpdateProfile(sessionToken(), request);
  }
  return readJSON(
    await apiRequest("/api/v1/auth/profile", {
      method: "PUT",
      body: JSON.stringify(request),
    }),
    "Could not update your profile.",
  );
}

export async function changePassword(
  request: ChangePasswordRequest,
): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.ChangePassword(
      sessionStorage.getItem("session_token") ?? "",
      request,
    );
    return;
  }
  await readVoid(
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
    return;
  }
  await readVoid(
    await apiRequest("/api/v1/auth/logout", { method: "POST" }),
    "Could not sign out.",
  );
}

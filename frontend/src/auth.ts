export type AuthUser = {
  id: number;
  email: string;
  roles: string[];
};

type LoginResponse = {
  token: string;
  expires_at: string;
  user: AuthUser;
};

type SessionResponse = {
  user: AuthUser;
  expires_at: string;
};

declare global {
  interface Window {
    NodraDesk?: { apiBase?: string };
  }
}

function isDesktop(): boolean {
  return window.location.protocol === "wails:" ||
    window.location.hostname === "wails.localhost" ||
    window.location.hostname.endsWith(".wails.localhost");
}

function token(): string {
  return sessionStorage.getItem("session_token") ?? "";
}

function saveToken(value: string) {
  sessionStorage.setItem("session_token", value);
}

function clearToken() {
  sessionStorage.removeItem("session_token");
}

async function desktopService() {
  return import("../bindings/github.com/incurl/nodra-desk/internal/transport/desktop/service.js");
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Content-Type", "application/json");
  if (token()) headers.set("Authorization", `Bearer ${token()}`);
  const response = await fetch(`${window.NodraDesk?.apiBase ?? ""}${path}`, { ...init, headers });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(body.error ?? "Authentication request failed");
  return body as T;
}

export async function signIn(email: string, password: string): Promise<AuthUser> {
  let result: LoginResponse;
  if (isDesktop()) {
    const service = await desktopService();
    result = await service.Login({ email, password }) as LoginResponse;
  } else {
    result = await request<LoginResponse>("/api/v1/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
  }
  saveToken(result.token);
  return result.user;
}

export async function getCurrentSession(): Promise<AuthUser | null> {
  if (!token()) return null;
  try {
    let result: SessionResponse;
    if (isDesktop()) {
      const service = await desktopService();
      result = await service.GetCurrentSession(token()) as SessionResponse;
    } else {
      result = await request<SessionResponse>("/api/v1/auth/session");
    }
    return result.user;
  } catch {
    clearToken();
    return null;
  }
}

export async function signOut(): Promise<void> {
  const currentToken = token();
  try {
    if (currentToken && isDesktop()) {
      const service = await desktopService();
      await service.Logout(currentToken);
    } else if (currentToken) {
      await request<void>("/api/v1/auth/logout", { method: "POST" });
    }
  } finally {
    clearToken();
  }
}

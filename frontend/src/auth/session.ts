import type { AuthUser } from "../api/auth";
import { sessionToken, setSessionToken } from "../api/client";

const TOKEN_KEY = "session_token";
const USER_KEY = "session_user";
const EXPIRY_KEY = "session_expires_at";

export function saveSession(token: string, user: AuthUser, expiresAt: string) {
  setSessionToken(token);
  sessionStorage.setItem(USER_KEY, JSON.stringify(user));
  sessionStorage.setItem(EXPIRY_KEY, expiresAt);
  window.dispatchEvent(new Event("nodra:session-updated"));
}

export function clearSession() {
  setSessionToken(null);
  sessionStorage.removeItem(USER_KEY);
  sessionStorage.removeItem(EXPIRY_KEY);
}

export function readSession(): { token: string; user: AuthUser | null } {
  const token = sessionToken();
  const expiry = sessionStorage.getItem(EXPIRY_KEY);
  if (!token || (expiry && Date.parse(expiry) <= Date.now())) {
    clearSession();
    return { token: "", user: null };
  }

  try {
    const value = sessionStorage.getItem(USER_KEY);
    return { token, user: value ? (JSON.parse(value) as AuthUser) : null };
  } catch {
    clearSession();
    return { token: "", user: null };
  }
}

export function updateSessionUser(user: AuthUser): void {
  sessionStorage.setItem(USER_KEY, JSON.stringify(user));
  window.dispatchEvent(new Event("nodra:session-updated"));
}

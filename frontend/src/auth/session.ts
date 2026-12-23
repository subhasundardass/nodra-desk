import type { AuthUser } from "../api/auth";
import { getSessionValue, setSessionToken, setSessionValue, sessionToken } from "../api/client";

const USER_KEY = "session_user";
const EXPIRY_KEY = "session_expires_at";

export function saveSession(token: string, user: AuthUser, expiresAt: string) {
  setSessionToken(token);
  setSessionValue(USER_KEY, JSON.stringify(user));
  setSessionValue(EXPIRY_KEY, expiresAt);
  window.dispatchEvent(new Event("nodra:session-updated"));
}

export function clearSession() {
  setSessionToken(null);
  setSessionValue(USER_KEY, null);
  setSessionValue(EXPIRY_KEY, null);
}

export function readSession(): { token: string; user: AuthUser | null } {
  const token = sessionToken();
  if (!token) {
    clearSession();
    return { token: "", user: null };
  }

  try {
    const value = getSessionValue(USER_KEY);
    return { token, user: value ? (JSON.parse(value) as AuthUser) : null };
  } catch {
    clearSession();
    return { token: "", user: null };
  }
}

export function updateSessionUser(user: AuthUser): void {
  setSessionValue(USER_KEY, JSON.stringify(user));
  window.dispatchEvent(new Event("nodra:session-updated"));
}

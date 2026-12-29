import type { ApiErrorBody } from "./types";

declare global {
  interface Window {
    NodraDesk?: {
      apiBase?: string;
    };
  }
}

export type ApiErrorFrame = { function?: string; file: string; line: number };
export type ApiErrorDetails = { message?: string; file?: string; line?: number; stack?: ApiErrorFrame[] };

export class ApiError extends Error {
  readonly status?: number;
  readonly code?: string;
  readonly details?: unknown;

  constructor(message: string, options: { status?: number; code?: string; details?: unknown } = {}) {
    super(message);
    this.name = "ApiError";
    this.status = options.status;
    this.code = options.code;
    this.details = options.details;
  }
}

export function isDesktop(): boolean {
  if (typeof window === "undefined") return false;
  return (
    window.location.protocol === "wails:" ||
    window.location.hostname === "wails.localhost" ||
    window.location.hostname.endsWith(".wails.localhost")
  );
}

/**
 * Runs a platform operation through the active transport.
 *
 * Keep desktop bindings and HTTP endpoint details in API modules, while
 * centralizing the environment decision here. Both transports continue to
 * call the same application services/runtime on the backend.
 */
export function platformRequest<T>(
  desktop: () => Promise<T>,
  web: () => Promise<T>,
): Promise<T> {
  return isDesktop() ? desktop() : web();
}

function getApiBase(): string {
  if (typeof window === "undefined") return "";
  return window.NodraDesk?.apiBase ?? "";
}

// Desktop session tokens stay in module memory so they are not persisted in
// WebView storage. Browser sessions retain sessionStorage behavior.
let desktopToken = "";
const desktopSessionValues = new Map<string, string>();

export function getSessionValue(key: string): string | null {
  if (typeof window === "undefined") return null;
  return isDesktop()
    ? desktopSessionValues.get(key) ?? null
    : sessionStorage.getItem(key);
}

export function setSessionValue(key: string, value: string | null): void {
  if (typeof window === "undefined") return;
  if (isDesktop()) {
    if (value === null) desktopSessionValues.delete(key);
    else desktopSessionValues.set(key, value);
    return;
  }
  if (value === null) sessionStorage.removeItem(key);
  else sessionStorage.setItem(key, value);
}

export function sessionToken(): string {
  if (typeof window === "undefined") return "";
  return isDesktop() ? desktopToken : sessionStorage.getItem("session_token") ?? "";
}

export function setSessionToken(token: string | null): void {
  if (typeof window === "undefined") return;
  if (isDesktop()) {
    desktopToken = token ?? "";
    return;
  }
  if (token) {
    sessionStorage.setItem("session_token", token);
  } else {
    sessionStorage.removeItem("session_token");
  }
}

type ApiRequestOptions = RequestInit & { auth?: boolean; token?: string };

export async function apiRequest(path: string, options: ApiRequestOptions = {}): Promise<Response> {
  if (typeof window === "undefined") {
    throw new ApiError("Browser API cannot be called during server rendering.");
  }

  const { auth = true, token: requestToken, ...requestOptions } = options;
  const headers = new Headers(requestOptions.headers);

  if (requestOptions.body && !(requestOptions.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  if (auth) {
    const token = requestToken ?? sessionToken();
    if (token) headers.set("Authorization", `Bearer ${token}`);
  }

  const response = await fetch(`${getApiBase()}${path}`, { ...requestOptions, headers });
  if (response.status === 401 && auth && path !== "/api/v1/auth/change-password") {
    setSessionToken(null);
    setSessionValue("session_user", null);
    setSessionValue("session_expires_at", null);
    if (window.location.pathname !== "/login") {
      window.location.assign(`/login?redirect=${encodeURIComponent(window.location.pathname)}`);
    }
  }
  return response;
}

export async function desktopService() {
  return import("../../bindings/github.com/incurl/nodra-desk/internal/transport/desktop/service.js");
}

async function errorFromResponse(response: Response, fallback: string): Promise<ApiError> {
  const body = await response.json().catch(() => null) as ApiErrorBody | null;
  return new ApiError(body?.error || fallback, {
    status: response.status,
    code: body?.code,
    details: body?.details,
  });
}

export async function readJSON<T>(response: Response, fallback: string): Promise<T> {
  if (!response.ok) throw await errorFromResponse(response, fallback);
  return response.json() as Promise<T>;
}

export async function readVoid(response: Response, fallback: string): Promise<void> {
  if (!response.ok) throw await errorFromResponse(response, fallback);
}

export async function readBlob(response: Response, fallback: string): Promise<Blob> {
  if (!response.ok) throw await errorFromResponse(response, fallback);
  return response.blob();
}

export function getApiErrorMessage(error: unknown, fallback: string): string {
  if (error instanceof ApiError) {
    if (error.status === 401) {
      if (
        error.message.toLowerCase().includes("current password") ||
        error.message.toLowerCase().includes("invalid email or password")
      ) return error.message;
      return "Your session has expired or is invalid. Please sign in again.";
    }
    if (error.status === 403) {
      if (error.message.toLowerCase().includes("user account is inactive")) return error.message;
      return "You do not have permission to perform this action.";
    }
    const details = getApiErrorDetails(error);
    const location = details?.file ? ` (${details.file}:${details.line ?? 0})` : "";
    return error.message ? `${error.message}${location}` : fallback;
  }
  if (error instanceof Error) {
    const details = getApiErrorDetails(error);
    return details
      ? `Nodra could not complete this request. (${details.file}:${details.line ?? 0})`
      : error.message;
  }
  return fallback;
}


export function getApiErrorDetails(error: unknown): ApiErrorDetails | null {
  if (error instanceof ApiError && error.details && typeof error.details === "object") {
    const details = error.details as ApiErrorDetails;
    return details.file || details.stack?.length ? details : null;
  }

  // Wails transports Go errors as Error messages; parse the development-only representation.
  if (!(error instanceof Error)) return null;
  const source = error.message.match(/\n\nSource: (.+):(\d+)/);
  if (!source) return null;
  const stackStart = error.message.indexOf("\n\nStack trace:");
  const stackText = stackStart >= 0 ? error.message.slice(stackStart + 14).trim() : "";
  const stack: ApiErrorFrame[] = [];
  if (stackText) {
    for (const line of stackText.split("\n")) {
      const match = line.trim().match(/^(.+):(\d+)\s+(.*)$/);
      if (match) {
        stack.push({ file: match[1], line: Number(match[2]), function: match[3] });
      }
    }
  }
  const cause = error.message.match(/\nCause: (.*)/)?.[1];
  return { message: cause, file: source[1], line: Number(source[2]), stack };
}

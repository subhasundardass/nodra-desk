import type { ApiErrorBody } from "./types";

declare global {
  interface Window {
    NodraDesk?: {
      apiBase?: string;
    };
  }
}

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

function getApiBase(): string {
  if (typeof window === "undefined") return "";
  return window.NodraDesk?.apiBase ?? "";
}

export function sessionToken(): string {
  return typeof window === "undefined" ? "" : sessionStorage.getItem("session_token") ?? "";
}

type ApiRequestOptions = RequestInit & { auth?: boolean };

export async function apiRequest(path: string, options: ApiRequestOptions = {}): Promise<Response> {
  if (typeof window === "undefined") {
    throw new ApiError("Browser API cannot be called during server rendering.");
  }

  const { auth = true, ...requestOptions } = options;
  const headers = new Headers(requestOptions.headers);

  if (requestOptions.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  if (auth) {
    const token = sessionToken();
    if (token) headers.set("Authorization", `Bearer ${token}`);
  }

  return fetch(`${getApiBase()}${path}`, { ...requestOptions, headers });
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

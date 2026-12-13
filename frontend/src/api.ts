import * as DesktopService from "../bindings/github.com/incurl/nodra-desk/internal/transport/desktop/service.js";

export type Job = {
  id: number;
  name: string;
  status: string;
  input: Record<string, unknown>;
  created_at: string;
};

declare global {
  interface Window {
    NodraDesk?: { apiBase?: string };
  }
}

const desktop = () =>
  window.location.protocol === "wails:" ||
  window.location.hostname === "wails.localhost" ||
  window.location.hostname.endsWith(".wails.localhost");

const apiBase = window.NodraDesk?.apiBase ?? "";

type ApiRequestOptions = RequestInit & {
  auth?: boolean;
};

async function apiRequest(
  path: string,
  options: ApiRequestOptions = {},
): Promise<Response> {
  const { auth = true, ...requestOptions } = options;

  const headers = new Headers(requestOptions.headers);

  if (requestOptions.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  if (auth) {
    const token = sessionStorage.getItem("session_token");

    if (token) {
      headers.set("Authorization", `Bearer ${token}`);
    }
  }

  return fetch(`${apiBase}${path}`, {
    ...requestOptions,
    headers,
  });
}

export async function listJobs(): Promise<Job[]> {
  if (desktop()) return DesktopService.GetJobs(50, 0);

  const response = await apiRequest("/api/v1/jobs");

  if (!response.ok) throw new Error("Could not load jobs");

  return response.json();
}

export async function createJob(name: string): Promise<Job> {
  if (desktop()) return DesktopService.CreateJob(name, {});

  const response = await apiRequest("/api/v1/jobs", {
    method: "POST",
    auth: false,
    body: JSON.stringify({ name, input: {} }),
  });

  if (!response.ok) throw new Error("Could not create job");

  return response.json();
}

export async function cancelJob(id: number): Promise<void> {
  if (desktop()) return DesktopService.CancelJob(id);

  const response = await apiRequest(`/api/v1/jobs/${id}/cancel`, {
    method: "POST",
  });

  if (!response.ok) throw new Error("Could not cancel job");
}

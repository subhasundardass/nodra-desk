export type Job = {
  id: number;
  name: string;
  status: string;
  input: Record<string, unknown>;
  created_at: string;
};

declare global {
  interface Window {
    NodraDesk?: {
      apiBase?: string;
    };
  }
}

function isDesktop(): boolean {
  if (typeof window === "undefined") {
    return false;
  }

  return (
    window.location.protocol === "wails:" ||
    window.location.hostname === "wails.localhost" ||
    window.location.hostname.endsWith(".wails.localhost")
  );
}

function getApiBase(): string {
  if (typeof window === "undefined") {
    return "";
  }

  return window.NodraDesk?.apiBase ?? "";
}

type ApiRequestOptions = RequestInit & {
  auth?: boolean;
};

async function apiRequest(
  path: string,
  options: ApiRequestOptions = {},
): Promise<Response> {
  if (typeof window === "undefined") {
    throw new Error("Browser API cannot be called during server rendering.");
  }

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

  return fetch(`${getApiBase()}${path}`, {
    ...requestOptions,
    headers,
  });
}

async function desktopService() {
  return import("../bindings/github.com/incurl/nodra-desk/internal/transport/desktop/service.js");
}

export async function listJobs(): Promise<Job[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetJobs(50, 0);
  }

  const response = await apiRequest("/api/v1/jobs");

  if (!response.ok) {
    throw new Error("Could not load jobs");
  }

  return response.json();
}

export async function createJob(name: string): Promise<Job> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.CreateJob(name, {});
  }

  const response = await apiRequest("/api/v1/jobs", {
    method: "POST",
    auth: false,
    body: JSON.stringify({
      name,
      input: {},
    }),
  });

  if (!response.ok) {
    throw new Error("Could not create job");
  }

  return response.json();
}

export async function cancelJob(id: number): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.CancelJob(id);
  }

  const response = await apiRequest(`/api/v1/jobs/${id}/cancel`, {
    method: "POST",
  });

  if (!response.ok) {
    throw new Error("Could not cancel job");
  }
}

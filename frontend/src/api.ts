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

export type DocTypeInfo = {
  definition: {
    name: string;
    module: string;
    is_child?: boolean;
    is_virtual?: boolean;
    fields?: { fieldname: string; label: string; fieldtype: string; options?: string | string[] }[];
    workflow?: { state_field: string; transitions: { id: string; from: string; action: string; to: string }[] };
  };
};

export type RolePermission = {
  role: string; doctype: string; read: boolean; create: boolean; write: boolean; delete: boolean; submit: boolean; cancel: boolean;
};

export type WorkflowPermission = { role: string; doctype: string; transition: string };

function sessionToken(): string {
  return sessionStorage.getItem("session_token") ?? "";
}

async function adminJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await apiRequest(path, init);
  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    throw new Error(body.error ?? "Permission request failed");
  }
  if (response.status === 204) return undefined as T;
  return response.json();
}

export async function listPublishedDocTypes(): Promise<DocTypeInfo[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetPublishedDocTypes(sessionToken()) as Promise<DocTypeInfo[]>;
  }
  return adminJSON<DocTypeInfo[]>("/api/v1/meta/doctypes");
}

export async function getRolePermissions(role: string): Promise<RolePermission[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetRolePermissions(sessionToken(), role) as Promise<RolePermission[]>;
  }
  const result = await adminJSON<{ permissions: RolePermission[] }>(`/api/v1/admin/permissions/roles/${encodeURIComponent(role)}`);
  return result.permissions ?? [];
}

export async function saveRolePermissions(role: string, permissions: RolePermission[]): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.SaveRolePermissions(sessionToken(), role, permissions);
    return;
  }
  await adminJSON<void>(`/api/v1/admin/permissions/roles/${encodeURIComponent(role)}`, {
    method: "PUT", body: JSON.stringify({ permissions }),
  });
}

export async function getWorkflowPermissions(doctype: string): Promise<WorkflowPermission[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetWorkflowPermissions(sessionToken(), doctype) as Promise<WorkflowPermission[]>;
  }
  const result = await adminJSON<{ permissions: WorkflowPermission[] }>(`/api/v1/admin/permissions/workflows/${encodeURIComponent(doctype)}`);
  return result.permissions ?? [];
}

export async function saveWorkflowPermissions(doctype: string, permissions: WorkflowPermission[]): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.SaveWorkflowPermissions(sessionToken(), doctype, permissions);
    return;
  }
  await adminJSON<void>(`/api/v1/admin/permissions/workflows/${encodeURIComponent(doctype)}`, {
    method: "PUT", body: JSON.stringify({ permissions }),
  });
}

export async function listPermissionRoles(): Promise<string[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetPermissionRoles(sessionToken()) as Promise<string[]>;
  }
  const result = await adminJSON<{ roles: string[] }>("/api/v1/admin/permissions/roles");
  return result.roles ?? [];
}

export async function transitionDocument(doctype: string, name: string, action: string): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.Transition(sessionToken(), doctype, name, action);
    return;
  }
  const response = await apiRequest(
    `/api/v1/documents/${encodeURIComponent(doctype)}/${encodeURIComponent(name)}/transitions/${encodeURIComponent(action)}`,
    { method: "POST" },
  );
  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    throw new Error(body.error ?? "Could not apply workflow transition");
  }
}


export type ReportOperator =
  | "eq" | "ne" | "gt" | "gte" | "lt" | "lte"
  | "contains" | "starts_with" | "ends_with"
  | "in" | "not_in" | "is_null" | "not_null" | "between";

export type ReportFilter = {
  field?: string;
  operator?: ReportOperator;
  value?: unknown;
  values?: unknown[];
  and?: ReportFilter[];
  or?: ReportFilter[];
};
export type ReportSort = { field: string; desc?: boolean };
export type ReportAggregate = { field: string; function: string; alias?: string };
export type ReportQuery = {
  fields?: string[];
  filters?: ReportFilter[];
  group_by?: string[];
  aggregates?: ReportAggregate[];
  sort?: ReportSort[];
  limit?: number;
  offset?: number;
};
export type ReportDefinition = {
  name: string;
  title: string;
  doctype: string;
  query: ReportQuery;
  shared: boolean;
  owner?: string;
  created_at?: string;
  updated_at?: string;
};
export type ReportResult = {
  rows: Record<string, unknown>[];
  total: number;
  limit: number;
  offset: number;
};

export async function listSavedReports(): Promise<ReportDefinition[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.ListReports(sessionToken()) as Promise<ReportDefinition[]>;
  }
  const result = await adminJSON<{ items: ReportDefinition[] }>("/api/v1/reports");
  return result.items ?? [];
}

export async function saveSavedReport(definition: ReportDefinition, create = false): Promise<ReportDefinition> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.SaveReport(sessionToken(), definition as unknown as Parameters<typeof service.SaveReport>[1]) as Promise<ReportDefinition>;
  }
  return adminJSON<ReportDefinition>(
    create ? "/api/v1/reports" : `/api/v1/reports/${encodeURIComponent(definition.name)}`,
    { method: create ? "POST" : "PUT", body: JSON.stringify(definition) },
  );
}

export async function deleteSavedReport(name: string): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.DeleteReport(sessionToken(), name);
    return;
  }
  await adminJSON<void>(`/api/v1/reports/${encodeURIComponent(name)}`, { method: "DELETE" });
}

export async function runReportQuery(doctype: string, query: ReportQuery): Promise<ReportResult> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.RunQuery(sessionToken(), doctype, query as unknown as Parameters<typeof service.RunQuery>[2]) as Promise<ReportResult>;
  }
  return adminJSON<ReportResult>(`/api/v1/reports/${encodeURIComponent(doctype)}/run`, {
    method: "POST",
    body: JSON.stringify(query),
  });
}

export type ReportCSVExport = { csv: string; truncated: boolean };

export async function exportReportCSV(doctype: string, query: ReportQuery): Promise<ReportCSVExport> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.ExportReportCSV(sessionToken(), doctype, query as unknown as Parameters<typeof service.ExportReportCSV>[2]) as Promise<ReportCSVExport>;
  }
  const response = await apiRequest(`/api/v1/reports/${encodeURIComponent(doctype)}/export`, {
    method: "POST",
    body: JSON.stringify(query),
  });
  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    throw new Error(body.error ?? "Could not export report");
  }
  return {
    csv: await response.text(),
    truncated: response.headers.get("X-Export-Truncated") === "true",
  };
}

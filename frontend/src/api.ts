export type Job = {
  id: number;
  name: string;
  status: string;
  input: Record<string, unknown>;
  created_at: string;
};

export type DocTypeFieldDefinition = {
  field_id?: string;
  fieldname: string;
  label: string;
  fieldtype: string;
  options?: unknown;
  reqd?: boolean;
  read_only?: boolean;
  precision?: number | null;
  default?: unknown;
  in_list_view?: boolean;
  in_standard_filter?: boolean;
};

export type DocTypeDefinition = {
  name: string;
  module: string;
  description?: string;
  is_child?: boolean;
  is_single?: boolean;
  is_virtual?: boolean;
  is_submittable?: boolean;
  fields: DocTypeFieldDefinition[];
};

export type VersionedDocType = {
  definition: DocTypeDefinition;
  version: number;
  checksum: string;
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

async function readJSON<T>(response: Response, message: string): Promise<T> {
  if (!response.ok) {
    const body = await response.json().catch(() => null) as { error?: string } | null;
    throw new Error(body?.error || message);
  }
  return response.json() as Promise<T>;
}

export async function listDocTypes(): Promise<VersionedDocType[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetDocTypes();
  }

  return readJSON(
    await apiRequest("/api/v1/meta/doctypes"),
    "Could not load DocTypes",
  );
}

export async function getDocType(name: string): Promise<VersionedDocType> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetDocType(name);
  }

  return readJSON(
    await apiRequest(`/api/v1/meta/doctypes/${encodeURIComponent(name)}`),
    `Could not load ${name} metadata`,
  );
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


export type LinkOption = {
  value: string;
  label: string;
  description?: string;
};

export async function searchLinkOptions(doctype: string, query: string, limit = 20): Promise<LinkOption[]> {
  if (isDesktop()) {
    const token = sessionStorage.getItem("session_token") ?? "";
    const service = await desktopService();
    return service.SearchLinkOptions(token, doctype, query, limit);
  }
  const params = new URLSearchParams({ q: query, limit: String(limit) });
  return readJSON(
    await apiRequest(`/api/v1/links/${encodeURIComponent(doctype)}?${params.toString()}`),
    "Could not search linked records",
  );
}


export type DocumentRecord = {
  name: string;
  doctype: string;
  owner: string;
  values: Record<string, unknown>;
  docstatus: number;
  created_at?: string;
  updated_at?: string;
  revision?: number;
};

function sessionToken(): string {
  return typeof window === "undefined" ? "" : sessionStorage.getItem("session_token") ?? "";
}

async function readVoid(response: Response, message: string): Promise<void> {
  if (response.ok) return;
  const body = await response.json().catch(() => null) as { error?: string } | null;
  throw new Error(body?.error || message);
}

export async function getDocument(doctype: string, name: string): Promise<DocumentRecord> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetDocument(sessionToken(), doctype, name) as Promise<DocumentRecord>;
  }
  return readJSON(
    await apiRequest(`/api/v1/documents/${encodeURIComponent(doctype)}/${encodeURIComponent(name)}`),
    "Could not load document",
  );
}

export async function createDocument(
  doctype: string,
  name: string,
  values: Record<string, unknown>,
): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.CreateDocument(sessionToken(), doctype, name, values);
    return;
  }
  await readVoid(await apiRequest(`/api/v1/documents/${encodeURIComponent(doctype)}`, {
    method: "POST",
    body: JSON.stringify({ name, values }),
  }), "Could not create document");
}

export async function updateDocument(
  doctype: string,
  name: string,
  values: Record<string, unknown>,
): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.UpdateDocument(sessionToken(), doctype, name, values);
    return;
  }
  await readVoid(await apiRequest(
    `/api/v1/documents/${encodeURIComponent(doctype)}/${encodeURIComponent(name)}`,
    { method: "PUT", body: JSON.stringify({ values }) },
  ), "Could not save document");
}

export async function deleteDocument(doctype: string, name: string): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.DeleteDocument(sessionToken(), doctype, name);
    return;
  }
  await readVoid(await apiRequest(
    `/api/v1/documents/${encodeURIComponent(doctype)}/${encodeURIComponent(name)}`,
    { method: "DELETE" },
  ), "Could not delete document");
}

export async function submitDocument(doctype: string, name: string): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.SubmitDocument(sessionToken(), doctype, name);
    return;
  }
  await readVoid(await apiRequest(
    `/api/v1/documents/${encodeURIComponent(doctype)}/${encodeURIComponent(name)}/submit`,
    { method: "POST" },
  ), "Could not submit document");
}

export async function cancelDocument(doctype: string, name: string): Promise<void> {
  if (isDesktop()) {
    const service = await desktopService();
    await service.CancelDocument(sessionToken(), doctype, name);
    return;
  }
  await readVoid(await apiRequest(
    `/api/v1/documents/${encodeURIComponent(doctype)}/${encodeURIComponent(name)}/cancel`,
    { method: "POST" },
  ), "Could not cancel document");
}


export type DocumentListResult = {
  items: DocumentRecord[];
  total: number;
  limit: number;
  offset: number;
};

export type DocumentListOptions = {
  search?: string;
  filters?: Record<string, string>;
  sortBy?: string;
  sortOrder?: "asc" | "desc";
  limit?: number;
  offset?: number;
};

export async function listDocuments(
  doctype: string,
  options: DocumentListOptions = {},
): Promise<DocumentListResult> {
  const limit = options.limit ?? 20;
  const offset = options.offset ?? 0;
  const filters = options.filters ?? {};
  const sortBy = options.sortBy ?? "name";
  const sortOrder = options.sortOrder ?? "asc";

  if (isDesktop()) {
    const service = await desktopService();
    return service.ListDocuments(
      sessionToken(), doctype, options.search ?? "", filters,
      sortBy, sortOrder, limit, offset,
    ) as Promise<DocumentListResult>;
  }

  const params = new URLSearchParams({
    q: options.search ?? "",
    filters: JSON.stringify(filters),
    sort_by: sortBy,
    sort_order: sortOrder,
    limit: String(limit),
    offset: String(offset),
  });
  return readJSON(
    await apiRequest(`/api/v1/documents/${encodeURIComponent(doctype)}?${params.toString()}`),
    "Could not load documents",
  );
}

import { apiRequest, desktopService, isDesktop, readJSON, readVoid, sessionToken } from "./client";
import type { DocumentListOptions, DocumentListResult, DocumentRecord } from "./types";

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
): Promise<string> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.CreateDocument(sessionToken(), doctype, name, values) as unknown as Promise<string>;
  }

  const result = await readJSON<{ doctype: string; name: string }>(
    await apiRequest(`/api/v1/documents/${encodeURIComponent(doctype)}`, {
      method: "POST",
      body: JSON.stringify({ name, values }),
    }),
    "Could not create document",
  );
  return result.name;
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

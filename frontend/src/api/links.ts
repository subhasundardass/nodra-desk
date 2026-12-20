import { apiRequest, desktopService, isDesktop, readJSON, sessionToken } from "./client";
import type { LinkOption } from "./types";

export async function searchLinkOptions(
  doctype: string,
  query: string,
  limit = 20,
): Promise<LinkOption[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.SearchLinkOptions(sessionToken(), doctype, query, limit);
  }

  const params = new URLSearchParams({ q: query, limit: String(limit) });
  return readJSON(
    await apiRequest(`/api/v1/links/${encodeURIComponent(doctype)}?${params.toString()}`),
    "Could not search linked records",
  );
}

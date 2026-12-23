import { apiRequest, desktopService, platformRequest, readJSON, sessionToken } from "./client";
import type { LinkOption } from "./types";

export function searchLinkOptions(
  doctype: string,
  query: string,
  limit = 20,
): Promise<LinkOption[]> {
  return platformRequest(
    async () => (await desktopService()).SearchLinkOptions(sessionToken(), doctype, query, limit),
    async () => {
      const params = new URLSearchParams({ q: query, limit: String(limit) });
      return readJSON<LinkOption[]>(
        await apiRequest(`/api/v1/links/${encodeURIComponent(doctype)}?${params.toString()}`),
        "Could not search linked records",
      );
    },
  );
}

import { nodra } from "./nodra";
import type { LinkOption } from "./types";

export function searchLinkOptions(
  doctype: string,
  query: string,
  limit = 20,
): Promise<LinkOption[]> {
  return nodra.call<LinkOption[]>("Link", "search_options", { doctype, query, limit });
}

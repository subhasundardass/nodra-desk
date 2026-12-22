import { apiRequest, desktopService, isDesktop, readJSON, sessionToken } from "./client";
import type { DocumentListOptions, DocumentListResult } from "./types";

export type MethodArguments = Record<string, unknown> & {
  document?: string;
};

export interface NodraClient {
  call<T = unknown>(
    resource: string,
    method: string,
    args?: MethodArguments,
  ): Promise<T>;
  list(
    resource: string,
    options?: DocumentListOptions,
  ): Promise<DocumentListResult>;
}

function assertMethodPart(value: string, label: string): string {
  const normalized = value.trim();
  if (!normalized) throw new Error(`${label} is required`);
  return normalized;
}

export function createNodraClient(): NodraClient {
  return {
    async call<T>(resource, method, args = {}) {
      const resourceName = assertMethodPart(resource, "Resource");
      const methodName = assertMethodPart(method, "Method");
      const { document, ...values } = args;
      const request = {
        method: `${resourceName}.${methodName}`,
        document: typeof document === "string" ? document : "",
        values,
      };

      if (isDesktop()) {
        const service = await desktopService();
        return service.Call(sessionToken(), request) as Promise<T>;
      }

      const response = await readJSON<{ result: T }>(
        await apiRequest(
          `/api/v1/methods/${encodeURIComponent(request.method)}`,
          {
            method: "POST",
            body: JSON.stringify({
              document: request.document,
              values: request.values,
            }),
          },
        ),
        `Could not call ${request.method}`,
      );
      return response.result;
    },

    async list(resource, options = {}) {
      const doctype = assertMethodPart(resource, "Resource");
      const limit = options.limit ?? 20;
      const offset = options.offset ?? 0;
      const filters = options.filters ?? {};
      const sortBy = options.sortBy ?? "name";
      const sortOrder = options.sortOrder ?? "asc";

      if (isDesktop()) {
        const service = await desktopService();
        return service.ListDocuments(
          sessionToken(),
          doctype,
          options.search ?? "",
          filters,
          sortBy,
          sortOrder,
          limit,
          offset,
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
      return readJSON<DocumentListResult>(
        await apiRequest(
          `/api/v1/documents/${encodeURIComponent(doctype)}?${params.toString()}`,
        ),
        "Could not load documents",
      );
    },
  };
}

export const nodra = createNodraClient();

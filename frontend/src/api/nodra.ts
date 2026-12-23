import { apiRequest, desktopService, platformRequest, readJSON, sessionToken } from "./client";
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

async function listDocuments(
  resource: string,
  options: DocumentListOptions = {},
): Promise<DocumentListResult> {
  const doctype = assertMethodPart(resource, "Resource");
  const limit = options.limit ?? 20;
  const offset = options.offset ?? 0;
  const filters = options.filters ?? {};
  const sortBy = options.sortBy ?? "name";
  const sortOrder = options.sortOrder ?? "asc";

  return platformRequest(
    async () => {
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
    },
    async () => {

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
  );
}

export function createNodraClient(): NodraClient {
  return {
    async call<T>(resource, method, args = {}) {
      const resourceName = assertMethodPart(resource, "Resource");
      const methodName = assertMethodPart(method, "Method");

      // Listing is a runtime operation rather than a registered resource method.
      if (methodName === "get_list") {
        return listDocuments(resourceName, args as DocumentListOptions) as Promise<T>;
      }

      const { document, ...values } = args;
      const request = {
        resource: resourceName,
        method: `${resourceName}.${methodName}`,
        document: typeof document === "string" ? document : "",
        values,
      };

      return platformRequest(
        async () => {
          const service = await desktopService();
          return service.Call(sessionToken(), request) as Promise<T>;
        },
        async () => {


          return response.result;
        },
      );{ apiRequest, desktopService, platformRequest, readJSON, sessionToken } from "./client";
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

async function listDocuments(
  resource: string,
  options: DocumentListOptions = {},
): Promise<DocumentListResult> {
  const doctype = assertMethodPart(resource, "Resource");
  const limit = options.limit ?? 20;
  const offset = options.offset ?? 0;
  const filters = options.filters ?? {};
  const sortBy = options.sortBy ?? "name";
  const sortOrder = options.sortOrder ?? "asc";

  return platformRequest(
    async () => {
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
    },
    async () => {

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
  );
}

export function createNodraClient(): NodraClient {
  return {
    async call<T>(resource, method, args = {}) {
      const resourceName = assertMethodPart(resource, "Resource");
      const methodName = assertMethodPart(method, "Method");

      // Listing is a runtime operation rather than a registered resource method.
      if (methodName === "get_list") {
        return listDocuments(resourceName, args as DocumentListOptions) as Promise<T>;
      }

      const { document, ...values } = args;
      const request = {
        resource: resourceName,
        method: `${resourceName}.${methodName}`,
        document: typeof document === "string" ? document : "",
        values,
      };

      return platformRequest(
        async () => {
          const service = await desktopService();
          return service.Call(sessionToken(), request) as Promise<T>;
        },
        async () => {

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

    },

    list: listDocuments,
  };
}

export const nodra = createNodraClient();

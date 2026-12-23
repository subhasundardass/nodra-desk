import { apiRequest, desktopService, platformRequest, readJSON, sessionToken } from "./client";
import type { DocumentListOptions, DocumentListResult } from "./types";

export type MethodArguments = Record<string, unknown> & {
  document?: string;
};

export interface NodraClient {
  call<T = unknown>(resource: string, method: string, args?: MethodArguments): Promise<T>;
  list(resource: string, options?: DocumentListOptions): Promise<DocumentListResult>;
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
    async call<T>(resource: string, method: string, args: MethodArguments = {}) {
      const resourceName = assertMethodPart(resource, "Resource");
      const methodName = assertMethodPart(method, "Method");

      // Listing is a runtime operation rather than a registered resource method.
      if (methodName === "get_list") {
        return listDocuments(resourceName, args as DocumentListOptions) as Promise<T>;
      }

      const values: Record<string, unknown> = { ...args };
      const document = values.document;
      delete values.document;
      const qualifiedMethod = `${resourceName}.${methodName}`;
      const documentName = typeof document === "string" ? document : "";

      return platformRequest(
        async () => {
          const service = await desktopService();
          return service.Call(sessionToken(), {
            Resource: resourceName,
            Method: qualifiedMethod,
            Role: "",
            Roles: [],
            ActorID: 0,
            Document: documentName,
            Values: values,
          }) as Promise<T>;
        },
        async () => {
          const response = await readJSON<{ result: T }>(
            await apiRequest(
              `/api/v1/methods/${encodeURIComponent(qualifiedMethod)}`,
              {
                method: "POST",
                body: JSON.stringify({
                  document: documentName,
                  values,
                }),
              },
            ),
            `Could not call ${qualifiedMethod}`,
          );
          return response.result;
        },
      );
    },

    list: listDocuments,
  };
}

export const nodra = createNodraClient();

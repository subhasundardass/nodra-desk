import { apiRequest, desktopService, platformRequest, readJSON, sessionToken } from "./client";
import type { DocTypeCatalogEntry, DocTypeDefinition, VersionedDocType } from "./types";

export function listDocTypes(): Promise<VersionedDocType[]> {
  return platformRequest(
    async () => (await desktopService()).GetDocTypes(sessionToken()),
    async () => readJSON<VersionedDocType[]>(
      await apiRequest("/api/v1/meta/doctypes"), "Could not load DocTypes",
    ),
  );
}

export function listDocTypeCatalog(): Promise<DocTypeCatalogEntry[]> {
  return platformRequest(
    async () => (await desktopService()).GetDocTypeCatalog(sessionToken()),
    async () => readJSON<DocTypeCatalogEntry[]>(
      await apiRequest("/api/v1/meta/doctypes/catalog"), "Could not load the DocType catalog",
    ),
  );
}

export function publishDocType(definition: DocTypeDefinition): Promise<VersionedDocType> {
  return platformRequest(
    async () => (await desktopService()).PublishDocType(sessionToken(), definition),
    async () => readJSON<VersionedDocType>(
      await apiRequest("/api/v1/meta/doctypes/publish", {
        method: "POST", body: JSON.stringify(definition),
      }),
      "Could not publish DocType",
    ),
  );
}

export function getDocType(name: string): Promise<VersionedDocType> {
  return platformRequest(
    async () => (await desktopService()).GetDocType(sessionToken(), name),
    async () => readJSON<VersionedDocType>(
      await apiRequest(`/api/v1/meta/doctypes/${encodeURIComponent(name)}`),
      `Could not load ${name} metadata`,
    ),
  );
}

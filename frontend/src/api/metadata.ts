import { apiRequest, desktopService, isDesktop, readJSON, sessionToken } from "./client";
import type { DocTypeCatalogEntry, DocTypeDefinition, VersionedDocType } from "./types";

export async function listDocTypes(): Promise<VersionedDocType[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetDocTypes(sessionToken());
  }
  return readJSON(await apiRequest("/api/v1/meta/doctypes"), "Could not load DocTypes");
}

export async function listDocTypeCatalog(): Promise<DocTypeCatalogEntry[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetDocTypeCatalog(sessionToken());
  }
  return readJSON(
    await apiRequest("/api/v1/meta/doctypes/catalog"),
    "Could not load the DocType catalog",
  );
}

export async function publishDocType(definition: DocTypeDefinition): Promise<VersionedDocType> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.PublishDocType(sessionToken(), definition);
  }
  return readJSON(
    await apiRequest("/api/v1/meta/doctypes/publish", {
      method: "POST",
      body: JSON.stringify(definition),
    }),
    "Could not publish DocType",
  );
}

export async function getDocType(name: string): Promise<VersionedDocType> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetDocType(sessionToken(), name);
  }
  return readJSON(
    await apiRequest(`/api/v1/meta/doctypes/${encodeURIComponent(name)}`),
    `Could not load ${name} metadata`,
  );
}

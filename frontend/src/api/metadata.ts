import { apiRequest, desktopService, isDesktop, readJSON, sessionToken } from "./client";
import type { VersionedDocType } from "./types";

export async function listDocTypes(): Promise<VersionedDocType[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetDocTypes(sessionToken());
  }

  return readJSON(
    await apiRequest("/api/v1/meta/doctypes"),
    "Could not load DocTypes",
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

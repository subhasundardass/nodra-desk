import { apiRequest, desktopService, isDesktop, readJSON } from "./client";
import type { VersionedDocType } from "./types";

export async function listDocTypes(): Promise<VersionedDocType[]> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetDocTypes();
  }

  return readJSON(
    await apiRequest("/api/v1/meta/doctypes"),
    "Could not load DocTypes",
  );
}

export async function getDocType(name: string): Promise<VersionedDocType> {
  if (isDesktop()) {
    const service = await desktopService();
    return service.GetDocType(name);
  }

  return readJSON(
    await apiRequest(`/api/v1/meta/doctypes/${encodeURIComponent(name)}`),
    `Could not load ${name} metadata`,
  );
}

import { apiRequest, desktopService, readJSON } from "./client";
import type { VersionedDocType } from "./types";

export async function listDocTypes(): Promise<VersionedDocType[]> {
  if (typeof window !== "undefined" && (
    window.location.protocol === "wails:" ||
    window.location.hostname === "wails.localhost" ||
    window.location.hostname.endsWith(".wails.localhost")
  )) {
    const service = await desktopService();
    return service.GetDocTypes();
  }

  return readJSON(
    await apiRequest("/api/v1/meta/doctypes"),
    "Could not load DocTypes",
  );
}

export async function getDocType(name: string): Promise<VersionedDocType> {
  if (typeof window !== "undefined" && (
    window.location.protocol === "wails:" ||
    window.location.hostname === "wails.localhost" ||
    window.location.hostname.endsWith(".wails.localhost")
  )) {
    const service = await desktopService();
    return service.GetDocType(name);
  }

  return readJSON(
    await apiRequest(`/api/v1/meta/doctypes/${encodeURIComponent(name)}`),
    `Could not load ${name} metadata`,
  );
}

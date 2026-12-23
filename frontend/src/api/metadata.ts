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

export type DocTypeValidationResult = {
  valid: boolean;
  definition: DocTypeDefinition;
};

export type MigrationOperation = {
  kind: string;
  fieldname?: string;
  storage_type?: string;
  target?: string;
  reason?: string;
};

export type DocTypeMigrationPlan = {
  doctype: string;
  from_version: number;
  to_version: number;
  checksum: string;
  breaking: boolean;
  executable: boolean;
  operations: MigrationOperation[];
};

export function validateDocType(definition: DocTypeDefinition): Promise<DocTypeValidationResult> {
  return platformRequest(
    async () => (await desktopService()).ValidateDocType(sessionToken(), definition),
    async () => readJSON<DocTypeValidationResult>(
      await apiRequest("/api/v1/meta/doctypes/validate", {
        method: "POST", body: JSON.stringify(definition),
      }),
      "Could not validate DocType",
    ),
  );
}

export function planDocTypeMigration(name: string, definition: DocTypeDefinition): Promise<DocTypeMigrationPlan> {
  return platformRequest(
    async () => (await desktopService()).PlanDocTypeMigration(sessionToken(), name, definition),
    async () => readJSON<DocTypeMigrationPlan>(
      await apiRequest(`/api/v1/meta/doctypes/${encodeURIComponent(name)}/migration-plan`, {
        method: "POST", body: JSON.stringify(definition),
      }),
      "Could not plan DocType migration",
    ),
  );
}

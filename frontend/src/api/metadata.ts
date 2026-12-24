import { nodra } from "./nodra";
import type { DocTypeCatalogEntry, DocTypeDefinition, VersionedDocType } from "./types";

export function listDocTypes(): Promise<VersionedDocType[]> {
  return nodra.call<VersionedDocType[]>("Meta", "list");
}

export function listDocTypeCatalog(): Promise<DocTypeCatalogEntry[]> {
  return nodra.call<DocTypeCatalogEntry[]>("Meta", "list_catalog");
}

export function publishDocType(definition: DocTypeDefinition): Promise<VersionedDocType> {
  return nodra.call<VersionedDocType>("Meta", "publish", { definition });
}

export function getDocType(name: string): Promise<VersionedDocType> {
  return nodra.call<VersionedDocType>("Meta", "get", { name });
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
  return nodra.call<DocTypeValidationResult>("Meta", "validate", { definition });
}

export function planDocTypeMigration(name: string, definition: DocTypeDefinition): Promise<DocTypeMigrationPlan> {
  return nodra.call<DocTypeMigrationPlan>("Meta", "plan_migration", { name, definition });
}

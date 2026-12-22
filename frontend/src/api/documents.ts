import { nodra } from "./nodra";
import type { DocumentListOptions, DocumentListResult, DocumentRecord } from "./types";

export async function getDocument(doctype: string, name: string): Promise<DocumentRecord> {
  return nodra.call<DocumentRecord>(doctype, "get", { document: name });
}

export async function createDocument(
  doctype: string,
  name: string,
  values: Record<string, unknown>,
): Promise<string> {
  return nodra.call<string>(doctype, "create", { ...values, document: name });
}

export async function updateDocument(
  doctype: string,
  name: string,
  values: Record<string, unknown>,
): Promise<void> {
  await nodra.call(doctype, "update", { document: name, ...values });
}

export async function deleteDocument(doctype: string, name: string): Promise<void> {
  await nodra.call(doctype, "delete", { document: name });
}

export async function submitDocument(doctype: string, name: string): Promise<void> {
  await nodra.call(doctype, "submit", { document: name });
}

export async function cancelDocument(doctype: string, name: string): Promise<void> {
  await nodra.call(doctype, "cancel", { document: name });
}

export async function listDocuments(
  doctype: string,
  options: DocumentListOptions = {},
): Promise<DocumentListResult> {
  return nodra.list(doctype, options);
}

import { nodra } from "./nodra";

export type AuditEntry = {
  id: string;
  actor: string;
  action: string;
  resource: string;
  document: string;
  changes?: Record<string, unknown>;
  created_at: string;
};

export type AuditFilters = {
  actor: string;
  action: string;
  resource: string;
  document: string;
  from: string;
  to: string;
  limit: number;
  offset: number;
};

export type AuditListResult = {
  entries: AuditEntry[];
  total: number;
  limit: number;
  offset: number;
};

export function listAuditEntries(filters: AuditFilters): Promise<AuditListResult> {
  return nodra.call<AuditListResult>("Audit", "list", filters);
}

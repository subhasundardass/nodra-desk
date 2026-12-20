export type Job = {
  id: number;
  name: string;
  status: string;
  input: Record<string, unknown>;
  created_at: string;
};

export type DocTypeFieldDefinition = {
  field_id?: string;
  fieldname: string;
  label: string;
  fieldtype: string;
  options?: unknown;
  reqd?: boolean;
  read_only?: boolean;
  precision?: number | null;
  default?: unknown;
  in_list_view?: boolean;
  in_standard_filter?: boolean;
};

export type DocTypeDefinition = {
  name: string;
  module: string;
  description?: string;
  is_child?: boolean;
  is_single?: boolean;
  is_virtual?: boolean;
  is_submittable?: boolean;
  fields: DocTypeFieldDefinition[];
};

export type VersionedDocType = {
  definition: DocTypeDefinition;
  version: number;
  checksum: string;
};

export type LinkOption = {
  value: string;
  label: string;
  description?: string;
};

export type DocumentRecord = {
  name: string;
  doctype: string;
  owner: string;
  values: Record<string, unknown>;
  docstatus: number;
  created_at?: string;
  updated_at?: string;
  revision?: number;
};

export type DocumentListResult = {
  items: DocumentRecord[];
  total: number;
  limit: number;
  offset: number;
};

export type DocumentListOptions = {
  search?: string;
  filters?: Record<string, string>;
  sortBy?: string;
  sortOrder?: "asc" | "desc";
  limit?: number;
  offset?: number;
};

export type ApiErrorBody = {
  error?: string;
  code?: string;
  details?: unknown;
};


export type AuthUser = { id: number; email: string; roles: string[] };
export type LoginResponse = { token: string; expires_at: string; user: AuthUser };
export type CurrentSession = { user: AuthUser; expires_at: string };

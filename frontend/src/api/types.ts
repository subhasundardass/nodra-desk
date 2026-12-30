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
  unique?: boolean;
  options?: unknown;
  reqd?: boolean;
  read_only?: boolean;
  hidden?: boolean;
  depends_on?: string;
  depends_on_value?: string;
  precision?: number | null;
  default?: unknown;
  in_list_view?: boolean;
  in_standard_filter?: boolean;
};

export type DocTypePermissionDefinition = {
  role: string;
  read?: boolean;
  write?: boolean;
  create?: boolean;
  delete?: boolean;
  submit?: boolean;
  cancel?: boolean;
};

export type DocTypeWorkflowState = {
  state: string;
  doc_status: number;
  is_initial?: boolean;
  is_final?: boolean;
  color?: string;
};

export type DocTypeWorkflowTransition = {
  from: string;
  action: string;
  to: string;
  roles?: string[];
};

export type DocTypeWorkflowDefinition = {
  state_field: string;
  states: DocTypeWorkflowState[];
  transitions: DocTypeWorkflowTransition[];
};

export type DocTypeDefinition = {
  name: string;
  module: string;
  description?: string;
  naming_rule?: string;
  naming_series?: string;
  naming_field?: string;
  title_field?: string;
  search_fields?: string[];
  is_child?: boolean;
  is_single?: boolean;
  is_tree?: boolean;
  is_virtual?: boolean;
  is_submittable?: boolean;
  fields: DocTypeFieldDefinition[];
  permissions?: DocTypePermissionDefinition[];
  workflow?: DocTypeWorkflowDefinition | null;
};

export type VersionedDocType = {
  definition: DocTypeDefinition;
  version: number;
  checksum: string;
};

export type DocTypeCatalogEntry = {
  path: string;
  definition?: DocTypeDefinition | null;
  status: "draft" | "published" | "invalid" | "update_available" | string;
  published_version?: number;
  error?: string;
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

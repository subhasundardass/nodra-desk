import type { LinkOption } from "../ui/link-field";

export type DocFieldType =
  | "Data" | "SmallText" | "Text" | "Link" | "Date" | "Select" | "Table"
  | "Int" | "Float" | "Currency" | "Check" | "Datetime" | "JSON" | "Unsupported";

export interface DocField {
  fieldname: string;
  label: string;
  fieldtype: DocFieldType;
  options?: string | string[] | LinkOption[];
  required?: boolean;
  readOnly?: boolean;
  disabled?: boolean;
  placeholder?: string;
  description?: string;
  maxLength?: number;
  precision?: number;
  currencySymbol?: string;
  rows?: number;
  unsupportedType?: string;
}

export interface DocTypeFieldDefinition {
  field_id?: string;
  fieldname: string;
  label: string;
  fieldtype: string;
  options?: unknown;
  reqd?: boolean;
  read_only?: boolean;
  precision?: number | null;
  default?: unknown;
}

export interface FieldInputProps {
  field: DocField;
  value: unknown;
  onChange: (value: unknown) => void;
  disabled?: boolean;
  readOnly?: boolean;
  error?: string;
  linkOptions?: LinkOption[];
  linkSearch?: (doctype: string, query: string, limit: number) => Promise<LinkOption[]>;
}

export interface TableColumn {
  key: string;
  label: string;
  type?: "text" | "number";
  width?: number;
  step?: string;
}

export interface FieldRendererProps extends FieldInputProps {
  tableColumns?: TableColumn[];
}

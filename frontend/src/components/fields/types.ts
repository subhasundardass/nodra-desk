import type { LinkOption } from "../ui/link-field";

export type { DocTypeFieldDefinition } from "../../api/types";

export type DocFieldType =
  | "Data" | "SmallText" | "Text" | "Link" | "DynamicLink" | "Date" | "Select" | "Table"
  | "Int" | "Float" | "Currency" | "Check" | "Datetime" | "JSON" | "Unsupported";

export interface DocField {
  fieldname: string;
  label: string;
  fieldtype: DocFieldType;
  options?: string | string[] | LinkOption[];
  required?: boolean;
  readOnly?: boolean;
  hidden?: boolean;
  dependsOn?: string;
  dependsOnValue?: string;
  disabled?: boolean;
  placeholder?: string;
  description?: string;
  maxLength?: number;
  precision?: number;
  currencySymbol?: string;
  rows?: number;
  unsupportedType?: string;
}

export interface FieldInputProps {
  field: DocField;
  value: unknown;
  onChange: (value: unknown) => void;
  disabled?: boolean;
  readOnly?: boolean;
  error?: string;
  linkOptions?: LinkOption[];
  linkTarget?: string;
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
  rowErrors?: Record<string, string>;
}

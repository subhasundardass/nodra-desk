import type { FieldInputProps } from "./types";

export function isFieldDisabled(props: FieldInputProps): boolean {
  return Boolean(
    props.disabled ||
    props.field.disabled ||
    props.readOnly ||
    props.field.readOnly,
  );
}

export function fieldValueToString(value: unknown): string {
  return value == null ? "" : String(value);
}

export function parseSelectOptions(value?: string | string[]): string[] {
  if (Array.isArray(value)) return value;
  if (typeof value !== "string") return [];
  return value.split(/\r?\n/).map((item) => item.trim()).filter(Boolean);
}

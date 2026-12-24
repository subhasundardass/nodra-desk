import { fieldValueToString, isFieldDisabled } from "../utils";
import type { FieldInputProps } from "../types";

export function TextField(props: FieldInputProps) {
  return (
    <textarea
      className="erp-textarea"
      rows={props.field.rows ?? 4}
      maxLength={props.field.maxLength}
      placeholder={props.field.placeholder}
      disabled={isFieldDisabled(props)}
      readOnly={props.readOnly || props.field.readOnly}
      aria-invalid={Boolean(props.error)}
      value={fieldValueToString(props.value)}
      onChange={(event) => props.onChange(event.target.value)}
    />
  );
}

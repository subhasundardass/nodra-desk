import { Input } from "../../ui/input";
import { fieldValueToString, isFieldDisabled } from "../utils";
import type { FieldInputProps } from "../types";

export function DataField(props: FieldInputProps) {
  return (
    <Input
      value={fieldValueToString(props.value)}
      placeholder={props.field.placeholder}
      maxLength={props.field.maxLength ?? 140}
      disabled={isFieldDisabled(props)}
      aria-invalid={Boolean(props.error)}
      onChange={(event) => props.onChange(event.target.value)}
    />
  );
}

import { Input } from "../../ui/input";
import { fieldValueToString, isFieldDisabled } from "../utils";
import type { FieldInputProps } from "../types";

export function IntField(props: FieldInputProps) {
  return (
    <Input
      type="number"
      step="1"
      inputMode="numeric"
      value={fieldValueToString(props.value)}
      disabled={isFieldDisabled(props)}
      aria-invalid={Boolean(props.error)}
      onChange={(event) => props.onChange(event.target.value)}
    />
  );
}

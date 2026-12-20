import { isFieldDisabled } from "../utils";
import type { FieldInputProps } from "../types";

export function CheckField(props: FieldInputProps) {
  const checked = props.value === true || props.value === 1 || props.value === "1";
  return (
    <label className="erp-check-control">
      <input
        type="checkbox"
        checked={checked}
        disabled={isFieldDisabled(props)}
        aria-invalid={Boolean(props.error)}
        onChange={(event) => props.onChange(event.target.checked)}
      />
      <span>{checked ? "Enabled" : "Disabled"}</span>
    </label>
  );
}

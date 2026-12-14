import { fieldValueToString, isFieldDisabled } from "../utils";
import type { FieldInputProps } from "../types";

export function JsonField(props: FieldInputProps) {
  const value = typeof props.value === "string"
    ? props.value
    : props.value == null
      ? ""
      : JSON.stringify(props.value, null, 2);
  let invalid = false;
  if (value.trim()) {
    try { JSON.parse(value); } catch { invalid = true; }
  }

  return (
    <div className="grid min-w-0 gap-1">
      <textarea
        className="erp-textarea erp-json-textarea"
        rows={props.field.rows ?? 5}
        spellCheck={false}
        value={value}
        placeholder={props.field.placeholder}
        disabled={isFieldDisabled(props)}
        aria-invalid={Boolean(props.error) || invalid}
        onChange={(event) => props.onChange(event.target.value)}
      />
      {invalid ? <span className="text-[11px] text-[#a4262c]" role="status">Invalid JSON</span> : null}
    </div>
  );
}

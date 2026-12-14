import { isFieldDisabled, fieldValueToString, parseSelectOptions } from "../utils";
import type { FieldInputProps } from "../types";

export function SelectField(props: FieldInputProps) {
  return (
    <select
      className="erp-native-control"
      value={fieldValueToString(props.value)}
      disabled={isFieldDisabled(props)}
      aria-invalid={Boolean(props.error)}
      onChange={(event) => props.onChange(event.target.value)}
    >
      <option value="">Select...</option>
      {parseSelectOptions(props.field.options as string | string[] | undefined).map((item) => (
        <option key={item} value={item}>{item}</option>
      ))}
    </select>
  );
}

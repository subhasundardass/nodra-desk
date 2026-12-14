import { LinkField as LinkControl, type LinkOption } from "../../ui/link-field";
import { fieldValueToString, isFieldDisabled } from "../utils";
import type { FieldInputProps } from "../types";

export function LinkField(props: FieldInputProps) {
  const options = props.linkOptions ??
    (Array.isArray(props.field.options) ? props.field.options as LinkOption[] : []);

  return (
    <LinkControl
      options={options}
      value={fieldValueToString(props.value)}
      onChange={props.onChange}
      placeholder={props.field.placeholder ?? "Search or select..."}
      disabled={isFieldDisabled(props)}
      loadOptions={props.linkSearch && typeof props.field.options === "string"
        ? (query, limit) => props.linkSearch!(props.field.options as string, query, limit)
        : undefined}
    />
  );
}

import { useCallback } from "react";

import { LinkField as LinkControl, type LinkOption } from "../../ui/link-field";
import { fieldValueToString, isFieldDisabled } from "../utils";
import type { FieldInputProps } from "../types";

export function LinkField(props: FieldInputProps) {
  const options = props.linkOptions ??
    (Array.isArray(props.field.options) ? props.field.options as LinkOption[] : []);
  const targetDocType = props.field.fieldtype === "DynamicLink"
    ? props.linkTarget?.trim() ?? ""
    : typeof props.field.options === "string" ? props.field.options : "";
  const loadOptions = useCallback(
    (query: string, limit: number) =>
      props.linkSearch && targetDocType
        ? props.linkSearch(targetDocType, query, limit)
        : Promise.resolve([]),
    [props.linkSearch, targetDocType],
  );

  return (
    <LinkControl
      options={options}
      value={fieldValueToString(props.value)}
      onChange={props.onChange}
      placeholder={props.field.placeholder ?? (props.field.fieldtype === "DynamicLink" && !targetDocType ? "Select a type first..." : "Search or select...")}
      disabled={isFieldDisabled(props) || (props.field.fieldtype === "DynamicLink" && !targetDocType)}
      invalid={Boolean(props.error)}
      loadOptions={props.linkSearch && targetDocType ? loadOptions : undefined}
    />
  );
}

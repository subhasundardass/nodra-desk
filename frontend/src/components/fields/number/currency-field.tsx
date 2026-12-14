import { Input } from "../../ui/input";
import { fieldValueToString, isFieldDisabled } from "../utils";
import type { FieldInputProps } from "../types";

export function CurrencyField(props: FieldInputProps) {
  const precision = props.field.precision ?? 2;
  return (
    <div className="erp-currency-control">
      <span>{props.field.currencySymbol ?? "₹"}</span>
      <Input
        type="number"
        step={String(10 ** -precision)}
        inputMode="decimal"
        value={fieldValueToString(props.value)}
        disabled={isFieldDisabled(props)}
        aria-invalid={Boolean(props.error)}
        onChange={(event) => props.onChange(event.target.value)}
      />
    </div>
  );
}

import { DataField } from "./data/data-field";
import { SmallTextField } from "./text/small-text-field";
import { TextField } from "./text/text-field";
import { LinkField } from "./link/link-field";
import { DateField } from "./date/date-field";
import { DatetimeField } from "./date/datetime-field";
import { SelectField } from "./select/select-field";
import { IntField } from "./number/int-field";
import { FloatField } from "./number/float-field";
import { CurrencyField } from "./number/currency-field";
import { CheckField } from "./check/check-field";
import { JsonField } from "./json/json-field";
import { TableField } from "./table/table-field";
import type { FieldRendererProps } from "./types";

export function FieldRenderer(props: FieldRendererProps) {
  switch (props.field.fieldtype) {
    case "Data": return <DataField {...props} />;
    case "SmallText": return <SmallTextField {...props} />;
    case "Text": return <TextField {...props} />;
    case "Link": return <LinkField {...props} />;
    case "DynamicLink": return <LinkField {...props} />;
    case "Date": return <DateField {...props} />;
    case "Datetime": return <DatetimeField {...props} />;
    case "Select": return <SelectField {...props} />;
    case "Int": return <IntField {...props} />;
    case "Float": return <FloatField {...props} />;
    case "Currency": return <CurrencyField {...props} />;
    case "Check": return <CheckField {...props} />;
    case "JSON": return <JsonField {...props} />;
    case "Table": return <TableField {...props} />;
    default:
      return (
        <div
          className="rounded border border-dashed border-amber-300 bg-amber-50 px-2 py-2 text-xs text-amber-800"
          role="status"
        >
          Unsupported field type: {props.field.unsupportedType ?? props.field.fieldtype}
        </div>
      );
  }
}

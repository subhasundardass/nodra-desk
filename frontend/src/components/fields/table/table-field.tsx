import { Plus, Trash2 } from "lucide-react";
import { Input } from "../../ui/input";
import { Button } from "../../ui/button";
import { fieldValueToString, isFieldDisabled } from "../utils";
import type { FieldRendererProps } from "../types";

export function TableField(props: FieldRendererProps) {
  const columns = props.tableColumns ?? [{ key: "value", label: "Value" }];
  const rows = Array.isArray(props.value) ? props.value as Record<string, unknown>[] : [];

  function updateRow(index: number, key: string, value: string) {
    props.onChange(rows.map((row, rowIndex) =>
      rowIndex === index ? { ...row, [key]: value } : row,
    ));
  }

  return (
    <div className="form-catalogue-table-wrap">
      <table className="form-catalogue-table">
        <thead>
          <tr>
            <th style={{ width: 42 }}>#</th>
            {columns.map((column) => (
              <th key={column.key} style={column.width ? { width: column.width } : undefined}>
                {column.label}
              </th>
            ))}
            <th style={{ width: 42 }} />
          </tr>
        </thead>
        <tbody>
          {rows.map((row, index) => (
            <tr key={String(row.__rowId ?? index)}>
              <td className="form-catalogue-row-number">{index + 1}</td>
              {columns.map((column) => (
                <td key={column.key}>
                  <Input
                    aria-label={column.label}
                    type={column.type === "number" ? "number" : "text"}
                    step={column.step}
                    value={fieldValueToString(row[column.key])}
                    disabled={isFieldDisabled(props)}
                    onChange={(event) => updateRow(index, column.key, event.target.value)}
                  />
                </td>
              ))}
              <td>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label="Remove row"
                  disabled={isFieldDisabled(props)}
                  onClick={() => props.onChange(rows.filter((_, rowIndex) => rowIndex !== index))}
                >
                  <Trash2 size={13} />
                </Button>
              </td>
            </tr>
          ))}
          {!rows.length ? (
            <tr>
              <td colSpan={columns.length + 2} className="p-3 text-center text-xs text-[#777]">
                No rows
              </td>
            </tr>
          ) : null}
        </tbody>
      </table>
      <div className="flex min-h-9 items-center justify-between px-2 text-[10px] text-[#777]">
        <span>{rows.length} rows</span>
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={isFieldDisabled(props)}
          onClick={() => props.onChange([
            ...rows,
            Object.fromEntries(columns.map((column) => [column.key, ""])),
          ])}
        >
          <Plus size={13} /> Add row
        </Button>
      </div>
    </div>
  );
}

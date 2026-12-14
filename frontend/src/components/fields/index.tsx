import { Plus, Trash2 } from "lucide-react";
import { Input } from "../ui/input";
import { Button } from "../ui/button";
import { LinkField as LinkControl, type LinkOption } from "../ui/link-field";

export type DocFieldType = "Data" | "SmallText" | "Text" | "Link" | "Date" | "Select" | "Table" | "Int" | "Float" | "Currency" | "Check" | "Datetime" | "JSON";
export interface DocField {
  fieldname: string; label: string; fieldtype: DocFieldType; options?: string | string[] | LinkOption[];
  required?: boolean; readOnly?: boolean; disabled?: boolean; placeholder?: string; description?: string;
  maxLength?: number; precision?: number; currencySymbol?: string; rows?: number;
}
export interface FieldInputProps {
  field: DocField; value: unknown; onChange: (value: unknown) => void;
  disabled?: boolean; readOnly?: boolean; error?: string; linkOptions?: LinkOption[];
}
export interface TableColumn { key: string; label: string; type?: "text" | "number"; width?: number; step?: string }
export interface FieldRendererProps extends FieldInputProps { tableColumns?: TableColumn[] }

const disabled = (p: FieldInputProps) => Boolean(p.disabled || p.field.disabled || p.readOnly || p.field.readOnly);
const str = (value: unknown) => value == null ? "" : String(value);
const options = (value?: string | string[]) => Array.isArray(value) ? value : typeof value === "string" ? value.split(/\\r?\\n/).map((s) => s.trim()).filter(Boolean) : [];

export function DataField(p: FieldInputProps) {
  return <Input value={str(p.value)} placeholder={p.field.placeholder} maxLength={p.field.maxLength ?? 140} disabled={disabled(p)} aria-invalid={Boolean(p.error)} onChange={(e) => p.onChange(e.target.value)} />;
}
export function SmallTextField(p: FieldInputProps) {
  return <textarea className="erp-textarea erp-textarea-small" rows={p.field.rows ?? 2} maxLength={p.field.maxLength} placeholder={p.field.placeholder} disabled={disabled(p)} readOnly={p.readOnly || p.field.readOnly} aria-invalid={Boolean(p.error)} value={str(p.value)} onChange={(e) => p.onChange(e.target.value)} />;
}
export function TextField(p: FieldInputProps) {
  return <textarea className="erp-textarea" rows={p.field.rows ?? 4} maxLength={p.field.maxLength} placeholder={p.field.placeholder} disabled={disabled(p)} readOnly={p.readOnly || p.field.readOnly} aria-invalid={Boolean(p.error)} value={str(p.value)} onChange={(e) => p.onChange(e.target.value)} />;
}
export function LinkField(p: FieldInputProps) {
  const list = p.linkOptions ?? (Array.isArray(p.field.options) ? p.field.options as LinkOption[] : []);
  return <LinkControl options={list} value={str(p.value)} onChange={p.onChange} placeholder={p.field.placeholder ?? "Search or select..."} disabled={disabled(p)} />;
}
export function DateField(p: FieldInputProps) {
  return <Input type="date" value={str(p.value)} disabled={disabled(p)} aria-invalid={Boolean(p.error)} onChange={(e) => p.onChange(e.target.value)} />;
}
export function DatetimeField(p: FieldInputProps) {
  return <Input type="datetime-local" value={str(p.value)} disabled={disabled(p)} aria-invalid={Boolean(p.error)} onChange={(e) => p.onChange(e.target.value)} />;
}
export function SelectField(p: FieldInputProps) {
  return <select className="erp-native-control" value={str(p.value)} disabled={disabled(p)} aria-invalid={Boolean(p.error)} onChange={(e) => p.onChange(e.target.value)}>
    <option value="">Select...</option>{options(p.field.options as string | string[] | undefined).map((item) => <option key={item} value={item}>{item}</option>)}
  </select>;
}
export function IntField(p: FieldInputProps) {
  return <Input type="number" step="1" inputMode="numeric" value={str(p.value)} disabled={disabled(p)} aria-invalid={Boolean(p.error)} onChange={(e) => p.onChange(e.target.value)} />;
}
export function FloatField(p: FieldInputProps) {
  const precision = p.field.precision ?? 3;
  return <Input type="number" step={String(10 ** -precision)} inputMode="decimal" value={str(p.value)} disabled={disabled(p)} aria-invalid={Boolean(p.error)} onChange={(e) => p.onChange(e.target.value)} />;
}
export function CurrencyField(p: FieldInputProps) {
  const precision = p.field.precision ?? 2;
  return <div className="erp-currency-control"><span>{p.field.currencySymbol ?? "₹"}</span><Input type="number" step={String(10 ** -precision)} inputMode="decimal" value={str(p.value)} disabled={disabled(p)} aria-invalid={Boolean(p.error)} onChange={(e) => p.onChange(e.target.value)} /></div>;
}
export function CheckField(p: FieldInputProps) {
  const checked = p.value === true || p.value === 1 || p.value === "1";
  return <label className="erp-check-control"><input type="checkbox" checked={checked} disabled={disabled(p)} onChange={(e) => p.onChange(e.target.checked)} /><span>{checked ? "Enabled" : "Disabled"}</span></label>;
}
export function JsonField(p: FieldInputProps) {
  const text = str(p.value);
  let invalid = false;
  if (text.trim()) { try { JSON.parse(text); } catch { invalid = true; } }
  return <div className="grid min-w-0 gap-1"><textarea className="erp-textarea erp-json-textarea" rows={p.field.rows ?? 5} spellCheck={false} value={text} placeholder={p.field.placeholder} disabled={disabled(p)} aria-invalid={Boolean(p.error) || invalid} onChange={(e) => p.onChange(e.target.value)} />{invalid ? <span className="text-[11px] text-[#a4262c]" role="status">Invalid JSON</span> : null}</div>;
}
export function TableField(p: FieldRendererProps) {
  const columns = p.tableColumns ?? [{ key: "value", label: "Value" }];
  const rows = Array.isArray(p.value) ? p.value as Record<string, unknown>[] : [];
  function update(index: number, key: string, value: string) { p.onChange(rows.map((row, i) => i === index ? { ...row, [key]: value } : row)); }
  return <div className="form-catalogue-table-wrap">
    <table className="form-catalogue-table"><thead><tr><th style={{ width: 42 }}>#</th>{columns.map((c) => <th key={c.key} style={c.width ? { width: c.width } : undefined}>{c.label}</th>)}<th style={{ width: 42 }} /></tr></thead>
      <tbody>{rows.map((row, i) => <tr key={String(row.__rowId ?? i)}><td className="form-catalogue-row-number">{i + 1}</td>{columns.map((c) => <td key={c.key}><Input aria-label={c.label} type={c.type === "number" ? "number" : "text"} step={c.step} value={str(row[c.key])} disabled={disabled(p)} onChange={(e) => update(i, c.key, e.target.value)} /></td>)}<td><Button type="button" variant="ghost" size="icon" aria-label="Remove row" disabled={disabled(p)} onClick={() => p.onChange(rows.filter((_, index) => index !== i))}><Trash2 size={13} /></Button></td></tr>)}
      {!rows.length ? <tr><td colSpan={columns.length + 2} className="p-3 text-center text-xs text-[#777]">No rows</td></tr> : null}</tbody>
    </table>
    <div className="flex min-h-9 items-center justify-between px-2 text-[10px] text-[#777]"><span>{rows.length} rows</span><Button type="button" size="sm" variant="outline" disabled={disabled(p)} onClick={() => p.onChange([...rows, Object.fromEntries(columns.map((c) => [c.key, ""]))])}><Plus size={13} /> Add row</Button></div>
  </div>;
}
export function FieldRenderer(p: FieldRendererProps) {
  switch (p.field.fieldtype) {
    case "Data": return <DataField {...p} />;
    case "SmallText": return <SmallTextField {...p} />;
    case "Text": return <TextField {...p} />;
    case "Link": return <LinkField {...p} />;
    case "Date": return <DateField {...p} />;
    case "Datetime": return <DatetimeField {...p} />;
    case "Select": return <SelectField {...p} />;
    case "Int": return <IntField {...p} />;
    case "Float": return <FloatField {...p} />;
    case "Currency": return <CurrencyField {...p} />;
    case "Check": return <CheckField {...p} />;
    case "JSON": return <JsonField {...p} />;
    case "Table": return <TableField {...p} />;
    default: return null;
  }
}

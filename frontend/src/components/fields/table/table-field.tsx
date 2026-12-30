import { useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { Plus, Trash2 } from "lucide-react";

import { getDocType } from "../../../api";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { fieldValueToString, isFieldDisabled } from "../utils";
import { FieldRenderer } from "../field-renderer";
import type { DocField, DocTypeFieldDefinition, FieldRendererProps, TableColumn } from "../types";

function toChildField(field: DocTypeFieldDefinition): DocField {
  const supported = new Set<DocField["fieldtype"]>([
    "Data", "SmallText", "Text", "Link", "DynamicLink", "Date", "Select", "Table",
    "Int", "Float", "Currency", "Check", "Datetime", "JSON",
  ]);
  const fieldtype = supported.has(field.fieldtype as DocField["fieldtype"])
    ? field.fieldtype as DocField["fieldtype"]
    : "Unsupported";
  const options = Array.isArray(field.options)
    ? field.options.filter((item): item is string => typeof item === "string")
    : typeof field.options === "string" && field.fieldtype === "Select"
      ? field.options.split(/\r?\n/).map((item) => item.trim()).filter(Boolean)
      : typeof field.options === "string" && (field.fieldtype === "Link" || field.fieldtype === "DynamicLink" || field.fieldtype === "Table")
        ? field.options
        : undefined;

  return {
    fieldname: field.fieldname,
    label: field.label,
    fieldtype,
    unsupportedType: fieldtype === "Unsupported" ? field.fieldtype : undefined,
    options,
    required: field.reqd,
    readOnly: field.read_only,
    hidden: field.hidden,
    dependsOn: field.depends_on,
    dependsOnValue: field.depends_on_value,
    precision: field.precision ?? undefined,
  };
}

function isChildFieldVisible(field: DocField, row: Record<string, unknown>): boolean {
  if (field.hidden) return false;
  if (!field.dependsOn) return true;
  const dependency = row[field.dependsOn];
  if (field.dependsOnValue !== undefined && field.dependsOnValue !== "") {
    return String(dependency ?? "") === field.dependsOnValue;
  }
  return Array.isArray(dependency) ? dependency.length > 0 : Boolean(dependency);
}

const rowIdentity = new WeakMap<object, string>();
let nextRowIdentity = 0;

function getRowIdentity(row: Record<string, unknown>): string {
  if (typeof row.__rowId === "string" && row.__rowId) return row.__rowId;
  let identity = rowIdentity.get(row);
  if (!identity) {
    identity = `client-row-${++nextRowIdentity}`;
    rowIdentity.set(row, identity);
  }
  return identity;
}

function initialRowValue(field: DocTypeFieldDefinition): unknown {
  if (field.default !== undefined && field.default !== null) return field.default;
  if (field.fieldtype === "Check") return false;
  if (field.fieldtype === "JSON") return {};
  if (field.fieldtype === "Table") return [];
  return "";
}

export function TableField(props: FieldRendererProps) {
  const childDocType = typeof props.field.options === "string" ? props.field.options : "";
  const childDefinitionQuery = useQuery({
    queryKey: ["metadata", "doctype", childDocType],
    queryFn: () => getDocType(childDocType),
    enabled: Boolean(childDocType),
  });

  const childFields = useMemo(
    () => (childDefinitionQuery.data?.definition.is_child
      ? childDefinitionQuery.data.definition.fields
      : [])
      .filter((field) => field.fieldtype !== "Table")
      .map(toChildField),
    [childDefinitionQuery.data],
  );
  const columns = childDocType ? childFields.filter((field) => !field.hidden) : props.tableColumns ?? [];
  const rows = Array.isArray(props.value) ? props.value as Record<string, unknown>[] : [];
  const disabled = isFieldDisabled(props);

  function updateRow(index: number, key: string, value: unknown) {
    props.onChange(rows.map((row, rowIndex) => {
      if (rowIndex !== index) return row;
      const updated = { ...row, __rowId: getRowIdentity(row), [key]: value };
      for (const dependentField of childFields) {
        if (dependentField.fieldtype === "DynamicLink" && dependentField.options === key) {
          updated[dependentField.fieldname] = "";
        }
      }
      return updated;
    }));
  }

  function addRow() {
    const initial = childDocType && childDefinitionQuery.data?.definition.is_child
      ? Object.fromEntries(
          childDefinitionQuery.data.definition.fields
            .filter((field) => field.fieldtype !== "Table")
            .map((field) => [field.fieldname, initialRowValue(field)]),
        )
      : Object.fromEntries((props.tableColumns ?? []).map((column) => [column.key, ""]));
    props.onChange([...rows, { ...initial, __rowId: `client-row-${++nextRowIdentity}` }]);
  }

  return (
    <div className="form-catalogue-table-wrap metadata-child-table">
      {childDocType && childDefinitionQuery.isLoading ? (
        <p className="px-3 py-2 text-xs text-muted-foreground">Loading {childDocType} fields…</p>
      ) : childDocType && childDefinitionQuery.isError ? (
        <p className="px-3 py-2 text-xs text-destructive" role="alert">
          Could not load child DocType {childDocType}: {childDefinitionQuery.error.message}
        </p>
      ) : childDocType && childDefinitionQuery.data && !childDefinitionQuery.data.definition.is_child ? (
        <p className="px-3 py-2 text-xs text-destructive" role="alert">
          {childDocType} is not marked as a child DocType.
        </p>
      ) : !columns.length ? (
        <p className="px-3 py-2 text-xs text-muted-foreground">
          {childDocType ? "The child DocType has no renderable fields." : "Configure a child DocType in this Table field's options."}
        </p>
      ) : (
        <div className="max-w-full overflow-x-auto metadata-child-table-scroll">
          <table className="form-catalogue-table erp-data-table metadata-child-table-grid">
            <thead>
              <tr>
                <th style={{ width: 42 }}>#</th>
                {columns.map((column) => (
                  <th key={"fieldname" in column ? column.fieldname : column.key}>
                    {"fieldname" in column ? column.label : column.label}
                  </th>
                ))}
                <th style={{ width: 42 }} />
              </tr>
            </thead>
            <tbody>
              {rows.map((row, index) => (
                <tr key={getRowIdentity(row)}>
                  <td className="form-catalogue-row-number metadata-child-table-row-number">{index + 1}</td>
                  {columns.map((column) => {
                    if ("fieldname" in column) {
                      if (!isChildFieldVisible(column, row)) return <td key={column.fieldname} />;
                      return (
                        <td key={column.fieldname} className="min-w-40">
                          <div className="grid min-w-0 gap-1">
                            <FieldRenderer
                              field={column}
                              value={row[column.fieldname]}
                              linkTarget={column.fieldtype === "DynamicLink" && typeof column.options === "string"
                                ? String(row[column.options] ?? "")
                                : undefined}
                              onChange={(value) => updateRow(index, column.fieldname, value)}
                              disabled={disabled}
                              error={props.rowErrors?.[`${index}.${column.fieldname}`]}
                              linkSearch={props.linkSearch}
                            />
                            {props.rowErrors?.[`${index}.${column.fieldname}`] ? (
                              <p className="erp-inline-form-message erp-inline-form-error" role="alert">
                                {props.rowErrors[`${index}.${column.fieldname}`]}
                              </p>
                            ) : null}
                          </div>
                        </td>
                      );
                    }

                    return (
                      <td key={column.key}>
                        <Input
                          aria-label={column.label}
                          type={column.type === "number" ? "number" : "text"}
                          step={column.step}
                          value={fieldValueToString(row[column.key])}
                          disabled={disabled}
                          onChange={(event) => updateRow(index, column.key, event.target.value)}
                        />
                      </td>
                    );
                  })}
                  <td className="metadata-child-table-row-actions">
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      aria-label="Remove row"
                      disabled={disabled}
                      onClick={() => props.onChange(rows.filter((_, rowIndex) => rowIndex !== index))}
                    >
                      <Trash2 size={13} />
                    </Button>
                  </td>
                </tr>
              ))}
              {!rows.length ? (
                <tr>
                  <td colSpan={columns.length + 2} className="metadata-child-table-empty">
                    <span>No rows added yet</span>
                    <small>Use “Add row” to enter the first item.</small>
                  </td>
                </tr>
              ) : null}
            </tbody>
          </table>
        </div>
      )}
      <div className="metadata-child-table-footer">
        <span className="metadata-child-table-count">{rows.length} {rows.length === 1 ? "row" : "rows"}</span>
        <Button
          type="button"
          size="sm"
          variant="outline"
          className="metadata-child-table-add-button"
          disabled={disabled || Boolean(childDocType && (!childDefinitionQuery.data?.definition.is_child || childDefinitionQuery.isError))}
          onClick={addRow}
        >
          <Plus size={13} /> Add row
        </Button>
      </div>
    </div>
  );
}

import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { ArrowDown, ArrowUp, Download, Play, Plus, Save, Trash2 } from "lucide-react";

import {
  deleteSavedReport,
  exportReportCSV,
  listPublishedDocTypes,
  listSavedReports,
  runReportQuery,
  saveSavedReport,
  type ReportDefinition,
  type ReportFilter,
  type ReportQuery,
  type ReportResult,
  type ReportOperator,
} from "../api";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";
import { Toolbar, type ToolbarAction } from "../components/ui/toolbar";

export const Route = createFileRoute("/reports")({ component: ReportsPage });

type FilterConditionDraft = { field: string; operator: ReportOperator; value: string };
type FilterGroupDraft = { id: number; logic: "and" | "or"; conditions: FilterConditionDraft[] };
type SortDraft = { field: string; desc: boolean };
const PAGE_SIZE_MAX = 500;

function leafFilter(filter: ReportFilter): FilterConditionDraft {
  return {
    field: filter.field ?? "name",
    operator: filter.operator ?? "eq",
    value: Array.isArray(filter.values) ? filter.values.join(", ") : String(filter.value ?? ""),
  };
}

function restoreFilterGroups(filters: ReportFilter[] = []): FilterGroupDraft[] {
  if (!filters.length) return [];
  return filters.map((filter, index) => {
    if (filter.and) return { id: index + 1, logic: "and", conditions: filter.and.map(leafFilter) };
    if (filter.or) return { id: index + 1, logic: "or", conditions: filter.or.map(leafFilter) };
    return { id: index + 1, logic: "and", conditions: [leafFilter(filter)] };
  });
}

function downloadCSV(csv: string, filename: string) {
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  URL.revokeObjectURL(url);
}

function ReportsPage() {
  const client = useQueryClient();
  const reports = useQuery({ queryKey: ["saved-reports"], queryFn: listSavedReports });
  const doctypes = useQuery({ queryKey: ["report-doctypes"], queryFn: listPublishedDocTypes });
  const [selectedName, setSelectedName] = useState("");
  const [name, setName] = useState("");
  const [title, setTitle] = useState("");
  const [doctype, setDoctype] = useState("");
  const [fields, setFields] = useState<string[]>([]);
  const [groupBy, setGroupBy] = useState<string[]>([]);
  const [filterGroups, setFilterGroups] = useState<FilterGroupDraft[]>([]);
  const [sorts, setSorts] = useState<SortDraft[]>([]);
  const [aggregateField, setAggregateField] = useState("");
  const [aggregateFunction, setAggregateFunction] = useState("SUM");
  const [shared, setShared] = useState(false);
  const [limit, setLimit] = useState("100");
  const [offset, setOffset] = useState(0);
  const [result, setResult] = useState<ReportResult | null>(null);
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState("");
  const [exportProgress, setExportProgress] = useState("");

  const selectedDocType = useMemo(
    () => doctypes.data?.find((item) => item.definition.name === doctype),
    [doctypes.data, doctype],
  );
  const availableFields = (selectedDocType?.definition.fields ?? []).filter((field) => field.fieldtype !== "Table");
  const numericFields = availableFields.filter((field) => ["Int", "Float", "Currency"].includes(field.fieldtype));
  const queryFields = useMemo(() => {
    const fields = [
      { fieldname: "name", label: "Document ID", fieldtype: "System" },
      { fieldname: "owner", label: "Owner", fieldtype: "System" },
      { fieldname: "created_at", label: "Created at", fieldtype: "System" },
      { fieldname: "updated_at", label: "Updated at", fieldtype: "System" },
      { fieldname: "docstatus", label: "Document status", fieldtype: "System" },
      ...availableFields.map((field) => ({
        fieldname: field.fieldname,
        label: field.label || field.fieldname,
        fieldtype: field.fieldtype,
      })),
    ];
    for (const field of availableFields) {
      if (field.fieldtype !== "Link" || typeof field.options !== "string") continue;
      const related = doctypes.data?.find((item) => item.definition.name === field.options);
      for (const relatedField of related?.definition.fields ?? []) {
        if (relatedField.fieldtype === "Table") continue;
        fields.push({
          fieldname: field.fieldname + "." + relatedField.fieldname,
          label: (field.label || field.fieldname) + " / " + (relatedField.label || relatedField.fieldname),
          fieldtype: relatedField.fieldtype,
        });
      }
    }
    return fields;
  }, [availableFields, doctypes.data]);
  const aggregateAlias = aggregateField
    ? aggregateFunction.toLowerCase() + "_" + (aggregateField === "*" ? "all" : aggregateField.replaceAll(".", "_"))
    : "";
  const sortFields = aggregateField
    ? [
        ...queryFields.filter((field) => groupBy.includes(field.fieldname)),
        { fieldname: aggregateAlias, label: aggregateAlias.replaceAll("_", " "), fieldtype: "Aggregate" },
      ]
    : queryFields;

  useEffect(() => {
    if (!doctype && doctypes.data?.length) {
      const first = doctypes.data.find((item) => !item.definition.is_child && !item.definition.is_virtual);
      if (first) setDoctype(first.definition.name);
    }
  }, [doctypes.data, doctype]);

  useEffect(() => {
    if (!selectedName || !reports.data) return;
    const saved = reports.data.find((item) => item.name === selectedName);
    if (!saved) return;
    setName(saved.name);
    setTitle(saved.title);
    setDoctype(saved.doctype);
    setFields(saved.query.fields ?? []);
    setGroupBy(saved.query.group_by ?? []);
    setFilterGroups(restoreFilterGroups(saved.query.filters));
    setSorts((saved.query.sort ?? []).map((sort) => ({ field: sort.field, desc: !!sort.desc })));
    setAggregateField(saved.query.aggregates?.[0]?.field ?? "");
    setAggregateFunction(saved.query.aggregates?.[0]?.function ?? "SUM");
    setShared(saved.shared);
    setLimit(String(saved.query.limit || 100));
    setOffset(0);
    setResult(null);
  }, [selectedName, reports.data]);

  function resetDraft() {
    setSelectedName("");
    setName("");
    setTitle("");
    setFields([]);
    setGroupBy([]);
    setFilterGroups([]);
    setSorts([]);
    setAggregateField("");
    setAggregateFunction("SUM");
    setShared(false);
    setLimit("100");
    setOffset(0);
    setResult(null);
    setExportError("");
  }

  function buildQuery(pageOffset = offset, pageLimit = Math.max(1, Math.min(PAGE_SIZE_MAX, Number(limit) || 100))): ReportQuery {
    const filters: ReportFilter[] = filterGroups.map((group) => {
      const conditions = group.conditions.filter((condition) => condition.field && (
        condition.value.trim() || ["is_null", "not_null"].includes(condition.operator)
      )).map((condition) => {
        if (condition.operator === "is_null" || condition.operator === "not_null") {
          return { field: condition.field, operator: condition.operator } satisfies ReportFilter;
        }
        if (condition.operator === "in" || condition.operator === "not_in" || condition.operator === "between") {
          const values = condition.value.split(",").map((value) => value.trim()).filter(Boolean);
          return { field: condition.field, operator: condition.operator, values } satisfies ReportFilter;
        }
        return { field: condition.field, operator: condition.operator, value: condition.value } satisfies ReportFilter;
      });
      return group.logic === "and" ? { and: conditions } : { or: conditions };
    }).filter((group) => (group.and?.length ?? group.or?.length ?? 0) > 0);
    const aggregates = aggregateField ? [{
      field: aggregateField,
      function: aggregateFunction,
      alias: aggregateFunction.toLowerCase() + "_" + (aggregateField === "*" ? "all" : aggregateField.replaceAll(".", "_")),
    }] : [];
    return {
      fields: aggregateField ? [] : fields,
      filters,
      group_by: aggregateField ? groupBy : [],
      aggregates,
      sort: sorts.filter((sort) => sort.field && (
        !aggregateField || groupBy.includes(sort.field) || sort.field === aggregateAlias
      )).map((sort) => ({ field: sort.field, desc: sort.desc })),
      limit: pageLimit,
      offset: pageOffset,
    };
  }

  const save = useMutation({
    mutationFn: () => saveSavedReport({
      name: name.trim(),
      title: title.trim(),
      doctype,
      query: buildQuery(0),
      shared,
    } as ReportDefinition, !selectedName),
    onSuccess: async (saved) => {
      setSelectedName(saved.name);
      await client.invalidateQueries({ queryKey: ["saved-reports"] });
    },
  });

  const run = useMutation({
    mutationFn: (nextOffset: number) => runReportQuery(doctype, buildQuery(nextOffset)),
    onSuccess: (data) => {
      setResult(data);
      setOffset(data.offset);
    },
  });

  const remove = useMutation({
    mutationFn: () => deleteSavedReport(selectedName),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["saved-reports"] });
      resetDraft();
    },
  });

  function toggleValue(value: string, current: string[], setter: (next: string[]) => void) {
    setter(current.includes(value) ? current.filter((item) => item !== value) : [...current, value]);
  }

  function addFilterGroup() {
    const field = queryFields[0]?.fieldname ?? "name";
    setFilterGroups((current) => [...current, {
      id: Date.now() + current.length,
      logic: "and",
      conditions: [{ field, operator: "eq", value: "" }],
    }]);
  }

  function updateCondition(groupId: number, index: number, patch: Partial<FilterConditionDraft>) {
    setFilterGroups((current) => current.map((group) => group.id === groupId ? {
      ...group,
      conditions: group.conditions.map((condition, i) => i === index ? { ...condition, ...patch } : condition),
    } : group));
  }

  function addCondition(groupId: number) {
    const field = queryFields[0]?.fieldname ?? "name";
    setFilterGroups((current) => current.map((group) => group.id === groupId
      ? { ...group, conditions: [...group.conditions, { field, operator: "eq", value: "" }] }
      : group));
  }

  function moveSort(index: number, direction: -1 | 1) {
    setSorts((current) => {
      const next = [...current];
      const target = index + direction;
      if (target < 0 || target >= next.length) return current;
      [next[index], next[target]] = [next[target], next[index]];
      return next;
    });
  }

  async function exportReport() {
    if (!doctype || exporting) return;
    setExporting(true);
    setExportError("");
    setExportProgress("Preparing CSV export…");
    try {
      const exported = await exportReportCSV(doctype, buildQuery(0, PAGE_SIZE_MAX));
      const safeName = (name.trim() || doctype).replace(/[^a-zA-Z0-9_-]+/g, "-");
      downloadCSV(exported.csv, safeName + ".csv");
      setExportProgress(exported.truncated
        ? "Exported the first 10,000 rows. Additional records were not included."
        : "CSV export completed.");
    } catch (error) {
      setExportError(error instanceof Error ? error.message : "Could not export report");
      setExportProgress("");
    } finally {
      setExporting(false);
    }
  }

  const resultColumns = result?.rows?.length ? Object.keys(result.rows[0]) : [];
  const pageSize = result?.limit || Math.max(1, Number(limit) || 100);
  const canGoBack = offset > 0;
  const canGoForward = !!result && offset + result.rows.length < result.total;

  return (
    <div className="workspace-page reports-page">
      <WorkspaceHeader
        eyebrow="DATA / REPORTING"
        title="Report Builder"
        description="Build reusable reports from published DocTypes. Configure columns, filters, grouping and sorting, then preview or export results."
        actions={
          <Toolbar
            actions={[
              { id: "new", label: "New", icon: Plus, group: "view", onClick: resetDraft },
              { id: "preview", label: run.isPending ? "Running…" : "Preview", icon: Play, group: "common", onClick: () => run.mutate(0), enabled: !!doctype && !run.isPending },
              { id: "export", label: exporting ? "Exporting…" : "Export CSV", icon: Download, group: "common", onClick: () => void exportReport(), enabled: !!doctype && !exporting },
              { id: "save", label: save.isPending ? "Saving…" : "Save", icon: Save, group: "document", onClick: () => save.mutate(), enabled: !!name.trim() && !!title.trim() && !!doctype && (!!fields.length || !!aggregateField) && !save.isPending },
              { id: "delete", label: "Delete", icon: Trash2, group: "document", onClick: () => remove.mutate(), visible: !!selectedName, enabled: !!selectedName && !remove.isPending },
            ] satisfies ToolbarAction[]}
          />
        }
      />

      <div className="reports-layout">
        <WorkspaceSection className="reports-sidebar">
          <div className="reports-sidebar-heading">
            <h2>Saved reports</h2>
            <span>{reports.data?.length ?? 0}</span>
          </div>
          {reports.isLoading ? <p className="reports-muted">Loading reports…</p> : null}
          {reports.isError ? <p className="reports-error">{reports.error.message}</p> : null}
          <div className="reports-list">
            {reports.data?.map((item) => (
              <button key={item.name} type="button" className={selectedName === item.name ? "report-list-item active" : "report-list-item"} onClick={() => setSelectedName(item.name)}>
                <strong>{item.title}</strong>
                <span>{item.doctype}{item.shared ? " · Shared" : ""}</span>
              </button>
            ))}
            {!reports.isLoading && !reports.data?.length ? <p className="reports-muted">No saved reports yet.</p> : null}
          </div>
        </WorkspaceSection>

        <WorkspaceSection className="reports-editor">
          <div className="reports-editor-heading">
            <div>
              <h2>{selectedName ? "Edit report" : "Create report"}</h2>
              <p>Choose a data source, columns, conditions, grouping and sort priority.</p>
            </div>

          </div>

          <div className="reports-form-grid">
            <label>Report name<Input value={name} onChange={(event) => setName(event.target.value)} placeholder="sales-by-customer" disabled={!!selectedName} /></label>
            <label>Title<Input value={title} onChange={(event) => setTitle(event.target.value)} placeholder="Sales by Customer" /></label>
            <label>Data source<select value={doctype} onChange={(event) => { setDoctype(event.target.value); setFields([]); setGroupBy([]); setFilterGroups([]); setSorts([]); setAggregateField(""); setOffset(0); setResult(null); }} disabled={!!selectedName}>
              {doctypes.data?.filter((item) => !item.definition.is_child && !item.definition.is_virtual).map((item) => <option key={item.definition.name} value={item.definition.name}>{item.definition.name}</option>)}
            </select></label>
            <label>Rows per page<Input type="number" min="1" max={PAGE_SIZE_MAX} value={limit} onChange={(event) => { setLimit(event.target.value); setOffset(0); }} /></label>
          </div>

          <div className="reports-builder-section">
            <h3>Columns</h3>
            <div className="reports-field-grid">
              {queryFields.map((field) => <label key={field.fieldname} className="reports-check">
                <input type="checkbox" checked={fields.includes(field.fieldname)} onChange={() => toggleValue(field.fieldname, fields, setFields)} />
                <span>{field.label}</span><small>{field.fieldtype}</small>
              </label>)}
            </div>
          </div>

          <div className="reports-builder-section">
            <div className="reports-section-title"><h3>Filter groups</h3><Button variant="outline" onClick={addFilterGroup}><Plus size={13} /> Add group</Button></div>
            {filterGroups.map((group) => <div className="reports-filter-group" key={group.id}>
              <div className="reports-filter-group-heading">
                <strong>Conditions joined by</strong>
                <select aria-label="Filter group logic" value={group.logic} onChange={(event) => setFilterGroups((current) => current.map((item) => item.id === group.id ? { ...item, logic: event.target.value as "and" | "or" } : item))}>
                  <option value="and">AND</option><option value="or">OR</option>
                </select>
                <button type="button" className="reports-remove-filter" onClick={() => setFilterGroups((current) => current.filter((item) => item.id !== group.id))}>Remove group</button>
              </div>
              {group.conditions.map((condition, index) => <div className="reports-filter-row" key={index}>
                <select aria-label="Filter field" value={condition.field} onChange={(event) => updateCondition(group.id, index, { field: event.target.value })}>
                  {queryFields.map((field) => <option key={field.fieldname} value={field.fieldname}>{field.label}</option>)}
                </select>
                <select aria-label="Filter operator" value={condition.operator} onChange={(event) => updateCondition(group.id, index, { operator: event.target.value as ReportOperator, value: "" })}>
                  <option value="eq">Equals</option><option value="ne">Not equal</option><option value="contains">Contains</option><option value="starts_with">Starts with</option><option value="ends_with">Ends with</option><option value="gt">Greater than</option><option value="gte">At least</option><option value="lt">Less than</option><option value="lte">At most</option><option value="in">In (comma separated)</option><option value="not_in">Not in</option><option value="between">Between (two values)</option><option value="is_null">Is empty</option><option value="not_null">Is not empty</option>
                </select>
                {!["is_null", "not_null"].includes(condition.operator) ? <Input aria-label="Filter value" value={condition.value} onChange={(event) => updateCondition(group.id, index, { value: event.target.value })} placeholder={condition.operator === "between" || condition.operator === "in" || condition.operator === "not_in" ? "Value 1, Value 2" : "Value"} /> : <span />}
                <button type="button" className="reports-remove-filter" onClick={() => setFilterGroups((current) => current.map((item) => item.id === group.id ? { ...item, conditions: item.conditions.filter((_, i) => i !== index) } : item))}>Remove</button>
              </div>)}
              <Button variant="outline" onClick={() => addCondition(group.id)}><Plus size={13} /> Add condition</Button>
            </div>)}
            {!filterGroups.length ? <p className="reports-muted">No filters. All records permitted by your role are included.</p> : null}
            <p className="reports-muted">Filter groups are combined with AND. Conditions inside each group use the selected AND / OR operator.</p>
          </div>

          <div className="reports-builder-section">
            <div className="reports-section-title"><h3>Sort priority</h3><Button variant="outline" onClick={() => setSorts((current) => [...current, { field: sortFields[0]?.fieldname ?? "name", desc: false }])} disabled={sorts.length >= 10}><Plus size={13} /> Add sort</Button></div>
            {sorts.map((sort, index) => <div className="reports-sort-row" key={index}>
              <span className="reports-sort-priority">{index + 1}</span>
              <select aria-label="Sort field" value={sort.field} onChange={(event) => setSorts((current) => current.map((item, i) => i === index ? { ...item, field: event.target.value } : item))}>
                {sortFields.map((field) => <option key={field.fieldname} value={field.fieldname}>{field.label}</option>)}
              </select>
              <select aria-label="Sort direction" value={sort.desc ? "desc" : "asc"} onChange={(event) => setSorts((current) => current.map((item, i) => i === index ? { ...item, desc: event.target.value === "desc" } : item))}>
                <option value="asc">Ascending</option><option value="desc">Descending</option>
              </select>
              <button type="button" aria-label="Move sort up" disabled={index === 0} onClick={() => moveSort(index, -1)}><ArrowUp size={15} /></button>
              <button type="button" aria-label="Move sort down" disabled={index === sorts.length - 1} onClick={() => moveSort(index, 1)}><ArrowDown size={15} /></button>
              <button type="button" className="reports-remove-filter" onClick={() => setSorts((current) => current.filter((_, i) => i !== index))}>Remove</button>
            </div>)}
            {!sorts.length ? <p className="reports-muted">Default order: document name ascending.</p> : null}
          </div>

          <div className="reports-builder-section">
            <h3>Grouping and aggregation</h3>
            <div className="reports-field-grid">
              {queryFields.map((field) => <label key={field.fieldname} className="reports-check">
                <input type="checkbox" checked={groupBy.includes(field.fieldname)} onChange={() => toggleValue(field.fieldname, groupBy, setGroupBy)} />
                <span>{field.label}</span>
              </label>)}
            </div>
            <div className="reports-aggregate-row">
              <label>Aggregate field<select value={aggregateField} onChange={(event) => setAggregateField(event.target.value)}>
                <option value="">No aggregate</option>
                {numericFields.map((field) => <option key={field.fieldname} value={field.fieldname}>{field.label || field.fieldname}</option>)}
                <option value="*">All records (*)</option>
              </select></label>
              <label>Function<select value={aggregateFunction} onChange={(event) => setAggregateFunction(event.target.value)}>
                <option value="SUM">SUM</option><option value="AVG">AVG</option><option value="MIN">MIN</option><option value="MAX">MAX</option><option value="COUNT">COUNT</option>
              </select></label>
              <label className="reports-shared"><input type="checkbox" checked={shared} onChange={(event) => setShared(event.target.checked)} /> Share with other users</label>
            </div>
          </div>

          {save.isError ? <p className="reports-error">{save.error.message}</p> : null}
          {run.isError ? <p className="reports-error">{run.error.message}</p> : null}
          {remove.isError ? <p className="reports-error">{remove.error.message}</p> : null}
          {exportError ? <p className="reports-error">{exportError}</p> : null}
          {exportProgress ? <p className="reports-muted">{exportProgress}</p> : null}
        </WorkspaceSection>
      </div>

      <WorkspaceSection className="reports-results">
        <div className="reports-results-heading">
          <div><h2>Preview results</h2><p>{result ? `${result.total.toLocaleString()} matching records` : "Run a preview to inspect the report output."}</p></div>
          {result ? <span>{result.rows.length} rows on this page</span> : null}
        </div>
        {result && result.rows.length ? <div className="reports-table-wrap"><table className="reports-table">
          <thead><tr>{resultColumns.map((column) => <th key={column}>{column.replaceAll("_", " ")}</th>)}</tr></thead>
          <tbody>{result.rows.map((row, index) => <tr key={index}>{resultColumns.map((column) => <td key={column}>{row[column] == null ? "—" : String(row[column])}</td>)}</tr>)}</tbody>
        </table></div> : result ? <p className="reports-muted">No matching records.</p> : null}
        <div className="reports-pagination">
          <span className="reports-muted">{result ? `Showing ${offset + (result.rows.length ? 1 : 0)}–${offset + result.rows.length} of ${result.total}` : "No preview loaded"}</span>
          <div className="reports-actions">
            <Button variant="outline" disabled={!canGoBack || run.isPending} onClick={() => run.mutate(Math.max(0, offset - pageSize))}>Previous</Button>
            <Button variant="outline" disabled={!canGoForward || run.isPending} onClick={() => run.mutate(offset + pageSize)}>Next</Button>
          </div>
        </div>
        <p className="reports-muted">CSV export is capped at 10,000 rows per export. Only selected columns and permitted records are included.</p>
      </WorkspaceSection>
    </div>
  );
}

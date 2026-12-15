import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { Play, Plus, Save, Trash2 } from "lucide-react";

import {
  deleteSavedReport,
  listPublishedDocTypes,
  listSavedReports,
  runReportQuery,
  saveSavedReport,
  type ReportDefinition,
  type ReportFilter,
  type ReportQuery,
  type ReportResult,
} from "../api";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/reports")({ component: ReportsPage });

type FilterDraft = { field: string; operator: string; value: string };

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
  const [filters, setFilters] = useState<FilterDraft[]>([]);
  const [aggregateField, setAggregateField] = useState("");
  const [aggregateFunction, setAggregateFunction] = useState("SUM");
  const [shared, setShared] = useState(false);
  const [limit, setLimit] = useState("100");
  const [result, setResult] = useState<ReportResult | null>(null);

  const selectedDocType = useMemo(
    () => doctypes.data?.find((item) => item.definition.name === doctype),
    [doctypes.data, doctype],
  );
  const availableFields = (selectedDocType?.definition.fields ?? []).filter((field) => field.fieldtype !== "Table");
  const numericFields = availableFields.filter((field) => ["Int", "Float", "Currency"].includes(field.fieldtype));

  useEffect(() => {
    if (!doctype && doctypes.data?.length) setDoctype(doctypes.data[0].definition.name);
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
    setFilters((saved.query.filters ?? []).map((filter) => ({
      field: filter.field,
      operator: filter.operator,
      value: String(filter.value ?? ""),
    })));
    setAggregateField(saved.query.aggregates?.[0]?.field ?? "");
    setAggregateFunction(saved.query.aggregates?.[0]?.function ?? "SUM");
    setShared(saved.shared);
    setLimit(String(saved.query.limit || 100));
    setResult(null);
  }, [selectedName, reports.data]);

  function resetDraft() {
    setSelectedName("");
    setName("");
    setTitle("");
    setFields([]);
    setGroupBy([]);
    setFilters([]);
    setAggregateField("");
    setAggregateFunction("SUM");
    setShared(false);
    setLimit("100");
    setResult(null);
  }

  function buildQuery(): ReportQuery {
    const queryFilters: ReportFilter[] = filters.filter((filter) => filter.field && (filter.value.trim() || ["is_null", "not_null"].includes(filter.operator))).map((filter) => ({
      field: filter.field,
      operator: filter.operator,
      ...(filter.operator === "is_null" || filter.operator === "not_null" ? {} : { value: filter.value }),
    }));
    const aggregates = aggregateField ? [{ field: aggregateField, function: aggregateFunction, alias: aggregateFunction.toLowerCase() + "_" + aggregateField }] : [];
    return {
      fields,
      filters: queryFilters,
      group_by: groupBy,
      aggregates,
      limit: Math.max(1, Math.min(500, Number(limit) || 100)),
      offset: 0,
    };
  }

  const save = useMutation({
    mutationFn: () => saveSavedReport({
      name: name.trim(),
      title: title.trim(),
      doctype,
      query: buildQuery(),
      shared,
    } as ReportDefinition, !selectedName),
    onSuccess: async (saved) => {
      setSelectedName(saved.name);
      await client.invalidateQueries({ queryKey: ["saved-reports"] });
    },
  });

  const run = useMutation({
    mutationFn: () => runReportQuery(doctype, buildQuery()),
    onSuccess: (data) => setResult(data),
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

  function addFilter() {
    const field = availableFields[0]?.fieldname ?? "";
    if (field) setFilters((current) => [...current, { field, operator: "eq", value: "" }]);
  }

  const resultColumns = result?.rows?.length ? Object.keys(result.rows[0]) : [];

  return (
    <div className="workspace-page reports-page">
      <WorkspaceHeader
        eyebrow="DATA / REPORTING"
        title="Report Builder"
        description="Build reusable reports from published DocTypes. Queries run through metadata validation and DocType read permissions."
        actions={<Button onClick={() => { resetDraft(); }}><Plus size={14} /> New report</Button>}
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
              <p>Choose a data source, fields, filters and grouping.</p>
            </div>
            <div className="reports-actions">
              <Button variant="outline" onClick={() => run.mutate()} disabled={!doctype || run.isPending}>
                <Play size={14} /> {run.isPending ? "Running…" : "Preview"}
              </Button>
              <Button onClick={() => save.mutate()} disabled={!name.trim() || !title.trim() || !doctype || (!fields.length && !aggregateField) || save.isPending}>
                <Save size={14} /> {save.isPending ? "Saving…" : "Save"}
              </Button>
              {selectedName ? <Button variant="outline" onClick={() => remove.mutate()} disabled={remove.isPending}><Trash2 size={14} /></Button> : null}
            </div>
          </div>

          <div className="reports-form-grid">
            <label>Report name<Input value={name} onChange={(event) => setName(event.target.value)} placeholder="sales-by-customer" disabled={!!selectedName} /></label>
            <label>Title<Input value={title} onChange={(event) => setTitle(event.target.value)} placeholder="Sales by Customer" /></label>
            <label>Data source<select value={doctype} onChange={(event) => { setDoctype(event.target.value); setFields([]); setGroupBy([]); setFilters([]); setAggregateField(""); }} disabled={!!selectedName}>
              {doctypes.data?.filter((item) => !item.definition.is_child && !item.definition.is_virtual).map((item) => <option key={item.definition.name} value={item.definition.name}>{item.definition.name}</option>)}
            </select></label>
            <label>Maximum rows<Input type="number" min="1" max="500" value={limit} onChange={(event) => setLimit(event.target.value)} /></label>
          </div>

          <div className="reports-builder-section">
            <h3>Columns</h3>
            <div className="reports-field-grid">
              {availableFields.map((field) => <label key={field.fieldname} className="reports-check">
                <input type="checkbox" checked={fields.includes(field.fieldname)} onChange={() => toggleValue(field.fieldname, fields, setFields)} />
                <span>{field.label || field.fieldname}</span>
                <small>{field.fieldtype}</small>
              </label>)}
            </div>
          </div>

          <div className="reports-builder-section">
            <div className="reports-section-title"><h3>Filters</h3><Button variant="outline" onClick={addFilter}><Plus size={13} /> Add filter</Button></div>
            {filters.map((filter, index) => <div className="reports-filter-row" key={index}>
              <select aria-label="Filter field" value={filter.field} onChange={(event) => setFilters((current) => current.map((item, i) => i === index ? { ...item, field: event.target.value } : item))}>
                {availableFields.map((field) => <option key={field.fieldname} value={field.fieldname}>{field.label || field.fieldname}</option>)}
              </select>
              <select aria-label="Filter operator" value={filter.operator} onChange={(event) => setFilters((current) => current.map((item, i) => i === index ? { ...item, operator: event.target.value } : item))}>
                <option value="eq">Equals</option><option value="ne">Not equal</option><option value="contains">Contains</option><option value="gt">Greater than</option><option value="gte">At least</option><option value="lt">Less than</option><option value="lte">At most</option><option value="is_null">Is empty</option><option value="not_null">Is not empty</option>
              </select>
              {!["is_null", "not_null"].includes(filter.operator) ? <Input aria-label="Filter value" value={filter.value} onChange={(event) => setFilters((current) => current.map((item, i) => i === index ? { ...item, value: event.target.value } : item))} placeholder="Value" /> : <span />}
              <button type="button" className="reports-remove-filter" onClick={() => setFilters((current) => current.filter((_, i) => i !== index))}>Remove</button>
            </div>)}
            {!filters.length ? <p className="reports-muted">No filters. The report will include all permitted records.</p> : null}
          </div>

          <div className="reports-builder-section">
            <h3>Grouping</h3>
            <div className="reports-field-grid">
              {availableFields.map((field) => <label key={field.fieldname} className="reports-check">
                <input type="checkbox" checked={groupBy.includes(field.fieldname)} onChange={() => toggleValue(field.fieldname, groupBy, setGroupBy)} />
                <span>{field.label || field.fieldname}</span>
              </label>)}
            </div>
          </div>

          <div className="reports-builder-section reports-aggregate-row">
            <label>Aggregate field<select value={aggregateField} onChange={(event) => setAggregateField(event.target.value)}>
              <option value="">No aggregate</option>
              {numericFields.map((field) => <option key={field.fieldname} value={field.fieldname}>{field.label || field.fieldname}</option>)}
            </select></label>
            <label>Function<select value={aggregateFunction} onChange={(event) => setAggregateFunction(event.target.value)}>
              <option value="SUM">SUM</option><option value="AVG">AVG</option><option value="MIN">MIN</option><option value="MAX">MAX</option><option value="COUNT">COUNT</option>
            </select></label>
            <label className="reports-shared"><input type="checkbox" checked={shared} onChange={(event) => setShared(event.target.checked)} /> Share with other users</label>
          </div>

          {save.isError ? <p className="reports-error">{save.error.message}</p> : null}
          {run.isError ? <p className="reports-error">{run.error.message}</p> : null}
          {remove.isError ? <p className="reports-error">{remove.error.message}</p> : null}
        </WorkspaceSection>
      </div>

      <WorkspaceSection className="reports-results">
        <div className="reports-results-heading">
          <div><h2>Preview results</h2><p>{result ? `${result.total.toLocaleString()} matching records` : "Run a preview to inspect the report output."}</p></div>
          {result ? <span>{result.rows.length} rows</span> : null}
        </div>
        {result && result.rows.length ? <div className="reports-table-wrap"><table className="reports-table">
          <thead><tr>{resultColumns.map((column) => <th key={column}>{column.replaceAll("_", " ")}</th>)}</tr></thead>
          <tbody>{result.rows.map((row, index) => <tr key={index}>{resultColumns.map((column) => <td key={column}>{row[column] == null ? "—" : String(row[column])}</td>)}</tr>)}</tbody>
        </table></div> : result ? <p className="reports-muted">No matching records.</p> : null}
      </WorkspaceSection>
    </div>
  );
}

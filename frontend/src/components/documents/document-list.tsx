import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ChevronDown, ChevronUp, Filter, LoaderCircle, Search } from "lucide-react";

import { getApiErrorMessage, listDocuments } from "../../api";
import type { DocTypeFieldDefinition } from "../../api";
import { Button } from "../ui/button";
import { Input } from "../ui/input";

type Props = {
  doctype: string;
  fields: DocTypeFieldDefinition[];
  onOpen: (name: string) => void;
};

function displayValue(value: unknown, field?: DocTypeFieldDefinition): string {
  if (value === null || value === undefined || value === "") return "—";

  switch (field?.fieldtype) {
    case "Check":
      return value === true || value === 1 || value === "1" ? "Yes" : "No";
    case "Date": {
      const raw = String(value);
      const date = /^\d{4}-\d{2}-\d{2}$/.test(raw)
        ? new Date(`${raw}T00:00:00`)
        : new Date(raw);
      return Number.isNaN(date.getTime())
        ? raw
        : new Intl.DateTimeFormat(undefined, { dateStyle: "medium" }).format(date);
    }
    case "Datetime": {
      const date = new Date(String(value));
      return Number.isNaN(date.getTime())
        ? String(value)
        : new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" }).format(date);
    }
    case "Int":
    case "Float":
    case "Currency": {
      const number = typeof value === "number" ? value : Number(value);
      if (!Number.isFinite(number)) return String(value);
      const precision = field.precision ?? (field.fieldtype === "Int" ? 0 : field.fieldtype === "Currency" ? 2 : 3);
      return new Intl.NumberFormat(undefined, {
        minimumFractionDigits: field.fieldtype === "Currency" ? precision : 0,
        maximumFractionDigits: precision,
      }).format(number);
    }
    default:
      if (typeof value === "boolean") return value ? "Yes" : "No";
      if (typeof value === "object") return JSON.stringify(value);
      return String(value);
  }
}

function selectOptions(field: DocTypeFieldDefinition | undefined): string[] {
  if (!field || field.fieldtype !== "Select") return [];
  if (Array.isArray(field.options)) {
    return field.options.filter((item): item is string => typeof item === "string");
  }
  return typeof field.options === "string"
    ? field.options.split(/\r?\n/).map((item) => item.trim()).filter(Boolean)
    : [];
}

function statusLabel(status: number): string {
  if (status === 1) return "Submitted";
  if (status === 2) return "Cancelled";
  return "Draft";
}

export function DocumentList({ doctype, fields, onOpen }: Props) {
  const [search, setSearch] = useState("");
  const [columnDrafts, setColumnDrafts] = useState<Record<string, { operator: string; value: string }>>({});
  const [appliedFilters, setAppliedFilters] = useState<Record<string, string>>({});
  const [sortBy, setSortBy] = useState("name");
  const [sortOrder, setSortOrder] = useState<"asc" | "desc">("asc");
  const [page, setPage] = useState(0);
  const pageSize = 20;

  const columns = useMemo(() => {
    const configured = fields.filter((field) => field.in_list_view && field.fieldtype !== "Table");
    return configured.length
      ? configured
      : fields.filter((field) => field.fieldtype !== "Table").slice(0, 3);
  }, [fields]);
  function availableOperators(fieldType: string) {
    const operators = [{ value: "eq", label: "=" }, { value: "ne", label: "!=" }];
    if (["Int", "Float", "Currency", "Date", "Datetime"].includes(fieldType)) {
      operators.push({ value: "gt", label: ">" }, { value: "gte", label: ">=" }, { value: "lt", label: "<" }, { value: "lte", label: "<=" });
    }
    if (["Data", "SmallText", "Text", "Link", "Select"].includes(fieldType)) {
      operators.push({ value: "like", label: "Like" }, { value: "ilike", label: "iLike" });
    }
    return operators;
  }

  function updateColumnDraft(fieldname: string, patch: Partial<{ operator: string; value: string }>) {
    setColumnDrafts((current) => ({
      ...current,
      [fieldname]: {
        operator: patch.operator ?? current[fieldname]?.operator ?? (fieldname === "name" ? "like" : "eq"),
        value: patch.value ?? current[fieldname]?.value ?? "",
      },
    }));
  }

  function applyColumnFilters() {
    const next: Record<string, string> = {};
    for (const [fieldname, filter] of Object.entries(columnDrafts)) {
      if (filter.value.trim()) next[fieldname + "__" + filter.operator] = filter.value.trim();
    }
    setAppliedFilters(next);
    setPage(0);
  }

  const query = useQuery({
    queryKey: ["documents", doctype, search, appliedFilters, sortBy, sortOrder, page],
    queryFn: () => listDocuments(doctype, {
      search,
      filters: appliedFilters,
      sortBy,
      sortOrder,
      limit: pageSize,
      offset: page * pageSize,
    }),
    enabled: Boolean(doctype),
  });

  function toggleSort(field: string) {
    if (sortBy === field) {
      setSortOrder((current) => current === "asc" ? "desc" : "asc");
    } else {
      setSortBy(field);
      setSortOrder("asc");
    }
    setPage(0);
  }

  const total = query.data?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / pageSize));

  return (
    <section className="border-b border-[#d8d8d8]">
      <div className="flex flex-wrap items-center justify-between gap-2 px-3 py-3">
        <div>
          <h3 className="text-sm font-semibold text-[#292929]">Documents</h3>
          <p className="text-[11px] text-[#777]">{total} records</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <div className="relative min-w-48">
            <Search size={13} className="pointer-events-none absolute left-2 top-1/2 -translate-y-1/2 text-[#777]" />
            <Input
              aria-label="Search documents"
              className="pl-7"
              value={search}
              onChange={(event) => { setSearch(event.target.value); setPage(0); }}
              placeholder="Search documents…"
            />
          </div>
          <select
            className="erp-input h-[var(--erp-control-height)] min-w-32 px-2 text-xs"
            aria-label="Sort documents by"
            value={sortBy}
            onChange={(event) => { setSortBy(event.target.value); setPage(0); }}
          >
            <option value="name">Name</option>
            <option value="created_at">Created</option>
            <option value="updated_at">Modified</option>
            {columns.map((field) => <option key={field.fieldname} value={field.fieldname}>{field.label}</option>)}
          </select>
          <Button type="button" size="sm" variant="outline" onClick={() => toggleSort(sortBy)}>
            {sortOrder === "asc" ? <ChevronUp size={13} /> : <ChevronDown size={13} />}
            {sortOrder.toUpperCase()}
          </Button>
        </div>
      </div>

      <div className="flex items-center justify-between gap-2 border-b border-[#e5e5e5] px-3 py-2">
        <span className="flex items-center gap-1 text-[11px] text-[#666]"><Filter size={13} /> Column-wise search</span>
        <div className="flex items-center gap-1">
          <Button type="button" size="sm" variant="outline" onClick={applyColumnFilters}>Apply filters</Button>
          <Button type="button" size="sm" variant="ghost" onClick={() => { setColumnDrafts({}); setAppliedFilters({}); setPage(0); }}>Clear all</Button>
        </div>
      </div>

      {Object.entries(appliedFilters).length > 0 ? (
        <div className="flex flex-wrap items-center gap-1 px-3 pb-3" aria-label="Applied filters">
          {Object.entries(appliedFilters).map(([filterKey, value]) => {
            const [fieldname, operator = "eq"] = filterKey.split("__");
            const label = fieldname === "name" ? "Name" : fields.find((field) => field.fieldname === fieldname)?.label ?? fieldname;
            return (
              <button
                key={filterKey}
                type="button"
                className="inline-flex items-center gap-1 border border-[#d6d6d6] bg-[#f5f5f5] px-2 py-1 text-[11px] text-[#444] hover:bg-[#ebebeb]"
                onClick={() => {
                  setAppliedFilters((current) => {
                    const next = { ...current };
                    delete next[filterKey];
                    return next;
                  });
                  setColumnDrafts((current) => ({ ...current, [fieldname]: { operator, value: "" } }));
                  setPage(0);
                }}
                aria-label={`Remove ${label} filter`}
                title={`Remove ${label} filter`}
              >
                {label} {operator.toUpperCase()} {value} <span aria-hidden="true">×</span>
              </button>
            );
          })}
        </div>
      ) : null}

      {query.isLoading ? (
        <p className="flex items-center gap-2 px-3 py-6 text-xs text-[#777]">
          <LoaderCircle size={14} className="animate-spin" /> Loading documents…
        </p>
      ) : query.isError ? (
        <p className="px-3 py-6 text-xs text-red-700" role="alert">{getApiErrorMessage(query.error, "Could not load documents")}</p>
      ) : (
        <div className="max-w-full overflow-x-auto">
          <table className="form-catalogue-table">
            <thead>
              <tr>
                <th>
                  <button type="button" className="font-semibold" onClick={() => toggleSort("name")}>Name</button>
                </th>
                {columns.map((field) => (
                  <th key={field.fieldname}>
                    <button type="button" className="font-semibold" onClick={() => toggleSort(field.fieldname)}>{field.label}</button>
                  </th>
                ))}
                <th>Status</th>
                <th>Modified</th>
              </tr>
              <tr className="document-column-filter-row">
                <th>
                  <div className="grid min-w-32 gap-1">
                    <select className="erp-input h-7 px-1 text-[10px]" aria-label="Name search operator" value={columnDrafts.name?.operator ?? "like"} onChange={(event) => updateColumnDraft("name", { operator: event.target.value })}>
                      {availableOperators("Data").map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
                    </select>
                    <Input className="h-7 text-[11px]" aria-label="Search Name" value={columnDrafts.name?.value ?? ""} onChange={(event) => updateColumnDraft("name", { value: event.target.value })} placeholder="Search…" />
                  </div>
                </th>
                {columns.map((field) => {
                  if (field.fieldtype === "JSON") return <th key={field.fieldname} />;
                  const draft = columnDrafts[field.fieldname] ?? { operator: "eq", value: "" };
                  return (
                    <th key={field.fieldname}>
                      <div className="grid min-w-32 gap-1">
                        <select className="erp-input h-7 px-1 text-[10px]" aria-label={field.label + " operator"} value={draft.operator} onChange={(event) => updateColumnDraft(field.fieldname, { operator: event.target.value })}>
                          {availableOperators(field.fieldtype).map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
                        </select>
                        {field.fieldtype === "Select" && selectOptions(field).length > 0 ? (
                          <select className="erp-input h-7 px-1 text-[11px]" aria-label={field.label + " search value"} value={draft.value} onChange={(event) => updateColumnDraft(field.fieldname, { value: event.target.value })}>
                            <option value="">All values</option>
                            {selectOptions(field).map((option) => <option key={option} value={option}>{option}</option>)}
                          </select>
                        ) : (
                          <Input className="h-7 text-[11px]" aria-label={"Search " + field.label} type={field.fieldtype === "Date" ? "date" : ["Int", "Float", "Currency"].includes(field.fieldtype) ? "number" : "text"} step={field.fieldtype === "Int" ? "1" : "any"} value={draft.value} onChange={(event) => updateColumnDraft(field.fieldname, { value: event.target.value })} placeholder="Search…" />
                        )}
                      </div>
                    </th>
                  );
                })}
                <th />
                <th />
              </tr>
            </thead>
            <tbody>
              {(query.data?.items ?? []).map((document) => (
                <tr key={document.name}>
                  <td>
                    <button
                      type="button"
                      className="font-medium text-[#005fb8] underline-offset-2 hover:underline"
                      onClick={() => onOpen(document.name)}
                    >
                      {document.name}
                    </button>
                  </td>
                  {columns.map((field) => (
                    <td key={field.fieldname}>{displayValue(document.values?.[field.fieldname], field)}</td>
                  ))}
                  <td>{statusLabel(document.docstatus)}</td>
                  <td>{document.updated_at ? displayValue(document.updated_at, { fieldname: "updated_at", label: "Modified", fieldtype: "Datetime" }) : "—"}</td>
                </tr>
              ))}
              {!query.data?.items.length ? (
                <tr>
                  <td colSpan={columns.length + 3} className="p-5 text-center text-xs text-[#777]">No documents found.</td>
                </tr>
              ) : null}
            </tbody>
          </table>
        </div>
      )}

      <div className="flex items-center justify-between px-3 py-2 text-[11px] text-[#666]">
        <span>{total ? `Showing ${page * pageSize + 1}–${Math.min((page + 1) * pageSize, total)} of ${total}` : "No records"}</span>
        <div className="flex items-center gap-2">
          <Button type="button" size="sm" variant="outline" disabled={page === 0 || query.isFetching} onClick={() => setPage((value) => Math.max(0, value - 1))}>Previous</Button>
          <span>Page {page + 1} of {pageCount}</span>
          <Button type="button" size="sm" variant="outline" disabled={page + 1 >= pageCount || query.isFetching} onClick={() => setPage((value) => value + 1)}>Next</Button>
        </div>
      </div>
    </section>
  );
}

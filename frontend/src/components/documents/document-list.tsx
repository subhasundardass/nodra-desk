import { useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useQuery } from "@tanstack/react-query";
import { ArrowDown, ArrowUp, ChevronDown, Filter, LoaderCircle, Search, X } from "lucide-react";

import { getApiErrorMessage, listDocuments } from "../../api";
import type { DocTypeFieldDefinition } from "../../api";
import { ApiErrorDetailsPanel } from "../ui/api-error-details";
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

function statusTone(status: number): string {
  if (status === 1) return "is-submitted";
  if (status === 2) return "is-cancelled";
  return "is-draft";
}

export function DocumentList({ doctype, fields, onOpen }: Props) {
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const filterTriggerRef = useRef<HTMLButtonElement | null>(null);
  const [columnDrafts, setColumnDrafts] = useState<Record<string, { operator: string; value: string }>>({});
  const [openFilterColumn, setOpenFilterColumn] = useState<string | null>(null);
  const [filterMenuPosition, setFilterMenuPosition] = useState<{ top: number; left: number } | null>(null);
  const [appliedFilters, setAppliedFilters] = useState<Record<string, string>>({});
  const [sortBy, setSortBy] = useState("name");
  const [sortOrder, setSortOrder] = useState<"asc" | "desc">("asc");
  const [page, setPage] = useState(0);
  const pageSize = 20;

  useEffect(() => {
    const timeout = window.setTimeout(() => setDebouncedSearch(search.trim()), 300);
    return () => window.clearTimeout(timeout);
  }, [search]);

  useEffect(() => {
    if (!openFilterColumn) return;

    function handlePointerDown(event: PointerEvent) {
      const target = event.target;
      if (!(target instanceof Element)) return;
      if (target.closest(".document-column-menu-portal, .document-column-menu-trigger")) return;
      setOpenFilterColumn(null);
      setFilterMenuPosition(null);
    }

    function updatePosition() {
      const trigger = filterTriggerRef.current;
      if (!trigger) return;
      const rect = trigger.getBoundingClientRect();
      setFilterMenuPosition({ top: Math.min(rect.bottom + 4, window.innerHeight - 340), left: Math.max(8, Math.min(rect.left, window.innerWidth - 286)) });
    }

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        setOpenFilterColumn(null);
        setFilterMenuPosition(null);
      }
    }

    window.addEventListener("resize", updatePosition);
    window.addEventListener("scroll", updatePosition, true);
    document.addEventListener("pointerdown", handlePointerDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      window.removeEventListener("resize", updatePosition);
      window.removeEventListener("scroll", updatePosition, true);
      document.removeEventListener("pointerdown", handlePointerDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [openFilterColumn]);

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

  function applyColumnFilter(fieldname: string) {
    const draft = columnDrafts[fieldname];
    const next = { ...appliedFilters };
    for (const key of Object.keys(next)) {
      if (key.startsWith(fieldname + "__")) delete next[key];
    }
    if (draft?.value.trim()) {
      next[fieldname + "__" + draft.operator] = draft.value.trim();
    }
    setAppliedFilters(next);
    setPage(0);
    setOpenFilterColumn(null);
    setFilterMenuPosition(null);
  }

  function clearColumnFilter(fieldname: string) {
    setAppliedFilters((current) => {
      const next = { ...current };
      for (const key of Object.keys(next)) {
        if (key.startsWith(fieldname + "__")) delete next[key];
      }
      return next;
    });
    setColumnDrafts((current) => ({ ...current, [fieldname]: { operator: fieldname === "name" ? "like" : "eq", value: "" } }));
    setPage(0);
    setOpenFilterColumn(null);
    setFilterMenuPosition(null);
  }

  function hasColumnFilter(fieldname: string) {
    return Object.keys(appliedFilters).some((key) => key.startsWith(fieldname + "__"));
  }

  function renderColumnMenu(fieldname: string, fieldType: string, label: string) {
    const draft = columnDrafts[fieldname] ?? { operator: fieldname === "name" ? "like" : "eq", value: "" };
    const active = hasColumnFilter(fieldname);
    const field = fields.find((item) => item.fieldname === fieldname);
    return (
      <div className="relative inline-flex items-center gap-1">
        <button
          type="button"
          className={`document-column-menu-trigger ${active ? "is-filtered" : ""}`}
          aria-label={`Filter ${label}`}
          aria-expanded={openFilterColumn === fieldname}
          title={active ? `${label} is filtered` : `Sort or filter ${label}`}
          onClick={(event) => {
            filterTriggerRef.current = event.currentTarget;
            if (openFilterColumn === fieldname) {
              setOpenFilterColumn(null);
              setFilterMenuPosition(null);
              return;
            }
            const rect = event.currentTarget.getBoundingClientRect();
            setFilterMenuPosition({ top: rect.bottom + 4, left: Math.max(8, Math.min(rect.left, window.innerWidth - 286)) });
            setOpenFilterColumn(fieldname);
          }}
        >
          {active ? <Filter size={12} /> : <ChevronDown size={13} />}
        </button>
        {openFilterColumn === fieldname && filterMenuPosition ? createPortal(
          <div className="document-column-menu document-column-menu-portal" role="dialog" aria-label={`${label} sort and filter`} style={{ top: filterMenuPosition.top, left: filterMenuPosition.left }}>
            <div className="document-column-menu-title">
              <strong>{label}</strong>
              <button type="button" onClick={() => { setOpenFilterColumn(null); setFilterMenuPosition(null); }} aria-label="Close menu"><X size={13} /></button>
            </div>
            <button type="button" className="document-column-menu-action" onClick={() => { setSortBy(fieldname); setSortOrder("asc"); setPage(0); setOpenFilterColumn(null); }}>
              <ArrowUp size={13} /> Sort A to Z / Smallest to Largest
            </button>
            <button type="button" className="document-column-menu-action" onClick={() => { setSortBy(fieldname); setSortOrder("desc"); setPage(0); setOpenFilterColumn(null); }}>
              <ArrowDown size={13} /> Sort Z to A / Largest to Smallest
            </button>
            <div className="document-column-menu-divider" />
            <label className="document-column-menu-label">Filter condition</label>
            <select
              className="erp-input h-8 w-full px-2 text-xs"
              value={draft.operator}
              onChange={(event) => updateColumnDraft(fieldname, { operator: event.target.value })}
            >
              {availableOperators(fieldType).map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
            </select>
            {fieldType === "Check" ? (
              <select className="erp-input h-8 w-full px-2 text-xs" value={draft.value} onChange={(event) => updateColumnDraft(fieldname, { value: event.target.value })}>
                <option value="">Any value</option>
                <option value="true">Yes</option>
                <option value="false">No</option>
              </select>
            ) : field?.fieldtype === "Select" && selectOptions(field).length > 0 ? (
              <select className="erp-input h-8 w-full px-2 text-xs" value={draft.value} onChange={(event) => updateColumnDraft(fieldname, { value: event.target.value })}>
                <option value="">Select a value…</option>
                {selectOptions(field).map((option) => <option key={option} value={option}>{option}</option>)}
              </select>
            ) : (
              <Input
                className="h-8 w-full text-xs"
                aria-label={`Filter value for ${label}`}
                type={fieldType === "Date" ? "date" : ["Int", "Float", "Currency"].includes(fieldType) ? "number" : "text"}
                step={fieldType === "Int" ? "1" : "any"}
                value={draft.value}
                onChange={(event) => updateColumnDraft(fieldname, { value: event.target.value })}
                placeholder="Enter filter value…"
              />
            )}
            <div className="document-column-menu-footer">
              <button type="button" className="document-column-menu-clear" onClick={() => clearColumnFilter(fieldname)}>Clear filter</button>
              <Button type="button" size="sm" onClick={() => applyColumnFilter(fieldname)}>Apply</Button>
            </div>
            {active ? <p className="document-column-menu-hint">A filter is currently active on this column.</p> : null}
          </div>,
          document.body,
        ) : null}
      </div>
    );
  }

  const query = useQuery({
    queryKey: ["documents", doctype, debouncedSearch, appliedFilters, sortBy, sortOrder, page],
    queryFn: () => listDocuments(doctype, {
      search: debouncedSearch,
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
    <section className="document-list">
      <div className="document-list-toolbar">
        <div className="document-list-heading">
          <h3>Documents</h3>
          <p>{total.toLocaleString()} records</p>
        </div>
        <div className="document-list-tools">
          <div className="document-list-search">
            <Search size={13} className="pointer-events-none absolute left-2 top-1/2 -translate-y-1/2 text-[#777]" />
            <Input
              aria-label="Search documents"
              className="document-list-search-input pl-7"
              value={search}
              onChange={(event) => { setSearch(event.target.value); setPage(0); }}
              placeholder="Search documents…"
            />
          </div>
          {Object.keys(appliedFilters).length > 0 ? (
            <Button type="button" size="sm" variant="outline" onClick={() => { setAppliedFilters({}); setColumnDrafts({}); setPage(0); }}>
              <X size={12} /> Clear filters ({Object.keys(appliedFilters).length})
            </Button>
          ) : null}
        </div>
      </div>



      {query.isLoading ? (
        <p className="flex items-center gap-2 px-3 py-6 text-xs text-[#777]">
          <LoaderCircle size={14} className="animate-spin" /> Loading documents…
        </p>
      ) : query.isError ? (
        <div className="px-3 py-6">
          <p className="text-xs text-red-700" role="alert">{getApiErrorMessage(query.error, "Could not load documents")}</p>
          <ApiErrorDetailsPanel error={query.error} />
        </div>
      ) : (
        <div className="document-list-table-wrap">
          <table className="form-catalogue-table erp-data-table document-list-table">
            <thead>
              <tr>
                <th>
                  <div className="flex items-center gap-1">
                    <button type="button" className="document-list-sort" onClick={() => toggleSort("name")}>Name</button>
                    {renderColumnMenu("name", "Data", "Name")}
                  </div>
                </th>
                {columns.map((field) => (
                  <th key={field.fieldname}>
                    <div className="flex items-center gap-1">
                      <button type="button" className="document-list-sort" onClick={() => toggleSort(field.fieldname)}>{field.label}</button>
                      {renderColumnMenu(field.fieldname, field.fieldtype, field.label)}
                    </div>
                  </th>
                ))}
                <th className="document-list-meta-column">Status</th>
                <th className="document-list-meta-column">Modified</th>
              </tr>
            </thead>
            <tbody>
              {(query.data?.items ?? []).map((document) => (
                <tr key={document.name}>
                  <td>
                    <button
                      type="button"
                      className="document-list-record-link"
                      onClick={() => onOpen(document.name)}
                    >
                      {document.name}
                    </button>
                  </td>
                  {columns.map((field) => (
                    <td key={field.fieldname} className={["Int", "Float", "Currency"].includes(field.fieldtype) ? "is-numeric" : undefined}>{displayValue(document.values?.[field.fieldname], field)}</td>
                  ))}
                  <td><span className={`document-list-status ${statusTone(document.docstatus)}`}>{statusLabel(document.docstatus)}</span></td>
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

      <div className="document-list-pagination">
        <span className="document-list-range">{total ? `Showing ${page * pageSize + 1}–${Math.min((page + 1) * pageSize, total)} of ${total}` : "No records"}</span>
        <div className="document-list-page-controls">
          <Button type="button" size="sm" variant="outline" disabled={page === 0 || query.isFetching} onClick={() => setPage((value) => Math.max(0, value - 1))}>Previous</Button>
          <span>Page {page + 1} of {pageCount}</span>
          <Button type="button" size="sm" variant="outline" disabled={page + 1 >= pageCount || query.isFetching} onClick={() => setPage((value) => value + 1)}>Next</Button>
        </div>
      </div>
    </section>
  );
}

import { useEffect, useMemo, useRef, useState } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  AlertCircle, Check, FilePlus2, FileText, LoaderCircle, Search,
  Save, Send, Ban, Trash2,
} from "lucide-react";

import {
  ApiError, cancelDocument, createDocument, deleteDocument, getApiErrorMessage, getDocument,
  getDocType, listDocTypes, listDocuments, searchLinkOptions, submitDocument, updateDocument,
} from "../../api";
import type { DocTypeFieldDefinition, LinkOption } from "../../api";
import { FieldRenderer, type DocField } from "../fields";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { InlineFormField } from "../ui/inline-form-field";
import { DocumentList } from "./document-list";
import { WorkspaceHeader, WorkspaceSection } from "../ui/workspace";

const supportedFieldTypes = new Set<DocField["fieldtype"]>([
  "Data", "SmallText", "Text", "Link", "DynamicLink", "Date", "Select", "Table",
  "Int", "Float", "Currency", "Check", "Datetime", "JSON",
]);

function toDocField(field: DocTypeFieldDefinition): DocField {
  const isSupported = supportedFieldTypes.has(field.fieldtype as DocField["fieldtype"]);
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
    fieldtype: isSupported ? field.fieldtype as DocField["fieldtype"] : "Unsupported",
    unsupportedType: isSupported ? undefined : field.fieldtype,
    options,
    required: field.reqd,
    readOnly: field.read_only,
    hidden: field.hidden,
    dependsOn: field.depends_on,
    dependsOnValue: field.depends_on_value,
    precision: field.precision ?? undefined,
  };
}

function initialFieldValue(field: DocTypeFieldDefinition): unknown {
  if (field.default !== undefined && field.default !== null) return field.default;
  if (field.fieldtype === "Check") return false;
  if (field.fieldtype === "Table") return [];
  if (field.fieldtype === "JSON") return {};
  return "";
}

function isFieldVisible(field: DocTypeFieldDefinition, values: Record<string, unknown>): boolean {
  if (field.hidden) return false;
  if (!field.depends_on) return true;
  const dependency = values[field.depends_on];
  if (field.depends_on_value !== undefined && field.depends_on_value !== "") {
    return String(dependency ?? "") === field.depends_on_value;
  }
  return Array.isArray(dependency) ? dependency.length > 0 : Boolean(dependency);
}

function isValidDateValue(value: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const [year, month, day] = value.split("-").map(Number);
  const date = new Date(Date.UTC(year, month - 1, day));
  return date.getUTCFullYear() === year && date.getUTCMonth() === month - 1 && date.getUTCDate() === day;
}

function isValidDatetimeValue(value: string): boolean {
  return /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(value) && Number.isFinite(Date.parse(value));
}

function initialValues(fields: DocTypeFieldDefinition[], overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return { ...Object.fromEntries(fields.map((field) => [field.fieldname, initialFieldValue(field)])), ...overrides };
}

function isGroupAccount(value: unknown): boolean {
  return value === true || value === 1 || value === "1" || value === "true";
}

function statusLabel(status: number): string {
  if (status === 1) return "Submitted";
  if (status === 2) return "Cancelled";
  return "Draft";
}

export type DocumentWorkspaceProps = { initialDocType?: string; initialDocumentName?: string; initialFieldValues?: Record<string, unknown>; showDocTypeSelector?: boolean; showDocumentList?: boolean };

export function DocumentWorkspace({ initialDocType, initialDocumentName, initialFieldValues: initialFieldOverrides, showDocTypeSelector = true, showDocumentList = true }: DocumentWorkspaceProps = {}) {
  const [selectedName, setSelectedName] = useState(initialDocType ?? "");
  const [values, setValues] = useState<Record<string, unknown>>({});
  const [documentName, setDocumentName] = useState("");
  const [docStatus, setDocStatus] = useState(0);
  const [isExisting, setIsExisting] = useState(false);
  const [isDirty, setIsDirty] = useState(false);
  const [busy, setBusy] = useState(false);
  const [busyAction, setBusyAction] = useState<"load" | "save" | "submit" | "cancel" | "delete" | null>(null);
  const [feedback, setFeedback] = useState<{ kind: "success" | "error"; message: string } | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [validationFocusVersion, setValidationFocusVersion] = useState(0);
  const formSectionRef = useRef<HTMLElement | null>(null);
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const docTypesQuery = useQuery({
    queryKey: ["metadata", "doctypes"],
    queryFn: listDocTypes,
  });

  const availableDocTypes = useMemo(
    () => (docTypesQuery.data ?? []).filter(
      (item) => !item.definition.is_child && !item.definition.is_virtual,
    ),
    [docTypesQuery.data],
  );

  const activeName = selectedName || initialDocType || availableDocTypes[0]?.definition.name || "";

  const definitionQuery = useQuery({
    queryKey: ["metadata", "doctype", activeName],
    queryFn: () => getDocType(activeName),
    enabled: Boolean(activeName),
  });

  const definition = definitionQuery.data?.definition;
  const fields = useMemo(
    () => (definition?.fields ?? []).map(toDocField),
    [definition],
  );

  useEffect(() => {
    setSelectedName(initialDocType ?? "");
  }, [initialDocType]);

  useEffect(() => {
    if (!definition) return;
    setValues(initialValues(definition.fields, initialFieldOverrides));
    setDocumentName(definition.is_single ? definition.name : "");
    setDocStatus(0);
    setIsExisting(false);
    setFeedback(null);
    setFieldErrors({});
    setIsDirty(false);
  }, [definition?.name, definitionQuery.data?.checksum, initialFieldOverrides]);

  useEffect(() => {
    if (definition?.is_single) {
      void loadDocument(definition.name);
    } else if (definition && initialDocumentName) {
      setDocumentName(initialDocumentName);
      void loadDocument(initialDocumentName);
    }
  }, [definition?.name, definitionQuery.data?.checksum, initialDocumentName]);

  function updateValue(fieldname: string, value: unknown) {
    setValues((current) => {
      const next = { ...current, [fieldname]: value };
      for (const dependentField of definition?.fields ?? []) {
        if (dependentField.fieldtype !== "DynamicLink" || dependentField.options !== fieldname) continue;
        next[dependentField.fieldname] = "";
      }
      if (activeName === "Account" && fieldname === "company") next.parent_account = "";
      return next;
    });
    setIsDirty(true);
    setFieldErrors((current) => {
      const next = { ...current };
      delete next[fieldname];
      for (const key of Object.keys(next)) {
        if (key.startsWith(`${fieldname}.`)) delete next[key];
      }
      return next;
    });
    setFeedback(null);
  }

  function startNewDocument() {
    if (!definition || busy) return;
    if (isDirty && !window.confirm("Discard your unsaved changes and start a new document?")) return;
    setValues(initialValues(definition.fields, initialFieldOverrides));
    setDocumentName(definition.is_single ? definition.name : "");
    setDocStatus(0);
    setIsExisting(false);
    setFeedback(null);
    setFieldErrors({});
    setIsDirty(false);
  }

  function cancelNewDocument() {
    if (busy) return;
    if (isDirty && !window.confirm("Discard this new document and return to the document list?")) return;
    void navigate({ to: "/documents", search: { doctype: activeName || undefined } });
  }

  async function loadDocument(targetName = documentName) {
    const name = definition?.is_single ? definition.name : targetName.trim();
    if (busy) return;
    if (!activeName || !name) {
      setFeedback({ kind: "error", message: "Enter a document name before loading." });
      return;
    }
    if (isDirty && !window.confirm("Discard your unsaved changes and load another document?")) return;
    setBusy(true);
    setBusyAction("load");
    setFeedback(null);
    setFieldErrors({});
    try {
      const document = await getDocument(activeName, name);
      setDocumentName(document.name);
      setValues(document.values ?? {});
      setDocStatus(document.docstatus ?? 0);
      setIsExisting(true);
      setIsDirty(false);
      setFeedback({ kind: "success", message: "Document loaded." });
    } catch (error) {
      if (definition?.is_single && error instanceof ApiError && error.status === 404) {
        setValues(initialValues(definition.fields, initialFieldOverrides));
        setDocStatus(0);
        setIsExisting(false);
        setIsDirty(false);
        setFeedback({
          kind: "success",
          message: "No saved settings found. Complete the fields and save to create them.",
        });
      } else {
        setFeedback({ kind: "error", message: getApiErrorMessage(error, "Could not load document.") });
      }
    } finally {
      setBusy(false);
      setBusyAction(null);
    }
  }

  async function saveDocument() {
    if (busy) return;
    const usesAutomaticName = ["series", "field", "hash"].includes(definition?.naming_rule ?? "");
    if (!definition || (!definition.is_single && !usesAutomaticName && !documentName.trim())) {
      setFeedback({ kind: "error", message: "Document name is required." });
      return;
    }
    const name = definition.is_single ? definition.name : usesAutomaticName && !isExisting ? "" : documentName.trim();
    setBusy(true);
    setBusyAction("save");
    setFeedback(null);
    const nextErrors: Record<string, string> = {};
    for (const field of definition.fields) {
      if (field.read_only || !isFieldVisible(field, values)) continue;
      const value = values[field.fieldname];
      const empty = value === null || value === undefined || value === "" ||
        (typeof value === "string" && value.trim() === "") ||
        (Array.isArray(value) && value.length === 0);
      if ((field.reqd || (definition.naming_rule === "field" && field.fieldname === definition.naming_field)) && empty) {
        nextErrors[field.fieldname] = `${field.label} is required.`;
        continue;
      }
      if (empty) continue;
      if (field.fieldtype === "Int" || field.fieldtype === "Float" || field.fieldtype === "Currency") {
        const number = typeof value === "number" ? value : Number(value);
        if (!Number.isFinite(number)) {
          nextErrors[field.fieldname] = `${field.label} must be a valid number.`;
        } else if (field.fieldtype === "Int" && !Number.isInteger(number)) {
          nextErrors[field.fieldname] = `${field.label} must be a whole number.`;
        }
      } else if (field.fieldtype === "Date" && typeof value === "string" &&
          !isValidDateValue(value)) {
        nextErrors[field.fieldname] = field.label + " must be a valid date.";
      } else if (field.fieldtype === "Datetime" && typeof value === "string" &&
          !isValidDatetimeValue(value)) {
        nextErrors[field.fieldname] = field.label + " must be a valid date and time.";
      } else if (field.fieldtype === "JSON" && typeof value === "string") {
        try { JSON.parse(value); } catch {
          nextErrors[field.fieldname] = `${field.label} must contain valid JSON.`;
        }
      } else if (field.fieldtype === "Select") {
        const options = Array.isArray(field.options)
          ? field.options.filter((item): item is string => typeof item === "string")
          : typeof field.options === "string"
            ? field.options.split(/\r?\n/).map((item) => item.trim()).filter(Boolean)
            : [];
        if (options.length && !options.includes(String(value))) {
          nextErrors[field.fieldname] = `Choose a valid ${field.label.toLowerCase()} option.`;
        }
      }
    }

    // Validate each child row before sending the parent document. The backend
    // repeats these checks and remains the source of truth.
    for (const field of definition.fields) {
      if (field.fieldtype !== "Table" || nextErrors[field.fieldname]) continue;
      const childDocType = typeof field.options === "string" ? field.options.trim() : "";
      const rows = values[field.fieldname];
      if (!childDocType) {
        nextErrors[field.fieldname] = `${field.label} has no child DocType configured.`;
        continue;
      }
      if (rows === undefined || rows === null) continue;
      if (!Array.isArray(rows)) {
        nextErrors[field.fieldname] = `${field.label} must contain a list of rows.`;
        continue;
      }
      if (rows.length === 0) continue;

      try {
        const child = await getDocType(childDocType);
        if (!child.definition.is_child) {
          nextErrors[field.fieldname] = `${field.label} must reference a child DocType.`;
          continue;
        }

        for (let rowIndex = 0; rowIndex < rows.length; rowIndex++) {
          const row = rows[rowIndex];
          if (!row || typeof row !== "object" || Array.isArray(row)) {
            nextErrors[field.fieldname] = `Row ${rowIndex + 1} must be an object.`;
            break;
          }
          const rowValues = row as Record<string, unknown>;
          for (const childField of child.definition.fields) {
            if (childField.fieldtype === "Table" || childField.read_only ||
                !isFieldVisible(childField, rowValues)) continue;
            const value = rowValues[childField.fieldname];
            const empty = value === null || value === undefined || value === "" ||
              (typeof value === "string" && value.trim() === "") ||
              (Array.isArray(value) && value.length === 0);
            const errorKey = `${field.fieldname}.${rowIndex}.${childField.fieldname}`;

            if (childField.reqd && empty) {
              nextErrors[errorKey] = `${childField.label} is required.`;
              nextErrors[field.fieldname] ??= `Row ${rowIndex + 1}: ${childField.label} is required.`;
              continue;
            }
            if (empty) continue;

            if (childField.fieldtype === "Int" || childField.fieldtype === "Float" || childField.fieldtype === "Currency") {
              const number = typeof value === "number" ? value : Number(value);
              if (!Number.isFinite(number)) {
                nextErrors[errorKey] = `${childField.label} must be a valid number.`;
              } else if (childField.fieldtype === "Int" && !Number.isInteger(number)) {
                nextErrors[errorKey] = `${childField.label} must be a whole number.`;
              }
            } else if (childField.fieldtype === "JSON" && typeof value === "string") {
              try { JSON.parse(value); } catch {
                nextErrors[errorKey] = `${childField.label} must contain valid JSON.`;
              }
            } else if (childField.fieldtype === "Select") {
              const options = Array.isArray(childField.options)
                ? childField.options.filter((item): item is string => typeof item === "string")
                : typeof childField.options === "string"
                  ? childField.options.split(/\r?\n/).map((item) => item.trim()).filter(Boolean)
                  : [];
              if (options.length && !options.includes(String(value))) {
                nextErrors[errorKey] = `Choose a valid ${childField.label.toLowerCase()} option.`;
              }
            } else if (childField.fieldtype === "Date" && typeof value === "string" &&
                !isValidDateValue(value)) {
              nextErrors[errorKey] = childField.label + " must be a valid date.";
            } else if (childField.fieldtype === "Datetime" && typeof value === "string" &&
                !isValidDatetimeValue(value)) {
              nextErrors[errorKey] = childField.label + " must be a valid date and time.";
            }
          }
        }
        if (Object.keys(nextErrors).some((key) => key.startsWith(`${field.fieldname}.`))) {
          nextErrors[field.fieldname] ??= "One or more child table values need attention.";
        }
      } catch (error) {
        nextErrors[field.fieldname] = getApiErrorMessage(
          error,
          `Could not validate rows in ${field.label}.`,
        );
      }
    }

    setFieldErrors(nextErrors);
    if (Object.keys(nextErrors).length) {
      setValidationFocusVersion((version) => version + 1);
      const firstError = definition.fields.find((field) => nextErrors[field.fieldname]);
      setFeedback({ kind: "error", message: firstError ? nextErrors[firstError.fieldname] : "Please correct the highlighted fields." });
      setBusy(false);
      setBusyAction(null);
      return;
    }

    const writableValues = Object.fromEntries(
      definition.fields
        .filter((field) => !field.read_only)
        .map((field) => [field.fieldname, values[field.fieldname]])
        .filter(([, value]) => value !== undefined),
    );

    try {
      if (isExisting) {
        await updateDocument(activeName, name, writableValues);
        setIsDirty(false);
        setFeedback({ kind: "success", message: "Document saved." });
      } else {
        const createdName = await createDocument(activeName, name, writableValues);
        setDocumentName(createdName);
        setIsExisting(true);
        setIsDirty(false);
        setFeedback({ kind: "success", message: "Document created and saved." });
      }
      void queryClient.invalidateQueries({ queryKey: ["documents", activeName] });
    } catch (error) {
      setFeedback({ kind: "error", message: getApiErrorMessage(error, "Could not save document.") });
    } finally {
      setBusy(false);
      setBusyAction(null);
    }
  }

  async function runLifecycleAction(action: "submit" | "cancel" | "delete") {
    if (busy || !activeName || (!definition?.is_single && !documentName.trim())) return;
    const name = definition?.is_single ? definition.name : documentName.trim();
    if (action === "submit" && isDirty) {
      setFeedback({ kind: "error", message: "Save your changes before submitting this document." });
      return;
    }
    const prompt = action === "delete" && isDirty
      ? "Permanently delete this saved draft and discard your unsaved changes?"
      : action === "submit"
        ? "Submit this document? It will become read-only."
        : action === "cancel"
          ? "Cancel this submitted document?"
          : "Permanently delete this draft document?";
    if (!window.confirm(prompt)) return;

    setBusy(true);
    setBusyAction(action);
    setFeedback(null);
    try {
      if (action === "submit") {
        await submitDocument(activeName, name);
        setDocStatus(1);
        void queryClient.invalidateQueries({ queryKey: ["documents", activeName] });
        setFeedback({ kind: "success", message: "Document submitted." });
      } else if (action === "cancel") {
        await cancelDocument(activeName, name);
        setDocStatus(2);
        void queryClient.invalidateQueries({ queryKey: ["documents", activeName] });
        setFeedback({ kind: "success", message: "Document cancelled." });
      } else {
        await deleteDocument(activeName, name);
        void queryClient.invalidateQueries({ queryKey: ["documents", activeName] });
        setValues(initialValues(definition?.fields ?? [], initialFieldOverrides));
        setDocumentName(definition?.is_single ? definition.name : "");
        setDocStatus(0);
        setIsExisting(false);
        setIsDirty(false);
        setFieldErrors({});
        setFeedback({ kind: "success", message: "Document deleted." });
      }
    } catch (error) {
      setFeedback({ kind: "error", message: getApiErrorMessage(error, `Could not ${action} document.`) });
    } finally {
      setBusy(false);
      setBusyAction(null);
    }
  }

  useEffect(() => {
    if (!validationFocusVersion) return;
    const firstInvalid = formSectionRef.current?.querySelector<HTMLElement>(
      ".erp-inline-form-field-invalid input:not(:disabled), .erp-inline-form-field-invalid select:not(:disabled), .erp-inline-form-field-invalid textarea:not(:disabled), .erp-inline-form-field-invalid button:not(:disabled)",
    );
    firstInvalid?.focus();
  }, [validationFocusVersion]);

  const readOnly = docStatus !== 0;

  return (
    <div className="workspace-page metadata-form-page">
      <WorkspaceHeader
        eyebrow="WORKSPACE / APPLICATION RESOURCES"
        title="Document form"
        description="Create, load and manage documents using their published DocType definition."
        actions={
          <Link to="/documents" search={{ doctype: activeName || undefined }} className="inline-flex items-center gap-1 text-sm font-medium text-[#005fb8] hover:underline">
            Back to documents
          </Link>
        }
      />

      <WorkspaceSection className="workspace-form-panel metadata-form-panel">
        {showDocTypeSelector ? (
          <div className="metadata-form-toolbar">
            <label htmlFor="doctype-selector">DocType</label>
          <select
            id="doctype-selector"
            value={activeName}
            onChange={(event) => {
              if (isDirty && !window.confirm("Discard your unsaved changes and switch DocType?")) return;
              setSelectedName(event.target.value);
              setValues({});
              setDocumentName("");
              setIsExisting(false);
              setDocStatus(0);
              setIsDirty(false);
              setFeedback(null);
            }}
            disabled={docTypesQuery.isLoading || !availableDocTypes.length || busy}
          >
            {availableDocTypes.map((item) => (
              <option key={item.definition.name} value={item.definition.name}>
                {item.definition.name}
              </option>
            ))}
          </select>
            {definitionQuery.data ? (
              <span className="metadata-version">Version {definitionQuery.data.version}</span>
            ) : null}
          </div>
        ) : null}

        {docTypesQuery.isLoading ? (
          <p className="metadata-form-state"><LoaderCircle size={15} className="animate-spin" /> Loading DocTypes…</p>
        ) : docTypesQuery.isError ? (
          <p className="metadata-form-error"><AlertCircle size={15} /> {getApiErrorMessage(docTypesQuery.error, "Could not load DocTypes")}</p>
        ) : availableDocTypes.length === 0 ? (
          <p className="metadata-form-state">No published DocTypes are available.</p>
        ) : definitionQuery.isLoading ? (
          <p className="metadata-form-state"><LoaderCircle size={15} className="animate-spin" /> Loading definition…</p>
        ) : definitionQuery.isError ? (
          <p className="metadata-form-error"><AlertCircle size={15} /> {getApiErrorMessage(definitionQuery.error, "Could not load DocType definition")}</p>
        ) : definition ? (
          <>
            <div className="metadata-form-heading">
              <div>
                <h2><FileText size={16} /> {definition.name}</h2>
                <p>{definition.description || `Module: ${definition.module}`}</p>
              </div>
              <div className="metadata-form-heading-status">
                <span className={`document-status document-status-${docStatus === 1 ? "submitted" : docStatus === 2 ? "cancelled" : "draft"}`}>{statusLabel(docStatus)}</span>
                <span className={`document-save-state${isDirty ? " is-dirty" : ""}`}>
                  {isDirty ? "Unsaved changes" : isExisting ? "Saved" : "New document"}
                </span>
              </div>
            </div>

            {showDocumentList && !definition.is_single ? (
              <DocumentList
                key={activeName}
                doctype={activeName}
                fields={definition.fields}
                onOpen={(name) => {
                  void loadDocument(name);
                }}
              />
            ) : null}

            <div className="metadata-document-actions flex flex-wrap items-end gap-2 border-b border-[#d8d8d8] px-3 py-3">
              <div className="min-w-56 flex-1">
                <label htmlFor="document-name" className="mb-1 block text-xs font-medium text-[#444]">
                  Document name
                </label>
                <Input
                  id="document-name"
                  value={documentName}
                  onChange={(event) => {
                    setDocumentName(event.target.value);
                    setIsDirty(true);
                    setFeedback(null);
                  }}
                  placeholder={
                    definition.naming_rule === "series" ? "Generated automatically when saved" :
                    definition.naming_rule === "field" ? `Generated from ${definition.naming_field ?? "configured field"}` :
                    definition.naming_rule === "hash" ? "Generated automatically when saved" :
                    "Enter document ID"
                  }
                  disabled={busy || isExisting || definition.is_single || ["series", "field", "hash"].includes(definition.naming_rule ?? "")}
                />
              </div>
              {!["series", "field", "hash"].includes(definition.naming_rule ?? "") ? (
                <Button type="button" variant="outline" disabled={busy || !documentName.trim()} onClick={() => void loadDocument()}>
                  {busyAction === "load" ? <LoaderCircle size={14} className="animate-spin" /> : <Search size={14} />}
                  {busyAction === "load" ? "Loading…" : "Load"}
                </Button>
              ) : null}
              {!definition.is_single ? (
                <Button type="button" variant="outline" disabled={busy} onClick={startNewDocument}>
                  <FilePlus2 size={14} /> New
                </Button>
              ) : null}
              {!definition.is_single && !isExisting ? (
                <Button type="button" variant="outline" disabled={busy} onClick={cancelNewDocument}>
                  <Ban size={14} /> Cancel
                </Button>
              ) : null}
              {!readOnly ? (
                <Button type="button" disabled={busy} onClick={saveDocument}>
                  {busyAction === "save" ? <LoaderCircle size={14} className="animate-spin" /> : <Save size={14} />}
                  {busyAction === "save" ? "Saving…" : "Save"}
                </Button>
              ) : null}
              {isExisting && definition.is_submittable && docStatus === 0 ? (
                <Button type="button" disabled={busy} onClick={() => runLifecycleAction("submit")}>
                  {busyAction === "submit" ? <LoaderCircle size={14} className="animate-spin" /> : <Send size={14} />}
                  {busyAction === "submit" ? "Submitting…" : "Submit"}
                </Button>
              ) : null}
              {isExisting && definition.is_submittable && docStatus === 1 ? (
                <Button type="button" variant="outline" disabled={busy} onClick={() => runLifecycleAction("cancel")}>
                  {busyAction === "cancel" ? <LoaderCircle size={14} className="animate-spin" /> : <Ban size={14} />}
                  {busyAction === "cancel" ? "Cancelling…" : "Cancel"}
                </Button>
              ) : null}
              {isExisting && docStatus === 0 ? (
                <Button type="button" variant="destructive" disabled={busy} onClick={() => runLifecycleAction("delete")}>
                  {busyAction === "delete" ? <LoaderCircle size={14} className="animate-spin" /> : <Trash2 size={14} />}
                  {busyAction === "delete" ? "Deleting…" : "Delete"}
                </Button>
              ) : null}
            </div>

            <section ref={formSectionRef} className="metadata-form-section" aria-labelledby="document-details-heading">
              <header className="metadata-form-section-heading">
                <div>
                  <h3 id="document-details-heading">Document Details</h3>
                  <p>Enter and review the information for this document.</p>
                </div>
              </header>
              <div className="inline-document-grid">
                {fields.filter((field) => isFieldVisible(definition.fields.find((item) => item.fieldname === field.fieldname)!, values)).map((field) => (
                  <InlineFormField
                    key={field.fieldname}
                    label={field.label}
                    required={field.required}
                    error={fieldErrors[field.fieldname]}
                    className={field.fieldtype === "SmallText" || field.fieldtype === "Text" || field.fieldtype === "JSON" || field.fieldtype === "Table"
                      ? "inline-document-wide"
                      : undefined}
                  >
                    <FieldRenderer
                      field={field}
                      value={values[field.fieldname]}
                      linkTarget={field.fieldtype === "DynamicLink" && typeof field.options === "string"
                        ? String(values[field.options] ?? "")
                        : undefined}
                      onChange={(value) => updateValue(field.fieldname, value)}
                      disabled={readOnly || busy}
                      error={fieldErrors[field.fieldname]}
                      rowErrors={Object.fromEntries(
                        Object.entries(fieldErrors)
                          .filter(([key]) => key.startsWith(`${field.fieldname}.`))
                          .map(([key, message]) => [key.slice(field.fieldname.length + 1), message]),
                      )}
                      linkSearch={async (doctype, query, limit) => {
                        if (activeName === "Account" && field.fieldname === "parent_account" && doctype === "Account") {
                          const company = String(values.company ?? "").trim();
                          if (!company) return [];
                          const result = await listDocuments("Account", {
                            filters: { company__eq: company },
                            search: query,
                            sortBy: "name",
                            sortOrder: "asc",
                            limit: 500,
                          });
                          return result.items
                            .filter((account) => isGroupAccount(account.values.is_group))
                            .slice(0, limit)
                            .map((account) => ({
                              value: account.name,
                              label: String(account.values.account_name ?? account.name),
                              description: String(account.values.account_number ?? ""),
                            }));
                        }
                        return searchLinkOptions(doctype, query, limit);
                      }}
                    />
                  </InlineFormField>
                ))}
              </div>
            </section>
            {feedback ? (
              <p className={`metadata-form-feedback metadata-form-feedback-${feedback.kind}`} role="status">
                {feedback.kind === "error" ? <AlertCircle size={14} /> : <Check size={14} />}
                {feedback.message}
              </p>
            ) : null}
            <p className="metadata-form-note">
              {isExisting
                ? `Document ${documentName} · Revision is managed by the server.`
                : definition.is_single
                  ? "Single DocType · Complete the settings and save."
                  : definition.naming_rule === "series"
                  ? "New document · The document number will be generated automatically when saved."
                  : definition.naming_rule === "field"
                    ? `New document · The document name will be taken from ${definition.naming_field ?? "the configured field"}.`
                    : definition.naming_rule === "hash"
                      ? "New document · A unique document ID will be generated automatically when saved."
                      : "New document · Enter a document name, complete the required fields and save."}
            </p>
          </>
        ) : null}
      </WorkspaceSection>
    </div>
  );
}

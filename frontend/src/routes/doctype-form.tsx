import { useEffect, useMemo, useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { AlertCircle, FileText, LoaderCircle } from "lucide-react";

import { getDocType, listDocTypes, searchLinkOptions } from "../api";
import type { DocTypeFieldDefinition } from "../api";
import { FieldRenderer, type DocField } from "../components/fields";
import { InlineFormField } from "../components/ui/inline-form-field";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/doctype-form")({
  component: DocTypeFormPage,
});

const supportedFieldTypes = new Set<DocField["fieldtype"]>([
  "Data", "SmallText", "Text", "Link", "Date", "Select", "Table",
  "Int", "Float", "Currency", "Check", "Datetime", "JSON",
]);

function toDocField(field: DocTypeFieldDefinition): DocField {
  const isSupported = supportedFieldTypes.has(field.fieldtype as DocField["fieldtype"]);
  const options = Array.isArray(field.options)
    ? field.options.filter((item): item is string => typeof item === "string")
    : typeof field.options === "string" && field.fieldtype === "Select"
      ? field.options.split(/\r?\n/).map((item) => item.trim()).filter(Boolean)
      : typeof field.options === "string" && (field.fieldtype === "Link" || field.fieldtype === "Table")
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
    precision: field.precision ?? undefined,
  };
}

function initialFieldValue(field: DocTypeFieldDefinition): unknown {
  if (field.default !== undefined && field.default !== null) {
    return field.default;
  }
  if (field.fieldtype === "Check") return false;
  if (field.fieldtype === "Table") return [];
  if (field.fieldtype === "JSON") return {};
  return "";
}

function DocTypeFormPage() {
  const [selectedName, setSelectedName] = useState("");
  const [values, setValues] = useState<Record<string, unknown>>({});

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

  const activeName = selectedName || availableDocTypes[0]?.definition.name || "";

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
    if (!definition) return;
    setValues(Object.fromEntries(
      definition.fields.map((field) => [field.fieldname, initialFieldValue(field)]),
    ));
  }, [definitionQuery.data?.checksum]);

  function updateValue(fieldname: string, value: unknown) {
    setValues((current) => ({ ...current, [fieldname]: value }));
  }

  return (
    <div className="workspace-page metadata-form-page">
      <WorkspaceHeader
        eyebrow="WORKSPACE / APPLICATION RESOURCES"
        title="DocType form"
        description="A document form rendered from the published DocType definition."
      />

      <WorkspaceSection className="workspace-form-panel metadata-form-panel">
        <div className="metadata-form-toolbar">
          <label htmlFor="doctype-selector">DocType</label>
          <select
            id="doctype-selector"
            value={activeName}
            onChange={(event) => {
              setSelectedName(event.target.value);
              setValues({});
            }}
            disabled={docTypesQuery.isLoading || !availableDocTypes.length}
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

        {docTypesQuery.isLoading ? (
          <p className="metadata-form-state"><LoaderCircle size={15} className="animate-spin" /> Loading DocTypes…</p>
        ) : docTypesQuery.isError ? (
          <p className="metadata-form-error"><AlertCircle size={15} /> {docTypesQuery.error.message}</p>
        ) : availableDocTypes.length === 0 ? (
          <p className="metadata-form-state">No published DocTypes are available.</p>
        ) : definitionQuery.isLoading ? (
          <p className="metadata-form-state"><LoaderCircle size={15} className="animate-spin" /> Loading definition…</p>
        ) : definitionQuery.isError ? (
          <p className="metadata-form-error"><AlertCircle size={15} /> {definitionQuery.error.message}</p>
        ) : definition ? (
          <>
            <div className="metadata-form-heading">
              <div>
                <h2><FileText size={16} /> {definition.name}</h2>
                <p>{definition.description || `Module: ${definition.module}`}</p>
              </div>
              <span>{fields.length} fields</span>
            </div>
            <div className="inline-document-grid">
              {fields.map((field) => (
                <InlineFormField
                  key={field.fieldname}
                  label={field.label}
                  required={field.required}
                  className={field.fieldtype === "SmallText" || field.fieldtype === "Text" || field.fieldtype === "JSON" || field.fieldtype === "Table"
                    ? "inline-document-wide"
                    : undefined}
                >
                  <FieldRenderer
                    field={field}
                    value={values[field.fieldname]}
                    onChange={(value) => updateValue(field.fieldname, value)}
                    linkSearch={searchLinkOptions}
                  />
                </InlineFormField>
              ))}
            </div>
            <p className="metadata-form-note">
              Preview only. Values are held locally and are not saved as a document.
            </p>
          </>
        ) : null}
      </WorkspaceSection>
    </div>
  );
}

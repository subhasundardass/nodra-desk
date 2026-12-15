import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";

import { FieldRenderer, type DocField, type TableColumn } from "../components/fields";
import { InlineFormField } from "../components/ui/inline-form-field";
import { WorkspaceFormLayout, WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";
import { Toolbar, type ToolbarAction } from "../components/ui/toolbar";
import { Check, RotateCcw, Save, X } from "lucide-react";

export const Route = createFileRoute("/form")({ component: InlineDocumentFormPage });

const customerOptions = [
  { value: "CUST-0001", label: "North Bengal Traders", description: "Siliguri · West Bengal" },
  { value: "CUST-0002", label: "Himalayan Tea Co.", description: "Darjeeling · West Bengal" },
  { value: "CUST-0003", label: "Eastern Exports", description: "Kolkata · West Bengal" },
];

const fields: DocField[] = [
  { fieldname: "document_no", label: "Document number", fieldtype: "Data", required: true, readOnly: true },
  { fieldname: "customer", label: "Customer", fieldtype: "Link", required: true, description: "Select a customer account." },
  { fieldname: "posting_date", label: "Posting date", fieldtype: "Date", required: true },
  { fieldname: "status", label: "Status", fieldtype: "Select", options: ["Draft", "Confirmed", "Cancelled"] },
  { fieldname: "number_of_bags", label: "Number of bags", fieldtype: "Int" },
  { fieldname: "net_weight", label: "Net weight (kg)", fieldtype: "Float", precision: 3 },
  { fieldname: "total_amount", label: "Total amount", fieldtype: "Currency", precision: 2, currencySymbol: "₹" },
  { fieldname: "remarks", label: "Remarks", fieldtype: "SmallText", rows: 2 },
  { fieldname: "active", label: "Active", fieldtype: "Check" },
];

const itemColumns: TableColumn[] = [
  { key: "description", label: "Description" },
  { key: "quantity", label: "Quantity", type: "number", width: 120, step: "1" },
  { key: "rate", label: "Rate (₹)", type: "number", width: 140, step: "0.01" },
];

const initialValues: Record<string, unknown> = {
  document_no: "DOC-2026-0001",
  customer: "CUST-0001",
  posting_date: "2026-12-14",
  status: "Draft",
  number_of_bags: "125",
  net_weight: "125.375",
  total_amount: "18500.00",
  remarks: "Sample document for the inline ERP form layout.",
  active: true,
  items: [
    { description: "Assorted tea lots", quantity: "25", rate: "740.00" },
    { description: "Packing and handling", quantity: "1", rate: "250.00" },
  ],
};

function InlineDocumentFormPage() {
  const [values, setValues] = useState(initialValues);
  const [message, setMessage] = useState("");

  function updateValue(fieldname: string, value: unknown) {
    setValues((current) => ({ ...current, [fieldname]: value }));
    setMessage("");
  }

  const actions: ToolbarAction[] = [
    { id: "save", label: "Save", icon: Save, group: "document", onClick: () => setMessage("Sample form values are ready. No document has been saved.") },
    { id: "reset", label: "Reset", icon: RotateCcw, group: "document", onClick: () => { setValues(initialValues); setMessage(""); } },
    { id: "cancel", label: "Cancel", icon: X, group: "document", onClick: () => { setValues(initialValues); setMessage("Form reset."); } },
  ];

  return (
    <WorkspaceFormLayout
      header={<WorkspaceHeader
        eyebrow="WORKSPACE / DOCUMENTS"
        title="Document form"
        description="Example document layout using the reusable inline form field component."
        actions={<Toolbar actions={actions} />}
      />}
    >
      <div className="workspace-page inline-document-page">
      <div className="form-catalogue-note">
        <strong>Inline ERP form</strong>
        <span>Label on the left · Field control on the right · Sample data only</span>
      </div>

      <WorkspaceSection className="workspace-form-panel inline-document-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2>Document details</h2>
            <p>Basic information and transaction values.</p>
          </div>
          <span className="document-status">Draft</span>
        </div>
        <div className="inline-document-grid">
          {fields.map((field) => (
            <InlineFormField
              key={field.fieldname}
              label={field.label}
              required={field.required}
              hint={field.description}
              className={field.fieldtype === "SmallText" ? "inline-document-wide" : undefined}
            >
              <FieldRenderer
                field={field}
                value={values[field.fieldname]}
                onChange={(value) => updateValue(field.fieldname, value)}
                linkOptions={field.fieldtype === "Link" ? customerOptions : undefined}
              />
            </InlineFormField>
          ))}
        </div>
      </WorkspaceSection>

      <WorkspaceSection className="workspace-form-panel inline-document-panel">
        <div className="workspace-panel-heading">
          <div>
            <h2>Items</h2>
            <p>Editable child rows using the existing Table field.</p>
          </div>
        </div>
        <InlineFormField label="Document items" labelWidth={128}>
          <FieldRenderer
            field={{ fieldname: "items", label: "Document items", fieldtype: "Table" }}
            value={values.items}
            onChange={(value) => updateValue("items", value)}
            tableColumns={itemColumns}
          />
        </InlineFormField>
      </WorkspaceSection>

      {message ? (
        <p className="inline-document-feedback" role="status">
          <Check size={14} /> {message}
        </p>
      ) : null}
      <div className="workspace-status-line">
        <span>New document · Draft</span>
        <span>Inline field layout</span>
      </div>
      </div>
    </WorkspaceFormLayout>
  );
}

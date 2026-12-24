import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { FormField } from "../components/ui/form-field";
import { InlineFormField } from "../components/ui/inline-form-field";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";
import {
  FieldRenderer,
  type DocField,
  type TableColumn,
} from "../components/fields";

export const Route = createFileRoute("/form-components")({
  component: FormComponentsPage,
});

const customerOptions = [
  {
    value: "CUST-0001",
    label: "North Bengal Traders",
    description: "Siliguri · West Bengal",
  },
  {
    value: "CUST-0002",
    label: "Himalayan Tea Co.",
    description: "Darjeeling · West Bengal",
  },
  {
    value: "CUST-0003",
    label: "Eastern Exports",
    description: "Kolkata · West Bengal",
  },
  {
    value: "CUST-0004",
    label: "Dooars Leaf Trading",
    description: "Jalpaiguri · West Bengal",
  },
  {
    value: "CUST-0005",
    label: "Assam Valley Suppliers",
    description: "Guwahati · Assam",
  },
  {
    value: "CUST-0006",
    label: "Mountain View Enterprises",
    description: "Gangtok · Sikkim",
  },
  {
    value: "CUST-0007",
    label: "Bengal Tea Brokers",
    description: "Siliguri · West Bengal",
  },
  {
    value: "CUST-0008",
    label: "Greenfield Commodities",
    description: "Kolkata · West Bengal",
  },
  {
    value: "CUST-0009",
    label: "Terai Agro Products",
    description: "Naxalbari · West Bengal",
  },
  {
    value: "CUST-0010",
    label: "North East Distributors",
    description: "Shillong · Meghalaya",
  },
  {
    value: "CUST-0011",
    label: "Sunrise Tea Company",
    description: "Dibrugarh · Assam",
  },
  {
    value: "CUST-0012",
    label: "Everest Trading House",
    description: "Kalimpong · West Bengal",
  },
  {
    value: "CUST-0013",
    label: "Brahmaputra Exim",
    description: "Guwahati · Assam",
  },
  {
    value: "CUST-0014",
    label: "Doars Tea Marketing",
    description: "Alipurduar · West Bengal",
  },
  {
    value: "CUST-0015",
    label: "Eastern Hills Corporation",
    description: "Agartala · Tripura",
  },
  {
    value: "CUST-0016",
    label: "Golden Tips Wholesale",
    description: "Siliguri · West Bengal",
  },
  {
    value: "CUST-0017",
    label: "Valley Fresh Traders",
    description: "Jorhat · Assam",
  },
  {
    value: "CUST-0018",
    label: "Blue Mountain Exports",
    description: "Kolkata · West Bengal",
  },
  {
    value: "CUST-0019",
    label: "Terai Commercial Co.",
    description: "Bagdogra · West Bengal",
  },
  {
    value: "CUST-0020",
    label: "Eastern Frontier Trading",
    description: "Itanagar · Arunachal Pradesh",
  },
];
const textFields: DocField[] = [
  {
    fieldname: "document_number",
    label: "Document number",
    fieldtype: "Data",
    required: true,
    description: "Single-line text value.",
    maxLength: 140,
  },
  {
    fieldname: "address",
    label: "Address",
    fieldtype: "SmallText",
    description: "Short multiline text.",
  },
  {
    fieldname: "description",
    label: "Description",
    fieldtype: "Text",
    description: "Long-form text content.",
    rows: 4,
  },
  {
    fieldname: "customer",
    label: "Customer",
    fieldtype: "Link",
    required: true,
    description: "Links to another DocType: Customer.",
  },
  {
    fieldname: "workflow_state",
    label: "Workflow state",
    fieldtype: "Select",
    required: true,
    description: "Choices come from field options.",
    options: ["Draft", "Confirmed", "Cancelled"],
  },
  {
    fieldname: "posting_date",
    label: "Posting date",
    fieldtype: "Date",
    required: true,
  },
];
const numericFields: DocField[] = [
  {
    fieldname: "number_of_bags",
    label: "Number of bags",
    fieldtype: "Int",
    description: "Whole number.",
  },
  {
    fieldname: "net_weight",
    label: "Net weight (kg)",
    fieldtype: "Float",
    precision: 3,
    description: "Precision: 3 decimal places.",
  },
  {
    fieldname: "invoice_amount",
    label: "Invoice amount",
    fieldtype: "Currency",
    precision: 2,
    currencySymbol: "₹",
    description: "Currency · Precision: 2.",
  },
  {
    fieldname: "active",
    label: "Active record",
    fieldtype: "Check",
    description: "Boolean true / false.",
  },
];
const otherFields: DocField[] = [
  {
    fieldname: "scheduled_at",
    label: "Scheduled at",
    fieldtype: "Datetime",
    description: "Local date and time.",
  },
  {
    fieldname: "additional_data",
    label: "Additional data",
    fieldtype: "JSON",
    description: "Structured JSON value.",
    rows: 5,
  },
];
const tableColumns: TableColumn[] = [
  { key: "item", label: "Item / lot" },
  { key: "quantity", label: "Quantity", type: "number", width: 140, step: "1" },
  { key: "rate", label: "Rate (₹)", type: "number", width: 160, step: "0.01" },
];

function Sample({
  field,
  value,
  onChange,
}: {
  field: DocField;
  value: unknown;
  onChange: (value: unknown) => void;
}) {
  return (
    <div className="field-sample">
      <div className="field-sample-meta">
        <code>{field.fieldtype}</code>
      </div>
      {field.fieldtype === "Text" || field.fieldtype === "JSON" ? (
        <FormField
          label={field.label}
          required={field.required}
          hint={field.description}
        >
          <FieldRenderer
            field={field}
            value={value}
            onChange={onChange}
            linkOptions={field.fieldtype === "Link" ? customerOptions : undefined}
          />
        </FormField>
      ) : (
        <InlineFormField
          label={field.label}
          required={field.required}
          hint={field.description}
          labelWidth={112}
        >
          <FieldRenderer
            field={field}
            value={value}
            onChange={onChange}
            linkOptions={field.fieldtype === "Link" ? customerOptions : undefined}
          />
        </InlineFormField>
      )}
    </div>
  );
}
function FormComponentsPage() {
  const [values, setValues] = useState<Record<string, unknown>>({
    document_number: "NODRA-2026-001",
    address: "12 Hill Cart Road, Siliguri",
    description:
      "This is a longer description field. It supports multiple lines of text for notes and business details.",
    customer: "CUST-0001",
    workflow_state: "Confirmed",
    posting_date: "2026-12-14",
    number_of_bags: "125",
    net_weight: "125.375",
    invoice_amount: "18500.00",
    active: true,
    scheduled_at: "2026-12-14T14:30",
    additional_data: '{\n  "source": "desktop",\n  "verified": true\n}',
    items: [
      { item: "Tea lot A-104", quantity: "25", rate: "740.00" },
      { item: "Tea lot B-208", quantity: "18", rate: "825.00" },
    ],
  });
  const setValue = (name: string, value: unknown) =>
    setValues((current) => ({ ...current, [name]: value }));
  return (
    <div className="workspace-page form-components-page">
      <WorkspaceHeader
        eyebrow="DEVELOPER TOOLS / UI CATALOGUE"
        title="Form components"
        description="Field control reference for the supported Nodra DocField types."
      />
      <div className="form-catalogue-note">
        <strong>DocField control catalogue</strong>
        <span>
          Interactive examples · Sample values only · No document is saved
        </span>
      </div>
      <WorkspaceSection className="form-catalogue-section">
        <header className="form-catalogue-heading">
          <div>
            <h2>Text and selection</h2>
            <p>String, multiline, relationship and choice fields.</p>
          </div>
          <span>6 field types</span>
        </header>
        <div className="form-catalogue-grid">
          {textFields.map((field) => (
            <Sample
              key={field.fieldname}
              field={field}
              value={values[field.fieldname]}
              onChange={(v) => setValue(field.fieldname, v)}
            />
          ))}
        </div>
      </WorkspaceSection>
      <WorkspaceSection className="form-catalogue-section">
        <header className="form-catalogue-heading">
          <div>
            <h2>Numeric and state</h2>
            <p>Integer, decimal precision, currency and boolean controls.</p>
          </div>
          <span>4 field types</span>
        </header>
        <div className="form-catalogue-grid form-catalogue-grid-four">
          {numericFields.map((field) => (
            <Sample
              key={field.fieldname}
              field={field}
              value={values[field.fieldname]}
              onChange={(v) => setValue(field.fieldname, v)}
            />
          ))}
        </div>
      </WorkspaceSection>
      <WorkspaceSection className="form-catalogue-section">
        <header className="form-catalogue-heading">
          <div>
            <h2>Date, time and structured data</h2>
            <p>Date-time values and JSON content.</p>
          </div>
          <span>2 field types</span>
        </header>
        <div className="form-catalogue-grid form-catalogue-grid-two">
          {otherFields.map((field) => (
            <Sample
              key={field.fieldname}
              field={field}
              value={values[field.fieldname]}
              onChange={(v) => setValue(field.fieldname, v)}
            />
          ))}
        </div>
      </WorkspaceSection>
      <WorkspaceSection className="form-catalogue-section form-catalogue-table-section">
        <header className="form-catalogue-heading">
          <div>
            <h2>Child table</h2>
            <p>Table fields render a collection of child DocType rows.</p>
          </div>
          <span>Table</span>
        </header>
        <div className="p-2">
          <FormField
            label="Invoice items"
            hint="Sample child table · SalesInvoiceItem"
          >
            <FieldRenderer
              field={{
                fieldname: "items",
                label: "Invoice items",
                fieldtype: "Table",
              }}
              value={values.items}
              onChange={(v) => setValue("items", v)}
              tableColumns={tableColumns}
            />
          </FormField>
        </div>
      </WorkspaceSection>
      <div className="form-catalogue-footer">
        13 supported DocField types · Metadata contract reference
      </div>
    </div>
  );
}

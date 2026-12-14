import { useState, type ReactNode } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { Plus, Trash2 } from "lucide-react";

import { Button } from "../components/ui/button";
import { FormField } from "../components/ui/form-field";
import { Input } from "../components/ui/input";
import { LinkField, type LinkOption } from "../components/ui/link-field";
import { WorkspaceHeader, WorkspaceSection } from "../components/ui/workspace";

export const Route = createFileRoute("/form-components")({
  component: FormComponentsPage,
});

type InvoiceRow = { id: number; item: string; quantity: string; rate: string };

const customerOptions: LinkOption[] = [
  { value: "CUST-0001", label: "North Bengal Traders", description: "Siliguri · West Bengal" },
  { value: "CUST-0002", label: "Himalayan Tea Co.", description: "Darjeeling · West Bengal" },
  { value: "CUST-0003", label: "Eastern Exports", description: "Kolkata · West Bengal" },
  { value: "CUST-0004", label: "Dooars Leaf Trading", description: "Jalpaiguri · West Bengal" },
  { value: "CUST-0005", label: "Assam Valley Suppliers", description: "Guwahati · Assam" },
  { value: "CUST-0006", label: "Mountain View Enterprises", description: "Gangtok · Sikkim" },
  { value: "CUST-0007", label: "Bengal Tea Brokers", description: "Siliguri · West Bengal" },
  { value: "CUST-0008", label: "Greenfield Commodities", description: "Kolkata · West Bengal" },
  { value: "CUST-0009", label: "Terai Agro Products", description: "Naxalbari · West Bengal" },
  { value: "CUST-0010", label: "North East Distributors", description: "Shillong · Meghalaya" },
  { value: "CUST-0011", label: "Sunrise Tea Company", description: "Dibrugarh · Assam" },
  { value: "CUST-0012", label: "Everest Trading House", description: "Kalimpong · West Bengal" },
  { value: "CUST-0013", label: "Brahmaputra Exim", description: "Guwahati · Assam" },
  { value: "CUST-0014", label: "Doars Tea Marketing", description: "Alipurduar · West Bengal" },
  { value: "CUST-0015", label: "Eastern Hills Corporation", description: "Agartala · Tripura" },
  { value: "CUST-0016", label: "Golden Tips Wholesale", description: "Siliguri · West Bengal" },
  { value: "CUST-0017", label: "Valley Fresh Traders", description: "Jorhat · Assam" },
  { value: "CUST-0018", label: "Blue Mountain Exports", description: "Kolkata · West Bengal" },
  { value: "CUST-0019", label: "Terai Commercial Co.", description: "Bagdogra · West Bengal" },
  { value: "CUST-0020", label: "Eastern Frontier Trading", description: "Itanagar · Arunachal Pradesh" },
];

function FieldSample({ type, children }: { type: string; children: ReactNode }) {
  return (
    <div className="field-sample">
      <div className="field-sample-meta"><code>{type}</code></div>
      {children}
    </div>
  );
}

function FormComponentsPage() {
  const [data, setData] = useState("NODRA-2026-001");
  const [smallText, setSmallText] = useState("12 Hill Cart Road, Siliguri");
  const [text, setText] = useState("This is a longer description field. It supports multiple lines of text for notes and business details.");
  const [link, setLink] = useState("CUST-0001");
  const [date, setDate] = useState("2026-12-14");
  const [select, setSelect] = useState("Confirmed");
  const [integer, setInteger] = useState("125");
  const [float, setFloat] = useState("125.375");
  const [currency, setCurrency] = useState("18500.00");
  const [checked, setChecked] = useState(true);
  const [datetime, setDatetime] = useState("2026-12-14T14:30");
  const [json, setJson] = useState('{\n  "source": "desktop",\n  "verified": true\n}');
  const [rows, setRows] = useState<InvoiceRow[]>([
    { id: 1, item: "Tea lot A-104", quantity: "25", rate: "740.00" },
    { id: 2, item: "Tea lot B-208", quantity: "18", rate: "825.00" },
  ]);

  function addRow() {
    setRows((current) => [...current, { id: Math.max(0, ...current.map((row) => row.id)) + 1, item: "", quantity: "1", rate: "0.00" }]);
  }
  function updateRow(id: number, key: keyof Omit<InvoiceRow, "id">, value: string) {
    setRows((current) => current.map((row) => row.id === id ? { ...row, [key]: value } : row));
  }

  return (
    <div className="workspace-page form-components-page">
      <WorkspaceHeader
        eyebrow="DEVELOPER TOOLS / UI CATALOGUE"
        title="Form components"
        description="Field control reference for the supported Nodra DocField types."
      />

      <div className="form-catalogue-note">
        <strong>DocField control catalogue</strong>
        <span>Interactive examples · Sample values only · No document is saved</span>
      </div>

      <WorkspaceSection className="form-catalogue-section">
        <header className="form-catalogue-heading">
          <div><h2>Text and selection</h2><p>String, multiline, relationship and choice fields.</p></div>
          <span>6 field types</span>
        </header>
        <div className="form-catalogue-grid">
          <FieldSample type="Data">
            <FormField label="Document number" required hint="Single-line text value.">
              <Input value={data} onChange={(event) => setData(event.target.value)} maxLength={140} />
            </FormField>
          </FieldSample>
          <FieldSample type="SmallText">
            <FormField label="Address" hint="Short multiline text.">
              <textarea className="erp-textarea erp-textarea-small" rows={2} value={smallText} onChange={(event) => setSmallText(event.target.value)} />
            </FormField>
          </FieldSample>
          <FieldSample type="Text">
            <FormField label="Description" hint="Long-form text content.">
              <textarea className="erp-textarea" rows={4} value={text} onChange={(event) => setText(event.target.value)} />
            </FormField>
          </FieldSample>
          <FieldSample type="Link">
            <FormField label="Customer" required hint="Links to another DocType: Customer.">
              <LinkField options={customerOptions} value={link} onChange={setLink} placeholder="Search customers..." emptyMessage="No matching customers" />
            </FormField>
          </FieldSample>
          <FieldSample type="Select">
            <FormField label="Workflow state" required hint="Choices come from the field options.">
              <select className="erp-native-control" value={select} onChange={(event) => setSelect(event.target.value)}>
                <option>Draft</option><option>Confirmed</option><option>Cancelled</option>
              </select>
            </FormField>
          </FieldSample>
          <FieldSample type="Date">
            <FormField label="Posting date" required>
              <Input type="date" value={date} onChange={(event) => setDate(event.target.value)} />
            </FormField>
          </FieldSample>
        </div>
      </WorkspaceSection>

      <WorkspaceSection className="form-catalogue-section">
        <header className="form-catalogue-heading">
          <div><h2>Numeric and state</h2><p>Integer, decimal precision, currency and boolean controls.</p></div>
          <span>4 field types</span>
        </header>
        <div className="form-catalogue-grid form-catalogue-grid-four">
          <FieldSample type="Int">
            <FormField label="Number of bags" hint="Whole number.">
              <Input type="number" step="1" value={integer} onChange={(event) => setInteger(event.target.value)} />
            </FormField>
          </FieldSample>
          <FieldSample type="Float">
            <FormField label="Net weight (kg)" hint="Precision: 3 decimal places.">
              <Input type="number" step="0.001" value={float} onChange={(event) => setFloat(event.target.value)} />
            </FormField>
          </FieldSample>
          <FieldSample type="Currency">
            <FormField label="Invoice amount" hint="Currency · Precision: 2.">
              <div className="erp-currency-control"><span>₹</span><Input type="number" step="0.01" value={currency} onChange={(event) => setCurrency(event.target.value)} /></div>
            </FormField>
          </FieldSample>
          <FieldSample type="Check">
            <FormField label="Active record" hint="Boolean true / false.">
              <label className="erp-check-control"><input type="checkbox" checked={checked} onChange={(event) => setChecked(event.target.checked)} /><span>{checked ? "Enabled" : "Disabled"}</span></label>
            </FormField>
          </FieldSample>
        </div>
      </WorkspaceSection>

      <WorkspaceSection className="form-catalogue-section">
        <header className="form-catalogue-heading">
          <div><h2>Date, time and structured data</h2><p>Date-time values and JSON content.</p></div>
          <span>2 field types</span>
        </header>
        <div className="form-catalogue-grid form-catalogue-grid-two">
          <FieldSample type="Datetime">
            <FormField label="Scheduled at" hint="Local date and time.">
              <Input type="datetime-local" value={datetime} onChange={(event) => setDatetime(event.target.value)} />
            </FormField>
          </FieldSample>
          <FieldSample type="JSON">
            <FormField label="Additional data" hint="Structured JSON value.">
              <textarea className="erp-textarea erp-json-textarea" rows={5} spellCheck={false} value={json} onChange={(event) => setJson(event.target.value)} />
            </FormField>
          </FieldSample>
        </div>
      </WorkspaceSection>

      <WorkspaceSection className="form-catalogue-section form-catalogue-table-section">
        <header className="form-catalogue-heading">
          <div><h2>Child table</h2><p>Table fields render a collection of child DocType rows.</p></div>
          <div className="form-catalogue-heading-actions"><span>Table</span><Button type="button" size="sm" onClick={addRow}><Plus size={13} /> Add row</Button></div>
        </header>
        <div className="form-catalogue-table-wrap">
          <table className="form-catalogue-table">
            <thead><tr><th style={{ width: 42 }}>#</th><th>Item / lot</th><th style={{ width: 140 }}>Quantity</th><th style={{ width: 160 }}>Rate (₹)</th><th style={{ width: 42 }} /></tr></thead>
            <tbody>
              {rows.map((row, index) => (
                <tr key={row.id}>
                  <td className="form-catalogue-row-number">{index + 1}</td>
                  <td><Input aria-label="Item or lot" value={row.item} onChange={(event) => updateRow(row.id, "item", event.target.value)} /></td>
                  <td><Input aria-label="Quantity" type="number" step="1" value={row.quantity} onChange={(event) => updateRow(row.id, "quantity", event.target.value)} /></td>
                  <td><Input aria-label="Rate" type="number" step="0.01" value={row.rate} onChange={(event) => updateRow(row.id, "rate", event.target.value)} /></td>
                  <td><Button type="button" variant="ghost" size="icon" aria-label="Remove row" disabled={rows.length === 1} onClick={() => setRows((current) => current.filter((item) => item.id !== row.id))}><Trash2 size={13} /></Button></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <footer className="form-catalogue-table-footer"><span>{rows.length} rows</span><strong>Sample child table · SalesInvoiceItem</strong></footer>
      </WorkspaceSection>

      <div className="form-catalogue-footer">13 supported DocField types · Metadata contract reference</div>
    </div>
  );
}

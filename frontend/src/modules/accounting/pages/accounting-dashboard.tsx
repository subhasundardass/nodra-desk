import { BookOpen, Calculator, FileText, Landmark } from "lucide-react";
import { WorkspaceHeader } from "../../../components/ui/workspace";

const accountingAreas = [
  {
    title: "Chart of accounts",
    description: "Define the ledger accounts used to classify business transactions.",
    icon: BookOpen,
  },
  {
    title: "Journal entries",
    description: "Record and review balanced accounting entries.",
    icon: FileText,
  },
  {
    title: "General ledger",
    description: "Review account-wise postings and balances.",
    icon: Landmark,
  },
  {
    title: "Invoices",
    description: "Manage sales and purchase accounting documents.",
    icon: Calculator,
  },
];

export function AccountingDashboardPage() {
  return (
    <div className="page-stack">
      <WorkspaceHeader
        eyebrow="ACCOUNTING"
        title="Accounting"
        description="Manage your financial records, ledgers and accounting documents."
      />

      <section className="welcome-panel">
        <div className="welcome-copy">
          <span className="welcome-kicker">ACCOUNTING MODULE</span>
          <h2>Your financial workspace starts here.</h2>
          <p>
            The Accounting module is now registered independently from Nodra
            Desk system screens. Its accounting workflows will be added in
            focused steps.
          </p>
        </div>
        <div className="welcome-art" aria-hidden="true">
          <div className="art-window">
            <span />
            <span />
            <span />
            <div className="art-line long" />
            <div className="art-line" />
            <div className="art-grid">
              <i />
              <i />
              <i />
              <i />
            </div>
          </div>
        </div>
      </section>

      <section className="section-block">
        <div className="section-heading">
          <div>
            <p className="eyebrow">ACCOUNTING AREAS</p>
            <h2>Module overview</h2>
          </div>
        </div>

        <div className="workspace-grid">
          {accountingAreas.map(({ title, description, icon: Icon }) => (
            <article className="workspace-tile" key={title}>
              <span className="tile-icon resource-icon" aria-hidden="true">
                <Icon size={18} strokeWidth={1.8} />
              </span>
              <h3>{title}</h3>
              <p>{description}</p>
              <span className="tile-link accounting-coming-soon">
                Foundation planned
              </span>
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}

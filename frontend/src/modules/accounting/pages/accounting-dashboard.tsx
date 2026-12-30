import {
  ArrowDownLeft,
  ArrowUpRight,
  BookOpen,
  FileText,
  Landmark,
  Scale,
  Wallet,
} from "lucide-react";
import { WorkspaceHeader } from "../../../components/ui/workspace";

const summaryItems = [
  {
    label: "Receivables",
    description: "Outstanding customer balances",
    icon: ArrowDownLeft,
  },
  {
    label: "Payables",
    description: "Outstanding supplier balances",
    icon: ArrowUpRight,
  },
  {
    label: "Cash and bank",
    description: "Available account balances",
    icon: Wallet,
  },
  {
    label: "Net position",
    description: "Assets less liabilities",
    icon: Scale,
  },
];

const accountingAreas = [
  {
    title: "Chart of accounts",
    description: "Set up the ledger accounts used to classify financial transactions.",
    icon: BookOpen,
  },
  {
    title: "Journal entries",
    description: "Record adjustments and other balanced accounting entries.",
    icon: FileText,
  },
  {
    title: "General ledger",
    description: "Review account-wise postings and running balances.",
    icon: Landmark,
  },
];

export function AccountingDashboardPage() {
  return (
    <div className="page-stack">
      <WorkspaceHeader
        eyebrow="ACCOUNTING"
        title="Accounting"
        description="A central view of your financial position, transactions and ledgers."
      />

      <section className="welcome-panel">
        <div className="welcome-copy">
          <span className="welcome-kicker">FINANCIAL WORKSPACE</span>
          <h2>Keep your business accounts in one place.</h2>
          <p>
            Set up your chart of accounts, record journal entries and review
            ledger activity as the accounting workflows become available.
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
            <p className="eyebrow">FINANCIAL SUMMARY</p>
            <h2>Account overview</h2>
          </div>
        </div>

        <div className="workspace-grid">
          {summaryItems.map(({ label, description, icon: Icon }) => (
            <article className="workspace-tile accounting-summary-tile" key={label}>
              <span className="tile-icon resource-icon" aria-hidden="true">
                <Icon size={18} strokeWidth={1.8} />
              </span>
              <h3>{label}</h3>
              <p>{description}</p>
              <span className="tile-note">— · Not available yet</span>
            </article>
          ))}
        </div>
        <p className="page-description">
          Balances will appear here after the accounting records and reports are connected.
        </p>
      </section>

      <section className="section-block">
        <div className="section-heading">
          <div>
            <p className="eyebrow">ACCOUNTING WORKFLOWS</p>
            <h2>Get started</h2>
          </div>
        </div>

        <div className="workspace-grid">
          {accountingAreas.map(({ title, description, icon: Icon }) => (
            <article className="workspace-tile" key={title}>
              <span className="tile-icon document-icon" aria-hidden="true">
                <Icon size={18} strokeWidth={1.8} />
              </span>
              <h3>{title}</h3>
              <p>{description}</p>
              <span className="tile-note">Coming in the next steps</span>
            </article>
          ))}
        </div>
      </section>

      <section className="content-panel">
        <div className="panel-heading">
          <div>
            <p className="eyebrow">RECENT ACTIVITY</p>
            <h2>Latest accounting entries</h2>
          </div>
        </div>
        <p className="page-description">
          No accounting entries to show yet. Journal and ledger activity will appear here.
        </p>
      </section>
    </div>
  );
}

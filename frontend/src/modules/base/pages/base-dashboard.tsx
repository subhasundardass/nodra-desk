import { Building2 } from "lucide-react";
import { Link } from "@tanstack/react-router";
import { WorkspaceHeader } from "../../../components/ui/workspace";

export function BaseDashboardPage() {
  return (
    <div className="page-stack">
      <WorkspaceHeader
        eyebrow="FOUNDATION"
        title="Base"
        description="Manage the foundational records shared across business modules."
      />

      <section className="section-block">
        <div className="section-heading">
          <div>
            <p className="eyebrow">ORGANIZATION</p>
            <h2>Company setup</h2>
          </div>
        </div>

        <div className="workspace-grid">
          <Link
            to="/base/company"
            className="workspace-tile tile-link"
          >
            <span className="tile-icon resource-icon" aria-hidden="true">
              <Building2 size={18} strokeWidth={1.8} />
            </span>
            <h3>Company</h3>
            <p>
              Maintain the legal identity, GST registration and address
              details used by Accounting and other modules.
            </p>
            <span className="tile-note">Open company master</span>
          </Link>
        </div>
      </section>
    </div>
  );
}

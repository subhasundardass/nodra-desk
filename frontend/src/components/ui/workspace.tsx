import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";
import { Button } from "./button";

export type WorkspaceView = "list" | "form" | "kanban" | "report";

export interface WorkspaceViewOption {
  id: WorkspaceView;
  label: string;
  icon: LucideIcon;
}

export function WorkspaceHeader({
  eyebrow,
  title,
  description,
  actions,
}: {
  eyebrow: string;
  title: string;
  description?: string;
  actions?: ReactNode;
}) {
  return (
    <section className="workspace-header">
      <div className="workspace-heading-copy">
        {/* <p className="eyebrow">{eyebrow}</p> */}
        <div className="text-xl font-bold leading-tight tracking-tight text-foreground">{title}</div>
        {description && <p className="page-description">{description}</p>}
      </div>
      {actions && <div className="workspace-header-actions">{actions} </div>}
    </section>
  );
}

export function WorkspaceViewSwitcher({
  value,
  options,
  onChange,
}: {
  value: WorkspaceView;
  options: WorkspaceViewOption[];
  onChange: (view: WorkspaceView) => void;
}) {
  return (
    <div
      className="workspace-view-switcher"
      role="tablist"
      aria-label="Workspace views"
    >
      {options.map((option) => {
        const Icon = option.icon;
        const selected = value === option.id;
        return (
          <Button
            key={option.id}
            type="button"
            role="tab"
            aria-selected={selected}
            variant={selected ? "secondary" : "ghost"}
            className={
              selected ? "workspace-view-tab active" : "workspace-view-tab"
            }
            onClick={() => onChange(option.id)}
          >
            <Icon size={14} strokeWidth={1.8} />
            {option.label}
          </Button>
        );
      })}
    </div>
  );
}

export function WorkspaceSection({
  children,
  className = "",
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <section className={`workspace-section ${className}`}>{children}</section>
  );
}

export function DocumentFormView({
  title,
  subtitle,
  status,
  children,
}: {
  title: string;
  subtitle?: string;
  status: string;
  children: ReactNode;
}) {
  return (
    <section className="document-form-view">
      <header className="document-form-heading">
        <div>
          <p className="eyebrow">DOCUMENT</p>
          <h2>{title}</h2>
          {subtitle && <p>{subtitle}</p>}
        </div>
        <span className="document-status">{status}</span>
      </header>
      <div className="document-form-body">{children}</div>
    </section>
  );
}

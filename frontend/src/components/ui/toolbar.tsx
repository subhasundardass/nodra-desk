import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";

import { Button } from "./button";

export interface ToolbarAction {
  id: string;
  label: string;
  icon: LucideIcon;
  onClick: () => void;
  disabled?: boolean;
  separatorBefore?: boolean;
}

export interface ToolbarProps {
  actions: ToolbarAction[];
  trailing?: ReactNode;
  ariaLabel?: string;
}

export function Toolbar({
  actions,
  trailing,
  ariaLabel = "Page actions",
}: ToolbarProps) {
  return (
    <div className="erp-toolbar" role="toolbar" aria-label={ariaLabel}>
      <div className="erp-toolbar-actions">
        {actions.map((action) => (
          <span className="erp-toolbar-action-group" key={action.id}>
            {action.separatorBefore && (
              <span className="erp-toolbar-separator" aria-hidden="true" />
            )}
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="erp-toolbar-button"
              onClick={action.onClick}
              disabled={action.disabled}
              title={action.label}
            >
              <action.icon aria-hidden="true" size={15} strokeWidth={1.8} />
              <span>{action.label}</span>
            </Button>
          </span>
        ))}
      </div>
      {trailing && <div className="erp-toolbar-trailing">{trailing}</div>}
    </div>
  );
}

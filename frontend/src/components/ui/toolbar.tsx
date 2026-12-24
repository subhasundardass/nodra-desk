import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";

import { Button } from "./button";

export type ToolbarActionGroup = "common" | "view" | "document";

export interface ToolbarAction {
  id: string;
  label: string;
  icon: LucideIcon;
  group: ToolbarActionGroup;
  onClick?: () => void;
  visible?: boolean;
  enabled?: boolean;
  disabled?: boolean;
}

export interface ToolbarProps {
  actions: ToolbarAction[];
  leading?: ReactNode;
  trailing?: ReactNode;
  ariaLabel?: string;
}

const actionGroups: ToolbarActionGroup[] = ["common", "view", "document"];

export function Toolbar({
  actions,
  leading,
  trailing,
  ariaLabel = "Workspace actions",
}: ToolbarProps) {
  const visibleGroups = actionGroups
    .map((group) => ({
      group,
      actions: actions.filter(
        (action) => action.group === group && action.visible !== false,
      ),
    }))
    .filter((item) => item.actions.length > 0);

  return (
    <div
      className="erp-toolbar"
      role="toolbar"
      aria-label={ariaLabel}
      aria-orientation="horizontal"
    >
      {leading && <div className="erp-toolbar-leading">{leading}</div>}

      <div className="erp-toolbar-actions">
        {visibleGroups.map(({ group, actions: groupActions }, groupIndex) => (
          <div className="erp-toolbar-group" data-group={group} key={group}>
            {groupIndex > 0 && (
              <span className="erp-toolbar-separator" aria-hidden="true" />
            )}

            <div className="erp-toolbar-group-actions">
              {groupActions.map((action) => {
                const disabled =
                  action.disabled ??
                  (action.enabled === false || !action.onClick);

                return (
                  <Button
                    key={action.id}
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="erp-toolbar-button"
                    onClick={action.onClick}
                    disabled={disabled}
                    title={action.label}
                    aria-label={action.label}
                  >
                    <action.icon
                      className="erp-toolbar-icon"
                      aria-hidden="true"
                      size={16}
                      strokeWidth={2.2}
                    />
                    <span>{action.label}</span>
                  </Button>
                );
              })}
            </div>
          </div>
        ))}
      </div>

      {trailing && <div className="erp-toolbar-trailing">{trailing}</div>}
    </div>
  );
}

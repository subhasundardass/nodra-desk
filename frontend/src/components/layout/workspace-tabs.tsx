import { X } from "lucide-react";
import type { AppRoute } from "../../navigation";

export interface WorkspaceTab {
  id: string;
  to: AppRoute;
  title: string;
}

export function WorkspaceTabs({
  tabs,
  activePath,
  onSelect,
  onClose,
}: {
  tabs: WorkspaceTab[];
  activePath: AppRoute | null;
  onSelect: (tab: WorkspaceTab) => void;
  onClose: (tabId: string) => void;
}) {
  if (tabs.length === 0) return null;

  return (
    <nav className="workspace-tabs" aria-label="Open workspaces">
      <div className="workspace-tabs-list" role="tablist" aria-label="Open pages">
        {tabs.map((tab) => {
          const active = tab.to === activePath;
          return (
            <div className={`workspace-tab${active ? " active" : ""}`} key={tab.id}>
              <button
                type="button"
                role="tab"
                aria-selected={active}
                className="workspace-tab-select"
                onClick={() => onSelect(tab)}
                title={tab.title}
              >
                <span>{tab.title}</span>
              </button>
              <button
                type="button"
                className="workspace-tab-close"
                aria-label={`Close ${tab.title}`}
                title={tabs.length === 1 ? "Keep at least one page open" : `Close ${tab.title}`}
                disabled={tabs.length === 1}
                onClick={() => onClose(tab.id)}
              >
                <X size={12} strokeWidth={2} />
              </button>
            </div>
          );
        })}
      </div>
    </nav>
  );
}

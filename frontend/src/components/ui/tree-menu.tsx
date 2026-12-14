import { useState, type ReactNode } from "react";
import { ChevronDown, ChevronRight, type LucideIcon } from "lucide-react";

export interface TreeMenuItem { id: string; label: string; icon?: LucideIcon; children?: TreeMenuItem[]; onSelect?: () => void; disabled?: boolean; }
export interface TreeMenuProps { items: TreeMenuItem[]; selectedId?: string; defaultExpandedIds?: string[]; ariaLabel?: string; }

export function TreeMenu({ items, selectedId, defaultExpandedIds = [], ariaLabel = "Navigation tree" }: TreeMenuProps) {
  const [expandedIds, setExpandedIds] = useState<Set<string>>(() => new Set(defaultExpandedIds));
  function toggleExpanded(id: string) {
    setExpandedIds((current) => { const next = new Set(current); if (next.has(id)) next.delete(id); else next.add(id); return next; });
  }
  function renderItems(nodes: TreeMenuItem[]): ReactNode {
    return nodes.map((item) => {
      const hasChildren = Boolean(item.children?.length);
      const expanded = expandedIds.has(item.id);
      const selected = item.id === selectedId;
      const Icon = item.icon;
      return (
        <li className="tree-menu-node" key={item.id} role="none">
          <div className="tree-menu-row">
            {hasChildren ? (
              <button type="button" className="tree-menu-toggle" aria-label={`${expanded ? "Collapse" : "Expand"} ${item.label}`} aria-expanded={expanded} onClick={() => toggleExpanded(item.id)}>
                {expanded ? <ChevronDown /> : <ChevronRight />}
              </button>
            ) : <span className="tree-menu-toggle-placeholder" aria-hidden="true" />}
            <button type="button" className={`tree-menu-item${selected ? " selected" : ""}`} title={item.label} role="treeitem" aria-selected={selected} disabled={item.disabled || hasChildren} onClick={item.onSelect}>
              {Icon ? <Icon className="tree-menu-icon" aria-hidden="true" /> : null}
              <span className="tree-menu-label">{item.label}</span>
            </button>
          </div>
          {hasChildren && expanded ? <ul className="tree-menu-children" role="group">{renderItems(item.children!)}</ul> : null}
        </li>
      );
    });
  }
  return <nav className="tree-menu" aria-label={ariaLabel}><ul className="tree-menu-root" role="tree">{renderItems(items)}</ul></nav>;
}

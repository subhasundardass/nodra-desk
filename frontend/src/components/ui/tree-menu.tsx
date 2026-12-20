import { useEffect, useRef, useState, type ReactNode } from "react";
import { ChevronRight, type LucideIcon } from "lucide-react";

export interface TreeMenuItem { id: string; label: string; icon?: LucideIcon; children?: TreeMenuItem[]; onSelect?: () => void; disabled?: boolean; }
export interface TreeMenuProps { items: TreeMenuItem[]; selectedId?: string; defaultExpandedIds?: string[]; collapsed?: boolean; ariaLabel?: string; }

export function TreeMenu({ items, selectedId, defaultExpandedIds = [], collapsed = false, ariaLabel = "Navigation tree" }: TreeMenuProps) {
  const navRef = useRef<HTMLElement>(null);\n  const defaultExpandedKey = defaultExpandedIds.join("\u0000");
  const [expandedIds, setExpandedIds] = useState<Set<string>>(() => new Set(collapsed ? [] : defaultExpandedKey.split("\u0000").filter(Boolean)));

  useEffect(() => {
    setExpandedIds(new Set(collapsed ? [] : defaultExpandedKey.split("\u0000").filter(Boolean)));
  }, [collapsed, defaultExpandedKey]);

  useEffect(() => {\n    if (!collapsed) return;\n\n    function handlePointerDown(event: PointerEvent) {\n      if (event.target instanceof Node && !navRef.current?.contains(event.target)) {\n        setExpandedIds(new Set());\n      }\n    }\n    function handleKeyDown(event: KeyboardEvent) {\n      if (event.key === "Escape") setExpandedIds(new Set());\n    }\n\n    document.addEventListener("pointerdown", handlePointerDown);\n    document.addEventListener("keydown", handleKeyDown);\n    return () => {\n      document.removeEventListener("pointerdown", handlePointerDown);\n      document.removeEventListener("keydown", handleKeyDown);\n    };\n  }, [collapsed]);\n\n  function toggleExpanded(id: string) {
    setExpandedIds((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  function renderItems(nodes: TreeMenuItem[], depth = 0): ReactNode {
    return nodes.map((item) => {
      const hasChildren = Boolean(item.children?.length);
      const expanded = expandedIds.has(item.id);
      const selected = item.id === selectedId;
      const Icon = item.icon;

      return (
        <li className={`tree-menu-node${hasChildren ? " has-children" : ""}${expanded ? " expanded" : ""}`} key={item.id}>
          <div className="tree-menu-row">
            <button
              type="button"
              className={`tree-menu-item${selected ? " selected" : ""}${hasChildren ? " has-children" : ""}`}
              title={item.label}
              role="treeitem"
              aria-selected={selected}
              aria-expanded={hasChildren ? expanded : undefined}
              disabled={item.disabled}
              onClick={() => {\n                if (hasChildren) {\n                  toggleExpanded(item.id, depth);\n                } else {\n                  if (collapsed) setExpandedIds(new Set());\n                  item.onSelect?.();\n                }\n              }}
            >
              {Icon ? <Icon className="tree-menu-icon" aria-hidden="true" /> : null}
              <span className="tree-menu-label">{item.label}</span>
              {hasChildren ? <ChevronRight className="tree-menu-disclosure" aria-hidden="true" /> : null}
            </button>
          </div>
          {hasChildren && expanded ? <ul className="tree-menu-children">{renderItems(item.children!, depth + 1)}</ul> : null}
        </li>
      );
    });
  }

  return <nav ref={navRef} className="tree-menu" aria-label={ariaLabel}><ul className="tree-menu-root">{renderItems(items)}</ul></nav>;
}

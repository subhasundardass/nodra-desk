import { useEffect, useMemo, useRef, useState, type KeyboardEvent as ReactKeyboardEvent } from "react";
import { ArrowLeft, ArrowUp, CornerDownLeft, ChevronRight, Search, X, type LucideIcon } from "lucide-react";
import type { AppRoute, NavigationDefinition } from "../../navigation";
import "./global-command-window.css";

export interface GlobalCommandItem {
  id: string;
  label: string;
  to: AppRoute;
  icon: LucideIcon;
  keywords?: string;
  section: string;
}

interface MenuEntry {
  item: NavigationDefinition;
  path: NavigationDefinition[];
}

function getItemsAtPath(
  items: NavigationDefinition[],
  path: NavigationDefinition[],
): NavigationDefinition[] {
  if (path.length === 0) return items;
  for (const part of path) {
    const match = items.find((item) => item.id === part.id);
    if (!match?.children) return [];
    items = match.children;
  }
  return items;
}

import { useEffect, useMemo, useRef, useState, type KeyboardEvent as ReactKeyboardEvent } from "react";
import { ArrowLeft, ArrowUp, CornerDownLeft, ChevronRight, Search, X, type LucideIcon } from "lucide-react";
import type { AppRoute, NavigationDefinition } from "../../navigation";
import "./global-command-window.css";

export interface GlobalCommandItem {
  id: string;
  label: string;
  to: AppRoute;
  icon: LucideIcon;
  keywords?: string;
  section: string;
}

interface MenuEntry {
  item: NavigationDefinition;
  path: NavigationDefinition[];
}

function getItemsAtPath(
  items: NavigationDefinition[],
  path: NavigationDefinition[],
): NavigationDefinition[] {
  if (path.length === 0) return items;
  for (const part of path) {
    const match = items.find((item) => item.id === part.id);
    if (!match?.children) return [];
    items = match.children;
  }
  return items;
}

function getPathToItem(
  items: NavigationDefinition[],
  id: string,
  parents: NavigationDefinition[] = [],
): NavigationDefinition[] | undefined {
  for (const item of items) {
    const path = [...parents, item];
    if (item.id === id) return path;
    if (item.children) {
      const found = getPathToItem(item.children, id, path);
      if (found) return found;
    }
  }
  return undefined;
}

export function GlobalCommandWindow({
  open,
  items,
  onClose,
  onSelect,
}: {
  open: boolean;
  items: NavigationDefinition[];
  onClose: () => void;
  onSelect: (item: GlobalCommandItem) => void;
}) {
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const [menuPath, setMenuPath] = useState<NavigationDefinition[]>([]);
  const inputRef = useRef<HTMLInputElement>(null);
  const optionRefs = useRef<Array<HTMLButtonElement | null>>([]);

  const normalizedQuery = query.trim().toLowerCase();
  const isSearching = normalizedQuery.length > 0;

  const currentEntries = useMemo<MenuEntry[]>(
    () => getItemsAtPath(items, menuPath).map((item) => ({ item, path: [...menuPath, item] })),
    [items, menuPath],
  );

  const searchEntries = useMemo<MenuEntry[]>(() => {
    if (!isSearching) return [];
    const matches: MenuEntry[] = [];
    function visit(items: NavigationDefinition[], parents: NavigationDefinition[] = []) {
      for (const item of items) {
        const path = [...parents, item];
        const fullPath = path.map((part) => part.label).join(" / ");
        if (item.label.toLowerCase().includes(normalizedQuery) || fullPath.toLowerCase().includes(normalizedQuery)) {
          matches.push({ item, path });
        }
        if (item.children) visit(item.children, path);
      }
    }
    visit(items);
    return matches;
  }, [items, isSearching, normalizedQuery]);

  const entries = isSearching ? searchEntries : currentEntries;

  useEffect(() => {
    if (!open) return;
    setQuery("");
    setActiveIndex(0);
    setMenuPath([]);
    const frame = window.requestAnimationFrame(() => inputRef.current?.focus());
    return () => window.cancelAnimationFrame(frame);
  }, [open]);

  useEffect(() => {
    setActiveIndex(0);
    optionRefs.current = [];
  }, [query, menuPath]);

  useEffect(() => {
    optionRefs.current[activeIndex]?.scrollIntoView({ block: "nearest" });
  }, [activeIndex]);

  if (!open) return null;

  function goBack() {
    if (isSearching) {
      setQuery("");
      setActiveIndex(0);
      return;
    }
    if (menuPath.length > 0) {
      setMenuPath((path) => path.slice(0, -1));
      setActiveIndex(0);
      return;
    }
    onClose();
  }

  function selectEntry(entry: MenuEntry) {
    const { item, path } = entry;
    if (item.children?.length) {
      setMenuPath(path);
      setQuery("");
      setActiveIndex(0);
      inputRef.current?.focus();
      return;
    }
    if (item.to) {
      onSelect({
        id: item.id,
        label: item.label,
        to: item.to,
        icon: item.icon,
        section: path.slice(0, -1).map((part) => part.label).join(" / ") || "SCREENS",
        keywords: path.map((part) => part.label).join(" ").toLowerCase(),
      });
    }
  }

  function selectActive() {
    const entry = entries[activeIndex];
    if (entry) selectEntry(entry);
  }

  function handleKeyDown(event: ReactKeyboardEvent<HTMLInputElement>) {
    if (event.key === "ArrowDown") {
      event.preventDefault();
      setActiveIndex((index) => Math.min(index + 1, entries.length - 1));
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      setActiveIndex((index) => Math.max(index - 1, 0));
    } else if (event.key === "ArrowLeft" && !query) {
      event.preventDefault();
      goBack();
    } else if (event.key === "Backspace" && !query && menuPath.length > 0) {
      event.preventDefault();
      goBack();
    } else if (event.key === "Enter") {
      event.preventDefault();
      selectActive();
    } else if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      goBack();
    }
  }

  return (
    <div
      className="global-command-backdrop"
      role="presentation"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <section
        className="global-command-window"
        role="dialog"
        aria-modal="true"
        aria-label="Global command window"
        onMouseDown={(event) => event.stopPropagation()}
      >
        <div className="global-command-search">
          <Search size={17} aria-hidden="true" />
          <input
            ref={inputRef}
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Search menus and screens..."
            aria-label="Search menus and screens"
            role="combobox"
            aria-autocomplete="list"
            aria-expanded={open}
            aria-controls="global-command-results"
            aria-activedescendant={entries[activeIndex] ? `global-command-${entries[activeIndex].item.id}` : undefined}
            autoComplete="off"
            spellCheck={false}
          />
          <button type="button" className="global-command-close" onClick={onClose} aria-label="Close command window" title="Close">
            <X size={16} aria-hidden="true" />
          </button>
        </div>

        {menuPath.length > 0 && !isSearching && (
          <nav className="global-command-breadcrumbs" aria-label="Menu path">
            <button type="button" onClick={() => setMenuPath([])}>All menus</button>
            {menuPath.map((part, index) => (
              <span className="global-command-breadcrumb" key={part.id}>
                <ChevronRight size={13} aria-hidden="true" />
                <button
                  type="button"
                  aria-current={index === menuPath.length - 1 ? "page" : undefined}
                  onClick={() => setMenuPath(menuPath.slice(0, index + 1))}
                >
                  {part.label}
                </button>
              </span>
            ))}
          </nav>
        )}

        <div className="global-command-results" id="global-command-results" role="listbox" aria-label={isSearching ? "Search results" : "Menu items"}>
          {entries.length > 0 ? (
            <>
              <p className="global-command-section-label">
                {isSearching ? "SEARCH RESULTS" : menuPath.length > 0 ? menuPath[menuPath.length - 1].label.toUpperCase() : "MENUS"}
              </p>
              {entries.map((entry, index) => {
                const Icon = entry.item.icon;
                const hasChildren = Boolean(entry.item.children?.length);
                const pathLabel = entry.path.slice(0, -1).map((part) => part.label).join(" / ");
                return (
                  <button
                    key={`${entry.item.id}-${entry.path.length}`}
                    ref={(node) => { optionRefs.current[index] = node; }}
                    id={`global-command-${entry.item.id}`}
                    type="button"
                    role="option"
                    aria-selected={index === activeIndex}
                    className={`global-command-option${index === activeIndex ? " is-active" : ""}`}
                    onMouseEnter={() => setActiveIndex(index)}
                    onClick={() => selectEntry(entry)}
                  >
                    <Icon size={16} aria-hidden="true" />
                    <span className="global-command-option-label">
                      <span>{entry.item.label}</span>
                      {isSearching && pathLabel && <small>{pathLabel}</small>}
                    </span>
                    <span className="global-command-option-hint">
                      {hasChildren ? "Browse" : "Open"}
                    </span>
                    {hasChildren && <ChevronRight className="global-command-chevron" size={15} aria-hidden="true" />}
                  </button>
                );
              })}
            </>
          ) : (
            <div className="global-command-empty">
              <Search size={19} aria-hidden="true" />
              <span>{isSearching ? `No menus or screens found for “${query}”` : "No items in this menu."}</span>
              <small>{isSearching ? "Try another search term." : "Use the breadcrumb or Backspace to return."}</small>
            </div>
          )}
        </div>

        <footer className="global-command-footer">
          {menuPath.length > 0 && <span><kbd><ArrowLeft size={10} /></kbd> Back</span>}
          <span><kbd>↑</kbd><kbd>↓</kbd> Navigate</span>
          <span><kbd><CornerDownLeft size={10} /></kbd> Select</span>
          <span><kbd>Esc</kbd> {menuPath.length > 0 || isSearching ? "Back" : "Close"}</span>
        </footer>
      </section>
    </div>
  );
}

import { useEffect, useMemo, useRef, useState, type KeyboardEvent as ReactKeyboardEvent } from "react";
import { ArrowUp, CornerDownLeft, Search, X, type LucideIcon } from "lucide-react";
import { navigationDefinition, type AppRoute, type NavigationDefinition } from "../../navigation";
import "./global-command-window.css";

export interface GlobalCommandItem {
  id: string;
  label: string;
  to: AppRoute;
  icon: LucideIcon;
  keywords?: string;
  section: string;
}

function getItems(items: NavigationDefinition[], section: string): GlobalCommandItem[] {
  return items.flatMap((item) => {
    if (item.to) {
      return [{ id: item.id, label: item.label, to: item.to, icon: item.icon, section, keywords: item.label.toLowerCase() }];
    }
    return item.children ? getItems(item.children, item.label) : [];
  });
}

const commandItems = getItems(navigationDefinition, "SCREENS");

export function GlobalCommandWindow({
  open,
  onClose,
  onSelect,
}: {
  open: boolean;
  onClose: () => void;
  onSelect: (item: GlobalCommandItem) => void;
}) {
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);
  const optionRefs = useRef<Array<HTMLButtonElement | null>>([]);

  const filteredItems = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    if (!normalized) return commandItems;
    return commandItems.filter((item) =>
      `${item.label} ${item.section} ${item.keywords ?? ""}`.toLowerCase().includes(normalized),
    );
  }, [query]);

  useEffect(() => {
    if (!open) return;
    setQuery("");
    setActiveIndex(0);
    const frame = window.requestAnimationFrame(() => inputRef.current?.focus());
    return () => window.cancelAnimationFrame(frame);
  }, [open]);

  useEffect(() => {
    setActiveIndex(0);
    optionRefs.current = [];
  }, [query]);

  useEffect(() => {
    optionRefs.current[activeIndex]?.scrollIntoView({ block: "nearest" });
  }, [activeIndex]);

  if (!open) return null;

  function selectActive() {
    const item = filteredItems[activeIndex];
    if (item) onSelect(item);
  }

  function handleKeyDown(event: ReactKeyboardEvent<HTMLInputElement>) {
    if (event.key === "ArrowDown") {
      event.preventDefault();
      setActiveIndex((index) => Math.min(index + 1, filteredItems.length - 1));
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      setActiveIndex((index) => Math.max(index - 1, 0));
    } else if (event.key === "Enter") {
      event.preventDefault();
      selectActive();
    } else if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      onClose();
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
            placeholder="Search screens..."
            aria-label="Search screens and commands"
            role="combobox"
            aria-autocomplete="list"
            aria-expanded={open}
            aria-controls="global-command-results"
            aria-activedescendant={filteredItems[activeIndex] ? `global-command-${filteredItems[activeIndex].id}` : undefined}
            autoComplete="off"
            spellCheck={false}
          />
          <button type="button" className="global-command-close" onClick={onClose} aria-label="Close command window" title="Close">
            <X size={16} aria-hidden="true" />
          </button>
        </div>

        <div className="global-command-results" id="global-command-results" role="listbox" aria-label="Screens">
          {filteredItems.length > 0 ? (
            <>
              <p className="global-command-section-label">SCREENS</p>
              {filteredItems.map((item, index) => {
                const Icon = item.icon;
                return (
                  <button
                    key={item.id}
                    ref={(node) => { optionRefs.current[index] = node; }}
                    id={`global-command-${item.id}`}
                    type="button"
                    role="option"
                    aria-selected={index === activeIndex}
                    className={`global-command-option${index === activeIndex ? " is-active" : ""}`}
                    onMouseEnter={() => setActiveIndex(index)}
                    onClick={() => onSelect(item)}
                  >
                    <Icon size={16} aria-hidden="true" />
                    <span>{item.label}</span>
                    <span className="global-command-option-hint">Open</span>
                  </button>
                );
              })}
            </>
          ) : (
            <div className="global-command-empty">
              <Search size={19} aria-hidden="true" />
              <span>No screens found for “{query}”</span>
              <small>Try another search term.</small>
            </div>
          )}
        </div>

        <footer className="global-command-footer">
          <span><kbd><ArrowUp size={10} /></kbd><kbd>↓</kbd> Navigate</span>
          <span><kbd><CornerDownLeft size={10} /></kbd> Open</span>
          <span><kbd>Esc</kbd> Close</span>
        </footer>
      </section>
    </div>
  );
}

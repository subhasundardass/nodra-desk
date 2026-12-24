import { useEffect, useId, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent, type CSSProperties } from "react";
import { createPortal } from "react-dom";
import { ChevronDown, Search, X } from "lucide-react";

import { Input } from "./input";

export interface LinkOption {
  value: string;
  label: string;
  description?: string;
}

export interface LinkFieldProps {
  options: LinkOption[];
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  emptyMessage?: string;
  resultLimit?: number;
  disabled?: boolean;
  invalid?: boolean;
  loadOptions?: (query: string, limit: number) => Promise<LinkOption[]>;
}

export function LinkField({
  options,
  value,
  onChange,
  placeholder = "Search or select...",
  emptyMessage = "No records found",
  resultLimit = 20,
  disabled = false,
  invalid = false,
  loadOptions,
}: LinkFieldProps) {
  const listId = useId();
  const rootRef = useRef<HTMLDivElement>(null);
  const popupRef = useRef<HTMLDivElement>(null);
  const dialogRef = useRef<HTMLElement>(null);
  const [popupStyle, setPopupStyle] = useState<CSSProperties>({});
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const [searchDialogOpen, setSearchDialogOpen] = useState(false);
  const [dialogQuery, setDialogQuery] = useState("");
  const [dialogActiveIndex, setDialogActiveIndex] = useState(0);
  const [remoteOptions, setRemoteOptions] = useState<LinkOption[]>([]);
  const [loading, setLoading] = useState(false);
  const [loadError, setLoadError] = useState("");

  const availableOptions = loadOptions ? remoteOptions : options;
  const selected = availableOptions.find((option) => option.value === value) ??
    options.find((option) => option.value === value);
  const filtered = useMemo(() => {
    const normalized = query.trim().toLocaleLowerCase();
    const matches = normalized
      ? availableOptions.filter((option) =>
          [option.value, option.label, option.description ?? ""]
            .some((part) => part.toLocaleLowerCase().includes(normalized)),
        )
      : availableOptions;
    return matches.slice(0, resultLimit);
  }, [availableOptions, query, resultLimit]);

  const dialogResults = useMemo(() => {
    const normalized = dialogQuery.trim().toLocaleLowerCase();
    if (!normalized) return availableOptions;
    return availableOptions.filter((option) =>
      [option.value, option.label, option.description ?? ""]
        .some((part) => part.toLocaleLowerCase().includes(normalized)),
    );
  }, [availableOptions, dialogQuery]);

  useEffect(() => {
    if (!loadOptions || (!open && !searchDialogOpen)) return;
    const search = searchDialogOpen ? dialogQuery : query;
    const limit = searchDialogOpen ? 100 : resultLimit;
    let active = true;
    const timer = window.setTimeout(async () => {
      setLoading(true);
      setLoadError("");
      try {
        const result = await loadOptions(search.trim(), limit);
        if (active) setRemoteOptions(result.slice(0, limit));
      } catch (error) {
        if (active) {
          setRemoteOptions([]);
          setLoadError(error instanceof Error ? error.message : "Could not load records");
        }
      } finally {
        if (active) setLoading(false);
      }
    }, search ? 180 : 0);
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [loadOptions, open, searchDialogOpen, query, dialogQuery, resultLimit]);

  useLayoutEffect(() => {
    if (!open) return;
    const anchor = rootRef.current;
    if (!anchor) return;
    const updatePosition = () => {
      const rect = anchor.getBoundingClientRect();
      const below = window.innerHeight - rect.bottom;
      const above = rect.top;
      const placeAbove = below < 230 && above > below;
      setPopupStyle({
        position: "fixed",
        left: Math.max(8, Math.min(rect.left, window.innerWidth - rect.width - 8)),
        width: rect.width,
        ...(placeAbove ? { bottom: window.innerHeight - rect.top + 3, maxHeight: Math.min(320, Math.max(120, above - 12)) } : { top: rect.bottom + 3, maxHeight: Math.min(320, Math.max(120, below - 12)) }),
        zIndex: 2000,
      });
    };
    updatePosition();
    window.addEventListener("resize", updatePosition);
    window.addEventListener("scroll", updatePosition, true);
    const observer = new ResizeObserver(updatePosition);
    observer.observe(anchor);
    return () => {
      window.removeEventListener("resize", updatePosition);
      window.removeEventListener("scroll", updatePosition, true);
      observer.disconnect();
    };
  }, [open]);

  useEffect(() => {
    if (!open && !searchDialogOpen) return;
    function handlePointerDown(event: PointerEvent) {
      const target = event.target as Node;
      const insideAnchor = !!rootRef.current?.contains(target);
      const insidePopup = !!popupRef.current?.contains(target);
      const insideDialog = !!dialogRef.current?.contains(target);
      if (!insideAnchor && !insidePopup && !insideDialog) {
        setOpen(false);
        setQuery("");
      }
    }
    document.addEventListener("pointerdown", handlePointerDown);
    return () => document.removeEventListener("pointerdown", handlePointerDown);
  }, [open, searchDialogOpen]);

  useEffect(() => {
    if (!searchDialogOpen) return;
    function handleEscape(event: globalThis.KeyboardEvent) {
      if (event.key === "Escape") {
        setSearchDialogOpen(false);
        setDialogQuery("");
      }
    }
    document.addEventListener("keydown", handleEscape);
    return () => document.removeEventListener("keydown", handleEscape);
  }, [searchDialogOpen]);

  function choose(option: LinkOption) {
    onChange(option.value);
    setQuery("");
    setOpen(false);
    setSearchDialogOpen(false);
    setDialogQuery("");
    setActiveIndex(0);
    setDialogActiveIndex(0);
  }

  function openSearch() {
    setOpen(false);
    setQuery("");
    setDialogQuery("");
    setDialogActiveIndex(0);
    setSearchDialogOpen(true);
  }

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === "ArrowDown") {
      event.preventDefault();
      if (!open) setOpen(true);
      else if (filtered.length) setActiveIndex((index) => Math.min(index + 1, filtered.length - 1));
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      setActiveIndex((index) => Math.max(index - 1, 0));
    } else if (event.key === "Enter" && open && filtered[activeIndex]) {
      event.preventDefault();
      choose(filtered[activeIndex]);
    } else if (event.key === "Escape") {
      event.preventDefault();
      setOpen(false);
      setQuery("");
    } else if (event.key === "F4" || (event.altKey && event.key === "ArrowDown")) {
      event.preventDefault();
      openSearch();
    }
  }

  function handleDialogKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === "ArrowDown") {
      event.preventDefault();
      if (dialogResults.length) setDialogActiveIndex((index) => Math.min(index + 1, dialogResults.length - 1));
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      setDialogActiveIndex((index) => Math.max(index - 1, 0));
    } else if (event.key === "Enter" && dialogResults[dialogActiveIndex]) {
      event.preventDefault();
      choose(dialogResults[dialogActiveIndex]);
    }
  }

  const inputValue = open ? query : selected?.label ?? value;

  return (
    <div className="erp-link-field" ref={rootRef}>
      <div className="erp-link-input-wrap">
        <Input
          className="erp-link-input"
          role="combobox"
          aria-autocomplete="list"
          aria-invalid={invalid}
          aria-expanded={open}
          aria-controls={listId}
          aria-activedescendant={open && filtered[activeIndex] ? listId + "-option-" + activeIndex : undefined}
          autoComplete="off"
          value={inputValue}
          placeholder={placeholder}
          disabled={disabled}
          onFocus={() => {
            setQuery("");
            setActiveIndex(0);
            setOpen(true);
          }}
          onChange={(event) => {
            setQuery(event.target.value);
            setActiveIndex(0);
            setOpen(true);
          }}
          onKeyDown={handleKeyDown}
        />
        <span className="erp-link-chevron"><ChevronDown size={14} /></span>
      </div>

      {open && !disabled && typeof document !== "undefined" ? createPortal(
        <div ref={popupRef} style={popupStyle} className="erp-link-dropdown" id={listId} role="listbox" aria-label="Link records">
          <div className="erp-link-dropdown-head">
            <span>{query.trim() ? "MATCHING RECORDS" : "AVAILABLE RECORDS"}</span>
            <span>Showing {filtered.length} of {availableOptions.length}</span>
          </div>
          {loading ? <div className="erp-link-empty">Loading records…</div> : loadError ? <div className="erp-link-empty" role="alert">{loadError}</div> : filtered.length ? filtered.map((option, index) => (
            <button
              type="button"
              id={listId + "-option-" + index}
              key={option.value}
              role="option"
              aria-selected={index === activeIndex}
              className="erp-link-option"
              onMouseEnter={() => setActiveIndex(index)}
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => choose(option)}
            >
              <span className="erp-link-option-main">
                <span className="erp-link-option-label">{option.label}</span>
                {option.description ? <span className="erp-link-option-description">{option.description}</span> : null}
              </span>
              <span className="erp-link-option-value">{option.value}</span>
            </button>
          )) : <div className="erp-link-empty">{emptyMessage}</div>}
          <div className="erp-link-dropdown-foot">
            <span>Up/Down Navigate · Enter Select</span>
            <button type="button" className="erp-link-search-action" onMouseDown={(event) => event.preventDefault()} onClick={openSearch}>
              <Search size={12} /> Search
            </button>
          </div>
        </div>,
        document.body,
      ) : null}

      {searchDialogOpen && typeof document !== "undefined" ? createPortal(
        <div className="erp-link-dialog-backdrop" onMouseDown={(event) => {
          if (event.target === event.currentTarget) {
            setSearchDialogOpen(false);
            setDialogQuery("");
          }
        }}>
          <section ref={dialogRef} className="erp-link-dialog" role="dialog" aria-modal="true" aria-labelledby={listId + "-dialog-title"}>
            <header className="erp-link-dialog-header">
              <div>
                <h3 id={listId + "-dialog-title"}>Select a linked record</h3>
                <p>Search all available records</p>
              </div>
              <button type="button" className="erp-link-dialog-close" aria-label="Close search" onClick={() => setSearchDialogOpen(false)}>
                <X size={16} />
              </button>
            </header>
            <div className="erp-link-dialog-search">
              <Search size={15} />
              <Input
                autoFocus
                value={dialogQuery}
                placeholder="Search by name, ID or description..."
                onChange={(event) => {
                  setDialogQuery(event.target.value);
                  setDialogActiveIndex(0);
                }}
                onKeyDown={handleDialogKeyDown}
              />
            </div>
            <div className="erp-link-dialog-summary">{loading ? "Searching…" : loadError || `${dialogResults.length} records`}</div>
            <div className="erp-link-dialog-results" role="listbox" aria-label="Search results">
              {loading ? <div className="erp-link-empty">Searching records…</div> : loadError ? <div className="erp-link-empty" role="alert">{loadError}</div> : dialogResults.length ? dialogResults.map((option, index) => (
                <button
                  type="button"
                  key={option.value}
                  role="option"
                  aria-selected={index === dialogActiveIndex}
                  className="erp-link-dialog-option"
                  onMouseEnter={() => setDialogActiveIndex(index)}
                  onClick={() => choose(option)}
                >
                  <span className="erp-link-option-main">
                    <span className="erp-link-option-label">{option.label}</span>
                    {option.description ? <span className="erp-link-option-description">{option.description}</span> : null}
                  </span>
                  <span className="erp-link-option-value">{option.value}</span>
                </button>
              )) : <div className="erp-link-empty">{emptyMessage}</div>}
            </div>
            <footer className="erp-link-dialog-footer">
              <span>Up/Down Navigate · Enter Select · Esc Close</span>
              <button type="button" className="erp-link-dialog-cancel" onClick={() => setSearchDialogOpen(false)}>Cancel</button>
            </footer>
          </section>
        </div>,
        document.body,
      ) : null}
    </div>
  );
}

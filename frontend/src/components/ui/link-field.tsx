import { useEffect, useId, useMemo, useRef, useState, type KeyboardEvent } from "react";
import { ChevronDown } from "lucide-react";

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
}

export function LinkField({
  options,
  value,
  onChange,
  placeholder = "Search...",
  emptyMessage = "No records found",
  resultLimit = 20,
  disabled = false,
}: LinkFieldProps) {
  const listId = useId();
  const rootRef = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);

  const selected = options.find((option) => option.value === value);
  const filtered = useMemo(() => {
    const normalized = query.trim().toLocaleLowerCase();
    const matches = normalized
      ? options.filter((option) =>
          [option.value, option.label, option.description ?? ""]
            .some((part) => part.toLocaleLowerCase().includes(normalized)),
        )
      : options;
    return matches.slice(0, resultLimit);
  }, [options, query, resultLimit]);

  useEffect(() => {
    if (!open) return;
    function handlePointerDown(event: PointerEvent) {
      if (rootRef.current && !rootRef.current.contains(event.target as Node)) {
        setOpen(false);
        setQuery("");
      }
    }
    document.addEventListener("pointerdown", handlePointerDown);
    return () => document.removeEventListener("pointerdown", handlePointerDown);
  }, [open]);

  function choose(option: LinkOption) {
    onChange(option.value);
    setQuery("");
    setOpen(false);
    setActiveIndex(0);
  }

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === "ArrowDown") {
      event.preventDefault();
      if (!open) setOpen(true);
      else setActiveIndex((index) => Math.min(index + 1, filtered.length - 1));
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
    }
  }

  const inputValue = open ? query : selected ? selected.value + " · " + selected.label : "";

  return (
    <div className="erp-link-field" ref={rootRef}>
      <div className="erp-link-input-wrap">
        <Input
          className="erp-link-input"
          role="combobox"
          aria-autocomplete="list"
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
      {open && !disabled ? (
        <div className="erp-link-dropdown" id={listId} role="listbox" aria-label="Link records">
          <div className="erp-link-dropdown-head">
            <span>{query.trim() ? "SEARCH RESULTS" : "RECENT / AVAILABLE RECORDS"}</span>
            <span>{filtered.length} of {options.length}</span>
          </div>
          {filtered.length ? filtered.map((option, index) => (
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
          <div className="erp-link-dropdown-foot">↑ ↓ Navigate · Enter Select · Esc Close</div>
        </div>
      ) : null}
    </div>
  );
}

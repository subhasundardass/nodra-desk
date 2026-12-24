import { useEffect } from "react";

const INPUT_SELECTOR = [
  'input:not([type="hidden"]):not(:disabled):not([readonly])',
  "select:not(:disabled)",
  "textarea:not(:disabled):not([readonly])",
  '[role="textbox"][tabindex]:not([aria-disabled="true"])',
  '[role="spinbutton"][tabindex]:not([aria-disabled="true"])',
].join(",");

const MANUAL_NAVIGATION_SELECTOR = [
  '[data-keyboard-navigation="skip"]',
  '[data-keyboard-navigation="manual"]',
  '[role="combobox"]',
  '[role="searchbox"]',
  '[role="listbox"]',
  '[role="grid"]',
  '[role="treegrid"]',
  "table",
].join(",");

function isVisibleAndEnabled(element: HTMLElement) {
  if (
    element.matches(":disabled, [readonly], [aria-disabled='true']") ||
    element.closest("[hidden], [inert], [aria-hidden='true']")
  ) {
    return false;
  }

  return element.getClientRects().length > 0;
}

function isManualNavigation(element: HTMLElement) {
  return Boolean(element.closest(MANUAL_NAVIGATION_SELECTOR));
}

function getNavigationScope(element: HTMLElement): ParentNode {
  return (
    element.closest("form") ??
    element.closest("[data-keyboard-navigation-scope]") ??
    element.closest(".page-content") ??
    document
  );
}

function getNavigableInputs(element: HTMLElement) {
  const scope = getNavigationScope(element);
  return Array.from(scope.querySelectorAll<HTMLElement>(INPUT_SELECTOR)).filter(
    (candidate) =>
      isVisibleAndEnabled(candidate) &&
      !isManualNavigation(candidate) &&
      !candidate.matches('[data-keyboard-navigation="skip"]'),
  );
}

function moveFocus(element: HTMLElement, direction: -1 | 1) {
  const inputs = getNavigableInputs(element);
  const currentIndex = inputs.indexOf(element);
  if (currentIndex < 0) return false;

  const next = inputs[currentIndex + direction];
  if (!next) return false;

  next.focus();
  next.scrollIntoView({ block: "nearest", inline: "nearest" });
  return true;
}

function isSingleLineInput(element: HTMLElement) {
  if (!(element instanceof HTMLInputElement)) return false;

  return ![
    "button",
    "submit",
    "reset",
    "image",
    "file",
    "hidden",
    "date",
    "datetime-local",
    "month",
    "week",
    "time",
    "color",
  ].includes(element.type);
}

/**
 * Adds Tally-style keyboard navigation to ordinary form controls.
 *
 * Enter / Down Arrow move forward. Up Arrow / Shift+Enter move backward.
 * Native dropdowns, searchable comboboxes, textareas and data grids retain
 * their own keyboard interactions.
 */
export function GlobalKeyboardNavigation() {
  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (
        event.defaultPrevented ||
        event.isComposing ||
        event.altKey ||
        event.metaKey
      ) {
        return;
      }

      const target = event.target;
      if (!(target instanceof HTMLElement)) return;
      if (event.ctrlKey && !(target instanceof HTMLTextAreaElement && event.key === "Enter")) {
        return;
      }
      if (!target.matches(INPUT_SELECTOR)) return;
      if (isManualNavigation(target)) return;

      if (event.key === "Enter") {
        if (target instanceof HTMLTextAreaElement) {
          if (!event.ctrlKey) return;
        } else if (
          target instanceof HTMLSelectElement ||
          target.getAttribute("role") === "combobox" ||
          target.getAttribute("role") === "searchbox"
        ) {
          return;
        }

        const direction = event.shiftKey ? -1 : 1;
        if (moveFocus(target, direction)) event.preventDefault();
        return;
      }

      if (
        (event.key === "ArrowDown" || event.key === "ArrowUp") &&
        !(target instanceof HTMLTextAreaElement) &&
        !(target instanceof HTMLSelectElement) &&
        isSingleLineInput(target)
      ) {
        const direction = event.key === "ArrowDown" ? 1 : -1;
        if (moveFocus(target, direction)) event.preventDefault();
      }
    }

    document.addEventListener("keydown", handleKeyDown);
    return () => document.removeEventListener("keydown", handleKeyDown);
  }, []);

  return null;
}

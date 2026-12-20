# Nodra Desk UI Design System Guide

> **Required reading for every application-module UI change.** This guide applies to developers, code-generation agents, and AI coding agents working in Nodra Desk.

The goal is that every custom application module looks and behaves like part of Nodra Desk. A module must use the shared design system instead of inventing its own buttons, inputs, tables, spacing, colors, or typography.

## 1. Source of truth

The global design system currently lives in:

- `frontend/src/design-system.css` — semantic design tokens and shared component classes.
- `frontend/src/style.css` — application shell, existing layout styles, and legacy styles being consolidated.
- `frontend/src/components/ui/` — shared React UI primitives.

The root route imports `style.css` followed by `design-system.css`. Do not add another global import in a module.

**Before building UI, inspect the current shared components and design-system.css.** This document explains the contract; the source files remain authoritative if implementation details evolve.

## 2. Non-negotiable rules

1. Reuse shared UI components first: `Button`, `Input`, `Badge`, `FormField`, and `DataTable`.
2. Use the `erp-*` classes and `--nd-*` tokens for shared visual styling.
3. Do not create module-specific copies of global buttons, inputs, badges, tables, or form controls.
4. Do not use element selectors, IDs, or broad selectors to style a module (for example, `button {}`, `input {}`, `#my-route {}`, or `.workspace-section {}`).
5. Do not add inline styles or arbitrary one-off colors, font sizes, heights, radii, shadows, or spacing when a shared token/component can be used.
6. Do not use `!important` to win a styling conflict. Find and correct the owning selector.
7. Do not change global tokens or shared component styles to solve a single module's local layout problem.
8. Keep module-specific CSS scoped under a unique module root class.
9. Use IDs only for unique DOM identity, labels, accessibility, and relationships. Use classes for styling.
10. Preserve existing app-shell and workspace geometry. A module must not add padding to shared workspace containers unless the design explicitly requires it.

If a reusable visual pattern is missing, extend the design system deliberately and document the new token or class. Do not work around the gap with a private duplicate.

## 3. Design tokens

Use semantic tokens rather than literal values in module CSS.

| Token | Purpose |
| --- | --- |
| `--nd-color-brand` | Primary brand/action color |
| `--nd-color-brand-hover` | Brand hover state |
| `--nd-color-text` | Main text |
| `--nd-color-text-muted` | Secondary text |
| `--nd-color-text-subtle` | Low-emphasis text |
| `--nd-color-surface` | Main panel/control surface |
| `--nd-color-surface-app` | Application background |
| `--nd-color-surface-subtle` | Subtle surface |
| `--nd-color-surface-input` | Input background |
| `--nd-color-border` | Standard border |
| `--nd-color-border-strong` | Strong control border |
| `--nd-color-focus` | Keyboard focus |
| `--nd-color-danger` | Error/destructive state |
| `--nd-color-success` | Success state |
| `--nd-color-warning` | Warning state |
| `--nd-control-height` | Standard control height |
| `--nd-control-radius` | Standard control corner radius |
| `--nd-font-family` | UI font family |
| `--nd-font-size-control` | Control text size |
| `--nd-font-size-body` | Body/table text size |
| `--nd-font-size-label` | Form label size |
| `--nd-font-size-table-header` | Table header size |
| `--nd-font-weight-medium` | Medium text weight |
| `--nd-font-weight-semibold` | Semibold text weight |
| `--nd-table-header-height` | Standard table header height |
| `--nd-table-row-height` | Standard table row height |

Example:

```css
.sales-summary {
  color: var(--nd-color-text);
  background: var(--nd-color-surface);
  border: 1px solid var(--nd-color-border);
  font-family: var(--nd-font-family);
}
```

Do not repeat token fallback colors in module CSS. If a semantic token is missing, propose adding it centrally.

## 4. Standard React components

### Button

Import and use the shared button:

```tsx
import { Button } from "@/components/ui/button";

<Button>Save</Button>
<Button variant="secondary">Cancel</Button>
<Button variant="outline">Refresh</Button>
<Button variant="ghost" size="sm">More</Button>
<Button variant="destructive">Delete</Button>
<Button size="icon" aria-label="Refresh">
  <RefreshCw aria-hidden="true" />
</Button>
```

Supported variants: `default`, `secondary`, `outline`, `ghost`, `destructive`.

Supported sizes: `default`, `sm`, `icon`.

Do not style raw buttons separately. Keep button labels clear, use icons from the project's existing icon library, and provide an accessible name for icon-only buttons.

### Input

```tsx
import { Input } from "@/components/ui/input";

<Input
  id="customer-code"
  value={customerCode}
  onChange={(event) => setCustomerCode(event.target.value)}
  placeholder="Enter customer code"
/>
```

Use the shared `Input` for standard text inputs. Preserve native input semantics and add a visible label. For specialized controls, follow the existing shared field component pattern and expose disabled, invalid, and focus states accessibly.

### FormField

```tsx
import { FormField } from "@/components/ui/form-field";
import { Input } from "@/components/ui/input";

<FormField
  label="Customer name"
  htmlFor="customer-name"
  required
  hint="Use the registered business name."
  error={errors.customerName}
>
  <Input
    id="customer-name"
    value={values.customerName}
    aria-invalid={Boolean(errors.customerName)}
    onChange={handleCustomerNameChange}
  />
</FormField>
```

Use `FormField` for a label, required marker, hint, and validation message. Associate labels with controls using `htmlFor` and a unique input ID. Errors must be visible and programmatically associated with the relevant control where appropriate.

### Badge

```tsx
import { Badge } from "@/components/ui/badge";

<Badge>Open</Badge>
<Badge variant="secondary">Draft</Badge>
<Badge variant="success">Approved</Badge>
<Badge variant="warning">Pending</Badge>
<Badge variant="danger">Rejected</Badge>
<Badge variant="outline">Archived</Badge>
```

Supported variants: `default`, `secondary`, `outline`, `success`, `warning`, `danger`.

Use badges for compact status/category information, not as decorative labels or large callouts.

### DataTable

Prefer the shared `DataTable` for module record lists:

```tsx
import { DataTable } from "@/components/ui/data-table";

<DataTable
  columns={columns}
  data={records}
  getRowId={(record) => record.name}
  emptyMessage="No sales orders found."
  onRowDoubleClick={(record) => openRecord(record.name)}
/>
```

The shared table provides the standard wrapper, header, body, row, and empty-state styling. If a specialized table renderer is necessary (for example, an editable child table), it must still use `table.erp-data-table` and the established table hooks where structurally applicable:

- `.erp-data-table-container`
- `.erp-data-table`
- `.erp-data-table-header-cell`
- `.erp-data-table-row`
- `.erp-data-table-cell`
- `.erp-data-table-empty`

Do not create a second table theme in a module. Keep filters and actions in the table/list toolbar, not inside header cells unless the shared pattern calls for it.

## 5. CSS class naming and scoping

Use a predictable class hierarchy:

- Shared system: `erp-*`
- Shared application shell: existing shell classes owned by the shell
- Module root: `<module>-page` or `<module>-workspace`
- Module components: `<module>-<component>`
- Component elements: `<module>-<component>-<element>`
- State modifiers: `is-*` or a clear modifier class such as `--compact`

Example:

```tsx
<section className="inventory-page">
  <header className="inventory-page-header">
    <div className="inventory-page-heading">
      <h1>Inventory</h1>
      <p>Review current stock.</p>
    </div>
    <div className="inventory-page-actions">
      <Button variant="outline">Export</Button>
      <Button>New Stock Entry</Button>
    </div>
  </header>
  <div className="inventory-page-content">
    {/* Module content */}
  </div>
</section>
```

```css
.inventory-page {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 12px;
  color: var(--nd-color-text);
}

.inventory-page-header {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.inventory-page-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

@media (max-width: 760px) {
  .inventory-page-header {
    align-items: stretch;
    flex-direction: column;
  }
}
```

The examples illustrate naming and token usage. Match the surrounding route's established layout and spacing rather than copying dimensions blindly.

### Avoid these patterns

```css
/* Do not do this: global element styling */
button { height: 38px; }
input { background: white; }

/* Do not do this: styling through IDs */
#inventory-page { padding: 20px; }

/* Do not do this: leaking into unrelated modules */
.workspace-section button { border-radius: 8px; }

/* Do not do this: private copies of shared component styling */
.inventory-save-button { height: 30px; background: #005fb8; }
```

Instead, use shared components and scope only module-specific layout under `.inventory-page`.

## 6. Layout and workspace rules

- Follow the existing Nodra Desk shell: navigation, workspace tabs, workspace header, and route content remain owned by shared layout components.
- Do not recreate the application shell inside a module.
- Do not add padding to `.workspace-section` or other shared shell containers to fix local spacing. Put spacing on the module's own content/header/section class.
- Use flex/grid with `min-width: 0` so content can shrink without forcing the whole workspace wider.
- Keep toolbars compact and aligned. Buttons and inputs should use the shared control height.
- Keep long tables inside a locally scrollable container; do not cause the entire application shell to overflow horizontally.
- On narrow screens, allow headers/toolbars to wrap or stack and keep forms usable.

## 7. Forms and validation

- Use the shared form components and existing field components wherever possible.
- Keep labels consistent, concise, and visible.
- Mark required fields consistently; do not rely on color alone.
- Show validation messages next to the field they describe.
- Set `aria-invalid` on invalid controls and connect descriptions/errors with `aria-describedby` when available.
- Disabled and read-only states must be visually distinct and must use native attributes.
- Align related fields with a consistent grid. Full-width controls (long text, JSON, child tables) should occupy the full form row.
- Do not invent a different field height, label typography, or input background for each module.

## 8. Tables, lists, filters, and toolbars

- Use `DataTable` unless the interaction requires a specialized renderer.
- Use the shared table classes for specialized renderers.
- Keep header typography, background, border, row height, hover, and empty state consistent.
- Align numeric and currency values to the right; keep dates and identifiers consistently formatted.
- Put filters in a dedicated compact filter row or toolbar. Avoid making table headers excessively tall.
- Provide a useful empty state and loading/error feedback.
- Make row actions keyboard accessible and avoid relying only on hover to reveal essential actions.

## 9. Accessibility and responsive behavior

Every module must:
- Work with keyboard navigation.
- Show a visible focus state.
- Use semantic headings, buttons, labels, tables, and form controls.
- Provide accessible names for icon-only controls.
- Preserve sufficient text/background contrast.
- Communicate error, success, warning, and disabled states with more than color alone.
- Avoid fixed widths that break the workspace at smaller sizes.
- Test at desktop and narrow viewport widths.

## 10. Instructions for AI agents and code-generation tools

When asked to build or modify a custom application module, an agent must follow this sequence:

1. Inspect `frontend/src/design-system.css`, the relevant shared components in `frontend/src/components/ui/`, and one or two nearby routes with similar UI.
2. Identify reusable components before writing markup. Reuse them; do not rebuild their appearance.
3. Define one unique module root class and scope all module-specific CSS beneath it.
4. Use existing `--nd-*` tokens and `erp-*` classes. Never invent parallel global tokens or component classes.
5. Keep shared shell/layout ownership unchanged unless the task explicitly asks for a shell change.
6. Implement the feature with semantic HTML, accessible labels, keyboard behavior, loading, empty, error, disabled, and validation states.
7. Check all affected screen sizes and ensure the module does not introduce horizontal overflow.
8. Search the changed CSS for raw element selectors, ID selectors, broad shared selectors, hard-coded design values, and `!important`.
9. Reuse or extend a shared primitive only when the pattern is genuinely reusable across modules. Put shared changes in the shared component or design-system stylesheet, not in the module stylesheet.
10. Run the frontend typecheck/build and relevant tests when available. Report exactly what was run; never claim a check passed unless it was actually run.

### Agent completion checklist

- [ ] Shared components reused where available.
- [ ] Existing design tokens used.
- [ ] No duplicate button/input/badge/table styling.
- [ ] Module CSS is scoped beneath a unique root class.
- [ ] No styling through IDs or broad element selectors.
- [ ] No unnecessary inline styles, hard-coded values, or `!important`.
- [ ] Shared workspace/shell geometry is unchanged.
- [ ] Labels, validation, focus, and icon-only actions are accessible.
- [ ] Loading, empty, error, disabled, and responsive states are handled.
- [ ] Typecheck/build/tests were run and results reported accurately.

## 11. How to evolve the design system

If a module reveals a missing shared pattern:

1. Confirm that at least two modules need the same pattern, or that it is clearly a platform-wide primitive.
2. Propose a semantic token or reusable component/class name.
3. Implement it centrally in `design-system.css` or `components/ui/`.
4. Keep the API small and consistent with existing components.
5. Migrate affected modules to the shared implementation.
6. Update this guide with the new contract and a short example.

Do not add a global style for a one-off module requirement. Do not change an existing token's meaning to satisfy one screen.

---

**Rule of thumb:** custom modules own their behavior and local layout; Nodra Desk owns the visual language and shared UI primitives.

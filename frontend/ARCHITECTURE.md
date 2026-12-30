# Frontend architecture

Nodra Desk uses a modular-monolith frontend. TanStack Router remains the single
routing authority; business modules are not micro-frontends.

## Ownership

- `app/`: application composition and layouts.
- `routes/`: TanStack file-route adapters and URL/search-param contracts.
- `system/`: Nodra Desk administration and built-in workspace screens.
- `core/`: reusable application capabilities and contracts shared by system
  screens and business modules.
- `modules/`: independent business capabilities such as Accounting,
  Inventory, CRM and HR.
- `components/`: existing shared visual components during the incremental
  migration; move a component only after confirming it is genuinely reusable.
- `shared/`: framework-agnostic UI utilities and types when needed.

## Dependency rules

1. System screens may depend on Core and shared components.
2. Business modules may depend on Core and shared components.
3. Core must not import System or business modules.
4. Business modules must not import one another directly. Extract shared
   contracts/capabilities into Core when a real reuse case appears.
5. Routes stay thin: they define URL matching and delegate page rendering.
6. Module navigation is registered through `modules/registry.ts`; system
   navigation stays in `system/navigation.ts`.
7. Do not add placeholder module entries. Register a module only when its
   implementation and route adapters are present.

## Migration policy

Keep existing URLs, page behavior, permissions and visual styling stable.
Move page implementations incrementally behind their existing route adapters.
Do not hand-edit the generated TanStack route tree; it is produced by the
router plugin from file routes.

# Nodra Desk documentation

This folder contains the maintained engineering documentation for Nodra Desk.

## Start here

- [AI development guide](ai-development-guide.md) — repository context and mandatory rules for AI coding agents.
- [UI design system](ui-design-system.md) — required standards for developers and AI agents building custom application-module UI.
- [Platform and module standard](platform-standard.md) — required frontend, backend, API, database, permission, and module conventions.
- [Application modules](application-modules.md) — module contracts, registration, initialization, and shutdown.
- [Architecture overview](architecture/framework.md) — current platform boundaries and request flow.
- [Metadata and DocTypes](architecture/metadata.md) — DocType definitions, field types, publication, and validation.
- [Document storage](architecture/storage.md) — physical DocType tables, framework columns, and current child-table compatibility behavior.

The repository-level [llms.txt](../llms.txt) is the compact entry point for repository-aware AI tools.

## Development references

- [Development seeding](development-seeding.md) — explicit TestDocument demo data.
- [Phase 1 metadata API](phase1.md) — original catalog/validation/migration-preview API contract. Treat this as a phase-specific reference, not a complete description of the current document API.
- [Metadata framework plan](doctype-framework-plan.md) — original framework design plan and delivery rationale.

## Related package documentation

- [Query builder](../platform/query/README.md)
- [Background job engine](../platform/job/README.md)
- [Physical document storage](../platform/documents/PHYSICAL_STORAGE.md)

## Documentation maintenance

When implementation changes alter a public contract, update the relevant document in the same change. Keep current architecture documentation descriptive of code that exists today; label proposals and historical plans clearly. Do not describe planned behavior as implemented behavior.

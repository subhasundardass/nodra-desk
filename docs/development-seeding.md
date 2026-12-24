# Development seed data

Development seeders are explicit CLI operations. They are not run automatically during normal application startup and should not be used as a production data migration mechanism.

## Prerequisites

The TestDocument definition is stored at:

```text
doctypes/custom/TestDocument/doctype.json
```

From the repository root, validate and publish it:

```bash
go run ./cmd/nodra doctype validate doctypes/custom/TestDocument/doctype.json
go run ./cmd/nodra doctype publish doctypes/custom/TestDocument/doctype.json
go run ./cmd/nodra db migrate
```

Publish only when the definition has changed. Publishing creates a new metadata revision. The schema migration command synchronizes the physical DocType schema after publication.

## Create demo records

Create the default 100 records:

```bash
go run ./cmd/nodra seed test-documents
```

Choose a different count or config file:

```bash
go run ./cmd/nodra seed test-documents --count 250
go run ./cmd/nodra seed test-documents --config ./config.yaml --count 100
```

The count must be between 1 and 10,000. The command expects TestDocument to be published and its DocType table to have been created by `nodra db migrate`.

The seeder creates deterministic names from `TD-DEMO-0001` onward and skips records that already exist. It uses the runtime create path with the Administrator role, so document validation and create permission checks still apply. Running it again is safe; increasing `--count` adds the next records.

The sample data varies category, priority, operational status, workflow state, due date, amount, and active flag. It includes Draft, Pending Review, Approved, Rejected, and Cancelled workflow-state values.

## Permissions and workflow metadata

TestDocument includes role permission definitions for Administrator, System Manager, Sales Manager, Reviewer, Sales User, and Employee. Its workflow metadata describes states, transitions, and role assignments.

These definitions are metadata. The presence of transition metadata does not mean the generic runtime currently executes arbitrary custom workflow transitions. The implemented generic document lifecycle is Draft/Submitted/Cancelled with Submit and Cancel operations.

Roles must be assigned to users through the application's user/role management before those users can exercise the corresponding permissions.

## Database selection

Use the same configuration file and database for metadata publication, schema synchronization, and seeding. The CLI accepts `--config` and also checks `NODRA_DESK_CONFIG`.

Never run demo seeding against a production database. Review the selected database DSN before executing the command.

## Seed Accounting and Inventory starter masters

After publishing the Accounting and Inventory DocTypes and running `nodra db migrate`, create the starter master records:

```bash
go run ./cmd/nodra seed accounting-inventory
go run ./cmd/nodra seed accounting-inventory --config ./config.yaml
```

The command is explicit and idempotent. It creates a starter chart of accounts and ledgers, one India-style April-March financial year with twelve accounting periods, a main cost center, the standard voucher categories, common units and metric conversions, item groups, a warehouse hierarchy, GST treatment categories, and generic GST/TDS/TCS/custom tax types. Existing records with the seed names are skipped; the command does not overwrite user changes.

The seeder does not create company-specific GST registrations, PAN/GSTIN data, statutory HSN/SAC catalogs, TDS/TCS rates or thresholds, GST rate templates, opening balances, inventory items, or posted accounting/stock transactions. Those values depend on the legal entity, business, applicable tax notifications, and actual opening books. Configure and verify them before using tax calculation or posting. The seeder is for a development or newly initialized database, not a production migration.

The command requires these DocTypes to be published and migrated: AccountGroup, AccountLedger, FiscalYear, AccountingPeriod, CostCenter, VoucherType, UnitOfMeasure, UnitOfMeasureConversion, ItemGroup, Warehouse, GSTTaxCategory, and TaxType.

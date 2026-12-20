# Development seed data

The TestDocument seeder is an explicit development command. It is never run during application startup.

## Prepare the DocType

From the repository root:

```bash
go run ./cmd/nodra doctype validate doctypes/custom/TestDocument/doctype.json
go run ./cmd/nodra doctype publish doctypes/custom/TestDocument/doctype.json
go run ./cmd/nodra db migrate
```

If the DocType is already published, publishing it again creates a new metadata revision. Run the publish command only when you have changed the definition.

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

The seeder creates deterministic names from `TD-DEMO-0001` onward and skips records that already exist. It uses the normal runtime create path with the Administrator role, so metadata validation and DocType create permission checks still apply. Run it again after increasing `--count` to add the next records.

The sample data deliberately varies category, priority, operational status, workflow state, due date, amount and active flag. It includes Draft, Pending Review, Approved, Rejected and Cancelled workflow states.

## Permissions and workflow

TestDocument defines permissions for Administrator, System Manager, Sales Manager, Reviewer, Sales User and Employee. Its workflow metadata defines the allowed transitions and the roles assigned to each transition. Roles must also be assigned to users in the application's role management before those users can exercise the corresponding permissions.

This metadata makes the permission matrix and workflow definition available to the DocType manager/detail view. The current generic document lifecycle exposes Submit and Cancel; custom workflow transition execution is a separate runtime capability and is not implied by the presence of transition metadata.

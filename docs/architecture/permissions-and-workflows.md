# Permissions and Workflow Architecture

## Decision

Nodra Desk will use one server-side authorization model shared by Desktop and HTTP transports. The existing Runtime remains the enforcement boundary. Authentication continues to identify the user and assigned roles; authorization data is loaded from the database.

This is an incremental change to the current architecture, not a replacement of the Runtime, metadata registry, authentication, or transport layers.

## Responsibilities

### DocType metadata

A DocType definition describes document structure and behavior only:

- fields and field properties
- naming rules
- submittable behavior
- workflow state field, states, and transitions

It must not contain role grants, user restrictions, or transition role assignments.

A workflow transition is declarative: `from`, `action`, and `to`. The transition's authorization is stored separately.

### Role permissions

Role permissions are database records scoped to a role and DocType. The initial actions are:

- Read
- Create
- Write
- Delete
- Submit
- Cancel

No grant is implied by another grant. In particular, Write does not imply Submit, and Submit does not imply a workflow transition.

The default is deny. A user may perform a DocType action when at least one of their assigned roles grants that action, subject to user-level record restrictions.

### User permissions

User permissions restrict the records a user may access through a linked value such as Company, Branch, Department, or Owner.

The first implementation should support explicit user + applicable DocType + link field + allowed value records. Multiple allowed values for the same field are alternatives (OR). Different restricted fields are combined (AND). A user with no restriction for a field is not restricted by that field.

The same scope must apply to list results and direct document reads/updates/deletes. A hidden frontend row is not an authorization boundary.

### Workflow permissions

Workflow definitions stay in DocType metadata. Workflow permissions are database records that grant a role permission to execute a named transition for a DocType.

A transition must satisfy all of the following:

1. The current document state matches the transition's `from` state.
2. The user's assigned roles grant that exact transition.
3. The user is allowed to access the target record.
4. The resulting state is persisted by the server.

Workflow permission is separate from ordinary Write permission.

## Runtime enforcement

Keep one authorization service and use it from the existing Runtime operations. HTTP and Desktop adapters must continue deriving the actor and roles from the authenticated session; client-supplied role names must never be trusted.

The authorization service should expose clear checks for:
- DocType action
- record scope
- workflow transition

Avoid permission logic in React components, transport handlers, or DocType metadata parsing. Avoid dynamic code evaluation for conditions.

## Database model direction

Use normalized Ent entities and relations rather than a JSON permission array on Role:

- RolePermission: role, DocType, action flags
- UserPermission: user, DocType (optional wildcard), field, allowed value
- WorkflowPermission: role, DocType, transition/action

Add uniqueness constraints for the natural keys and indexes for the lookup paths used during authorization. Role assignment remains the existing User <-> Role relation.

Existing permission JSON data must be migrated or deliberately seeded before it is removed. Existing installations must not silently lose access configuration.

## Administration UI

Add a Security section to the existing application navigation.

### Role Permissions

A searchable matrix:
- choose a Role
- rows are published DocTypes, grouped by module
- columns are Read, Create, Write, Delete, Submit, Cancel
- save changes explicitly and show unsaved changes
- support quick search and module filtering

### User Permissions

A focused list and editor:
- choose a User
- add a restriction by DocType (or all applicable DocTypes), Link field, and allowed value
- show existing restrictions with edit/remove actions
- use the existing searchable Link field for linked values

### Workflow Permissions

A focused matrix/editor:
- choose a DocType
- show its configured transitions (From, Action, To)
- assign one or more Roles to each transition
- clearly distinguish workflow access from document Write permission

The UI is an administration interface, not the security enforcement layer. Save operations must use authenticated backend APIs and return validation errors from the server.

## Delivery sequence

1. Add architecture tests and remove role grants from DocType definitions while retaining workflow transitions.
2. Add normalized Ent schemas, generate Ent code, and implement repositories.
3. Implement database-backed authorization while preserving Runtime and transport boundaries.
4. Add record-scope enforcement to list and direct document operations.
5. Add workflow transition authorization.
6. Add authenticated administration APIs.
7. Build the three administration screens and navigation.
8. Add migration/seed handling, integration tests, and run Go + frontend checks.

## Compatibility and safety

- Keep the existing Runtime and HTTP/Desktop adapters.
- Preserve existing Role assignments and user sessions.
- Migrate existing role permissions before dropping the legacy Role JSON field.
- Default deny on missing grants.
- Never trust roles supplied by the frontend.
- Test both allowed and denied paths, including direct API access and cross-user record access.

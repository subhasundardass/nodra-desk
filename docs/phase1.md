# Phase 1 API: DocType catalog and migration preview

Base URL in local development: `http://127.0.0.1:8080`.

The platform starts with an empty DocType catalog. It provides read, validation, and migration-preview endpoints for definitions published through the metadata repository. It does **not** create runtime DocTypes from application files, publish edits, execute DDL, or create/read business documents; those arrive in later phases.

All endpoints use the server's existing authentication behavior. If `NODRA_DESK_HTTP_TOKEN` is set, send `Authorization: Bearer <token>`. `/healthz` remains public. Requests and responses use JSON. DocType request bodies are limited to 1 MiB.

## Published DocTypes

### `GET /api/v1/meta/doctypes`

Returns all published DocTypes in name order.

```sh
curl http://127.0.0.1:8080/api/v1/meta/doctypes
```

Response `200 OK`:

```json
[
  {
    "definition": {
      "name": "SalesInvoice",
      "module": "App",
      "fields": []
    },
    "version": 1,
    "checksum": "<sha256>"
  }
]
```

The abbreviated `fields` above represents a published definition. A fresh installation returns an empty list until an application or developer publishes its first DocType. Version numbers start at 1. The checksum is SHA-256 of the normalized definition, including stable field IDs.

### `GET /api/v1/meta/doctypes/{name}`

Returns one published definition and its catalog version.

```sh
curl http://127.0.0.1:8080/api/v1/meta/doctypes/SalesInvoice
```

Response `200 OK` uses the same `VersionedDefinition` shape as the list item. Unknown or unpublished names return `404`:

```json
{"error":"doctype not found"}
```

## Validate a definition

### `POST /api/v1/meta/doctypes/validate`

Validates the submitted metadata without writing it to the catalog. Missing `field_id` values are filled deterministically in the returned normalized definition.

```sh
curl -X POST http://127.0.0.1:8080/api/v1/meta/doctypes/validate \
  -H 'Content-Type: application/json' \
  --data-binary @internal/modules/metadata/examples/SalesInvoice.json
```

Response `200 OK`:

```json
{
  "valid": true,
  "definition": {
    "name": "SalesInvoice",
    "module": "App",
    "fields": [
      {"field_id":"fld_<stable-hash>","fieldname":"buyer","label":"Buyer","fieldtype":"Link","options":"Party","reqd":true}
    ]
  }
}
```

Invalid JSON returns `400 Bad Request`; structurally invalid metadata returns `422 Unprocessable Entity`:

```json
{"error":"invalid DocType definition: fields[0].fieldname: must be unique"}
```

Validation covers names, fields, supported Phase 1 field types, field options, naming series, title/search fields, workflow states/transitions, and unique role permission entries. Link and child-table target names are checked for valid syntax; target existence is deferred until the related DocTypes are registered.

## Preview a migration

### `POST /api/v1/meta/doctypes/{name}/migration-plan`

Compares a proposed definition with the current published revision and returns structured operations. It never changes metadata or the database. The path name must equal `definition.name`.

```sh
curl -X POST http://127.0.0.1:8080/api/v1/meta/doctypes/SalesInvoice/migration-plan \
  -H 'Content-Type: application/json' \
  --data-binary @internal/modules/metadata/examples/SalesInvoice.json
```

Response `200 OK`:

```json
{
  "doctype": "SalesInvoice",
  "from_version": 1,
  "to_version": 2,
  "checksum": "<sha256>",
  "breaking": false,
  "executable": false,
  "operations": [
    {"kind":"metadata_only_change"}
  ]
}
```

The first version of a new DocType returns `from_version: 0` and operations describing the table and fields that a future migration runner would need to create. Type changes and field removals are marked as breaking. Child-table storage is reported as a dependency. Plans are advisory until a later phase implements reviewed publication and execution.

Malformed JSON returns `400`; a path/body name mismatch returns `400`; invalid definitions return `422`.

## Supported Phase 1 metadata

DocType properties: `name`, `module`, `description`, `naming_rule`, `naming_series`, `is_submittable`, `is_child`, `is_single`, `is_tree`, `is_virtual`, `title_field`, `search_fields`, `fields`, `workflow`, and `permissions`.

Field types: `Data`, `SmallText`, `Text`, `Link`, `Date`, `Select`, `Table`, `Int`, `Float`, `Currency`, `Check`, `Datetime`, and `JSON`. Fields support `field_id`, `fieldname`, `label`, `options`, `reqd`, `read_only`, `in_list_view`, `in_standard_filter`, `precision`, and `default`.

The optional `internal/platform/metadata/examples/SalesInvoice.json` fixture demonstrates series naming, Link and Table references, calculated/read-only fields, a select workflow with transitions, and role permissions. It is an example only and is not loaded or published automatically. Phase 1 stores metadata; it does not yet execute invoice workflows, enforce document permissions, or render forms.

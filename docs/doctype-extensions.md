# DocType extensions

An application can extend a Core DocType without defining a second physical table.
The application declares a DocType with the same `name`, its own `module`,
`extended: true`, and only the additional `fields`.

Example application definition:

```json
{
  "name": "User",
  "module": "HR",
  "extended": true,
  "fields": [
    {
      "fieldname": "employee_id",
      "label": "Employee ID",
      "fieldtype": "Data",
      "reqd": true
    },
    {
      "fieldname": "department",
      "label": "Department",
      "fieldtype": "Link",
      "options": "Department"
    }
  ]
}
```

The Core `User` definition remains authoritative for naming, lifecycle,
workflow, permissions, and other DocType-level settings. Extensions may only
add fields. A duplicate field name or field ID, a missing base DocType, or an
attempt to override protected DocType settings is rejected. The registry
publishes one merged `User` definition, so schema mapping sees the combined
field set and creates/updates the Core physical table rather than a second
`tbl_user` table.

The metadata loader must supply both the Core definition and application
extension definitions to the registry snapshot. Extension definitions are
source overlays; they are not independently addressable runtime DocTypes.

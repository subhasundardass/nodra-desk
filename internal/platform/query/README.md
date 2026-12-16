# Query builder

The `query` package builds parameterized SELECT statements for SQLite and
PostgreSQL. It validates and quotes identifiers, binds all values, and avoids
a raw-SQL escape hatch.

## Example

```go
result, err := query.New(query.Postgres).
    Select("name", "customer", "grand_total").
    From("sales_invoice").
    Where("docstatus", query.Equal, 1).
    WhereGroup(func(q *query.Builder) {
        q.Where("status", query.Equal, "Open").
            OrWhere("status", query.Equal, "Pending")
    }).
    OrderBy("posting_date", query.Desc).
    Limit(50).
    Offset(0).
    Compile()
if err != nil {
    return err
}

rows, err := db.QueryContext(ctx, result.SQL, result.Args...)
```

## Supported operations

- Comparisons: `=`, `!=`, `>`, `>=`, `<`, `<=`
- Text: `LIKE`, `ILIKE` (case-insensitive emulation on SQLite)
- Sets and ranges: `IN`, `NOT IN`, `BETWEEN`
- Null checks: `IS NULL`, `IS NOT NULL`
- Aggregates: COUNT, SUM, AVG, MIN, MAX (with explicit aliases).
- Nested AND/OR groups, inner/left joins, grouping, HAVING, sorting,
  DISTINCT, LIMIT and OFFSET.

Pass a scalar for ordinary comparisons, a two-element `[]any` for BETWEEN,
and a `[]any` for IN/NOT IN. Empty IN compiles to a false predicate and empty
NOT IN to a true predicate.

The query builder protects SQL syntax; it does not decide whether a user may
read a field. Runtime code must still validate every field, join, sort, and
group key against the published DocType metadata and enforce permissions
before executing a compiled query.

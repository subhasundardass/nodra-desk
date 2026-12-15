# Query Engine Performance Checks

The Query Engine has compiler and SQLite executor benchmarks. They are intended to be run on a stable development machine and compared across commits; benchmark timings are not treated as portable pass/fail thresholds.

## Run the benchmarks

```sh
go test ./internal/platform/query -run '^$' -bench 'Benchmark(Compiler|Executor)' -benchmem
```

- `BenchmarkCompilerNestedFiltersAndRelatedSort` measures metadata validation, nested AND/OR compilation, parameter binding, Link joins, and multi-column sort generation.
- `BenchmarkExecutorList10K` loads 10,000 representative invoices into SQLite, creates a composite filter/sort index, then measures filtered, sorted, paginated execution including the matching-record count.

## Run correctness and race checks

```sh
go test ./internal/platform/query -count=1
go test -race ./internal/platform/query
```

## Compare changes

Use the same Go version, operating system, SQLite driver, and machine. Run each benchmark several times and compare with `benchstat` rather than relying on a single run. Record the commit SHA and command alongside the output.

The executor benchmark intentionally includes the count query because report previews display a total count alongside each page. This measures the actual preview path rather than only the SELECT page query.

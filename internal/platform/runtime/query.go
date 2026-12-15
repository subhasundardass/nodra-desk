package runtime

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/query"
)

const reportExportMaxRows = 10000
const reportExportPageSize = 500

func (r *Runtime) queryDefinitions(request Request) (metadata.Definition, map[string]metadata.Definition, error) {
	if r == nil || r.queries == nil || r.metadata == nil {
		return metadata.Definition{}, nil, errors.New("runtime query engine is not configured")
	}
	published, err := r.metadata.GetPublished(request.Resource)
	if err != nil { return metadata.Definition{}, nil, err }
	related := make(map[string]metadata.Definition)
	for _, item := range r.metadata.ListPublished() { related[item.Definition.Name] = item.Definition }
	return published.Definition, related, nil
}

// Query executes a metadata-validated query after checking the caller's read
// permission against the registered DocType resource.
func (r *Runtime) Query(ctx context.Context, request Request, queryRequest query.Request) (query.Result, error) {
	if err := r.Validate(request, "read"); err != nil { return query.Result{}, err }
	def, related, err := r.queryDefinitions(request)
	if err != nil { return query.Result{}, err }
	result, err := r.queries.List(ctx, def, related, queryRequest)
	if err != nil { return query.Result{}, fmt.Errorf("query %s: %w", request.Resource, err) }
	return result, nil
}

// QueryPage executes one bounded page without calculating a total count.
// It is intended for chunked exports and other sequential data consumers.
func (r *Runtime) QueryPage(ctx context.Context, request Request, queryRequest query.Request) ([]map[string]any, error) {
	if err := r.Validate(request, "read"); err != nil { return nil, err }
	def, related, err := r.queryDefinitions(request)
	if err != nil { return nil, err }
	rows, err := r.queries.Page(ctx, def, related, queryRequest)
	if err != nil { return nil, fmt.Errorf("query page %s: %w", request.Resource, err) }
	return rows, nil
}

// ValidateQuery checks read permission and query metadata without running SQL.
func (r *Runtime) ValidateQuery(ctx context.Context, request Request, queryRequest query.Request) error {
	if err := r.Validate(request, "read"); err != nil { return err }
	def, related, err := r.queryDefinitions(request)
	if err != nil { return err }
	return r.queries.Validate(def, related, queryRequest)
}

// ExportCSV streams a bounded, permission-checked report into CSV. It avoids
// running a COUNT query for every chunk and caps exports at 10,000 rows.
func (r *Runtime) ExportCSV(ctx context.Context, request Request, queryRequest query.Request) (string, bool, error) {
	if err := r.Validate(request, "read"); err != nil { return "", false, err }
	def, related, err := r.queryDefinitions(request)
	if err != nil { return "", false, err }
	queryRequest.Limit = reportExportPageSize
	queryRequest.Offset = 0
	if err := r.queries.Validate(def, related, queryRequest); err != nil { return "", false, err }

	columns := reportColumns(def, queryRequest)
	var buffer bytes.Buffer
	buffer.WriteString("\uFEFF")
	writer := csv.NewWriter(&buffer)
	if err := writer.Write(columns); err != nil { return "", false, err }

	written := 0
	for written < reportExportMaxRows {
		queryRequest.Offset = written
		rows, err := r.queries.Page(ctx, def, related, queryRequest)
		if err != nil { return "", false, fmt.Errorf("export report page: %w", err) }
		for _, row := range rows {
			record := make([]string, len(columns))
			for i, column := range columns { record[i] = safeCSVValue(row[column]) }
			if err := writer.Write(record); err != nil { return "", false, err }
			written++
		}
		if len(rows) < reportExportPageSize { break }
	}
	truncated := false
	if written == reportExportMaxRows {
		queryRequest.Limit = 1
		queryRequest.Offset = reportExportMaxRows
		more, err := r.queries.Page(ctx, def, related, queryRequest)
		if err != nil { return "", false, fmt.Errorf("check report export limit: %w", err) }
		truncated = len(more) > 0
	}
	writer.Flush()
	if err := writer.Error(); err != nil { return "", false, err }
	return buffer.String(), truncated, nil
}

func reportColumns(def metadata.Definition, request query.Request) []string {
	columns := make([]string, 0)
	seen := make(map[string]bool)
	appendColumn := func(name string) {
		if name != "" && !seen[name] { columns = append(columns, name); seen[name] = true }
	}
	if len(request.Aggregates) > 0 {
		for _, field := range request.GroupBy { appendColumn(field) }
		for _, aggregate := range request.Aggregates {
			alias := aggregate.Alias
			if alias == "" { alias = strings.ToLower(aggregate.Function)+"_"+strings.ReplaceAll(aggregate.Field, ".", "_"); if aggregate.Field == "*" { alias = "count_all" } }
			appendColumn(alias)
		}
		return columns
	}
	if len(request.Fields) > 0 {
		for _, field := range request.Fields { appendColumn(field) }
		return columns
	}
	appendColumn("name")
	for _, field := range def.Fields {
		if field.InListView && field.Fieldtype != "Table" { appendColumn(field.Fieldname) }
	}
	return columns
}

func safeCSVValue(value any) string {
	if value == nil { return "" }
	text := fmt.Sprint(value)
	if _, ok := value.(string); ok && len(text) > 0 {
		first := text[0]
		if first == '=' || first == '+' || first == '-' || first == '@' || first == 9 || first == 13 {
			return "'" + text
		}
	}
	return text
}

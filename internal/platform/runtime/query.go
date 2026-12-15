package runtime

import (
	"context"
	"errors"
	"fmt"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/query"
)

// Query executes a metadata-validated query after checking the caller's read
// permission against the registered DocType resource.
func (r *Runtime) Query(ctx context.Context, request Request, queryRequest query.Request) (query.Result, error) {
	if r == nil || r.queries == nil || r.metadata == nil {
		return query.Result{}, errors.New("runtime query engine is not configured")
	}
	if err := r.Validate(request, "read"); err != nil { return query.Result{}, err }
	published, err := r.metadata.GetPublished(request.Resource)
	if err != nil { return query.Result{}, err }
	related := make(map[string]metadata.Definition)
	for _, item := range r.metadata.ListPublished() {
		related[item.Definition.Name] = item.Definition
	}
	result, err := r.queries.List(ctx, published.Definition, related, queryRequest)
	if err != nil { return query.Result{}, fmt.Errorf("query %s: %w", request.Resource, err) }
	return result, nil
}

// ValidateQuery checks read permission and query metadata without running the query.
func (r *Runtime) ValidateQuery(ctx context.Context, request Request, queryRequest query.Request) error {
	if r == nil || r.queries == nil || r.metadata == nil { return errors.New("runtime query engine is not configured") }
	if err := r.Validate(request, "read"); err != nil { return err }
	published, err := r.metadata.GetPublished(request.Resource)
	if err != nil { return err }
	related := make(map[string]metadata.Definition)
	for _, item := range r.metadata.ListPublished() { related[item.Definition.Name] = item.Definition }
	return r.queries.Validate(published.Definition, related, queryRequest)
}

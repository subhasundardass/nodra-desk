package audit

import (
	"context"
	"errors"
	"testing"
)

type queryMockRepository struct {
	mockRepository
	entries []Entry
	total int
	filter Filter
	listErr error
}

func (r *queryMockRepository) List(ctx context.Context, filter Filter) ([]Entry, int, error) {
	r.filter = filter
	return r.entries, r.total, r.listErr
}

func TestServiceRecordRedactsSensitiveValues(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)
	entry := Entry{Actor: "user:1", Action: "update", Resource: "User", Changes: map[string]any{
		"password": "plain-text", "apiKey": "key-value",
		"profile": map[string]any{"access_token": "token-value", "name": "Alice"},
		"items": []any{map[string]any{"client_secret": "secret-value"}},
	}}
	if err := service.Record(context.Background(), entry); err != nil { t.Fatal(err) }
	got := repository.entry.Changes
	if got["password"] != "[REDACTED]" || got["apiKey"] != "[REDACTED]" { t.Fatalf("top-level secrets not redacted: %#v", got) }
	profile := got["profile"].(map[string]any)
	if profile["access_token"] != "[REDACTED]" || profile["name"] != "Alice" { t.Fatalf("nested values: %#v", profile) }
	items := got["items"].([]any)
	if items[0].(map[string]any)["client_secret"] != "[REDACTED]" { t.Fatalf("array secret: %#v", items) }
}

func TestServiceListAppliesBoundsAndFilters(t *testing.T) {
	repository := &queryMockRepository{total: 135, entries: []Entry{{ID: "a"}}}
	service := NewService(repository)
	entries, total, err := service.List(context.Background(), Filter{Actor: " user:4 ", Resource: "SalesInvoice", Limit: 500, Offset: 50})
	if err != nil { t.Fatal(err) }
	if total != 135 || len(entries) != 1 { t.Fatalf("List() = %d entries, total %d", len(entries), total) }
	if repository.filter.Limit != 100 || repository.filter.Offset != 50 || repository.filter.Actor != "user:4" { t.Fatalf("normalized filter = %+v", repository.filter) }
}

func TestServiceListRejectsInvalidFilters(t *testing.T) {
	repository := &queryMockRepository{}
	service := NewService(repository)
	_, _, err := service.List(context.Background(), Filter{Offset: -1})
	if err == nil { t.Fatal("expected negative offset to be rejected") }
	if repository.filter.Offset != 0 { t.Fatal("repository should not be called for invalid filter") }
}

func TestServiceListPropagatesRepositoryError(t *testing.T) {
	expected := errors.New("query failed")
	service := NewService(&queryMockRepository{listErr: expected})
	_, _, err := service.List(context.Background(), Filter{})
	if !errors.Is(err, expected) { t.Fatalf("List() error = %v, want %v", err, expected) }
}

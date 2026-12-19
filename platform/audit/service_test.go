package audit

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// mockRepository stores entries for testing.
type mockRepository struct {
	entry Entry
	err   error
	calls int
}

func (r *mockRepository) Create(ctx context.Context, entry Entry) error {
	r.calls++
	r.entry = entry
	return r.err
}

// TestServiceRecord verifies successful audit recording.
func TestServiceRecord(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	entry := Entry{
		ID:       "AUD-001",
		Actor:    "Administrator",
		Action:   "create",
		Resource: "SalesInvoice",
		Document: "INV-001",
	}

	if err := service.Record(context.Background(), entry); err != nil {
		t.Fatalf("Record() error = %v", err)
	}

	if repository.calls != 1 {
		t.Fatalf("Create() calls = %d, want 1", repository.calls)
	}

	if !reflect.DeepEqual(repository.entry, entry) {
		t.Fatalf("stored entry = %+v, want %+v", repository.entry, entry)
	}
}

// TestServiceRecordRejectsInvalidEntry verifies required fields.
func TestServiceRecordRejectsInvalidEntry(t *testing.T) {
	tests := []struct {
		name  string
		entry Entry
	}{
		{
			name:  "missing actor",
			entry: Entry{Action: "create", Resource: "SalesInvoice"},
		},
		{
			name:  "missing action",
			entry: Entry{Actor: "Administrator", Resource: "SalesInvoice"},
		},
		{
			name:  "missing resource",
			entry: Entry{Actor: "Administrator", Action: "create"},
		},
		{
			name: "whitespace actor",
			entry: Entry{
				Actor: " ", Action: "create", Resource: "SalesInvoice",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &mockRepository{}
			service := NewService(repository)

			if err := service.Record(context.Background(), test.entry); err == nil {
				t.Fatal("Record() should return an error")
			}

			if repository.calls != 0 {
				t.Fatal("repository should not be called for invalid entries")
			}
		})
	}
}

// TestServiceRecordPropagatesRepositoryError verifies storage errors.
func TestServiceRecordPropagatesRepositoryError(t *testing.T) {
	expectedError := errors.New("database unavailable")
	repository := &mockRepository{err: expectedError}
	service := NewService(repository)

	entry := Entry{
		Actor:    "Administrator",
		Action:   "create",
		Resource: "SalesInvoice",
	}

	err := service.Record(context.Background(), entry)
	if !errors.Is(err, expectedError) {
		t.Fatalf("Record() error = %v, want %v", err, expectedError)
	}
}

// TestNilService verifies nil service handling.
func TestNilService(t *testing.T) {
	var service *Service

	err := service.Record(context.Background(), Entry{})
	if err == nil {
		t.Fatal("Record() on nil service should return an error")
	}
}

// TestNilRepository verifies nil repository handling.
func TestNilRepository(t *testing.T) {
	service := NewService(nil)

	err := service.Record(context.Background(), Entry{
		Actor:    "Administrator",
		Action:   "create",
		Resource: "SalesInvoice",
	})

	if err == nil {
		t.Fatal("Record() with nil repository should return an error")
	}
}

package documents

import (
	"testing"
)

func TestNewDocument(t *testing.T) {
	document := NewDocument("SalesInvoice", nil)

	if document.DocType != "SalesInvoice" {
		t.Fatalf("expected SalesInvoice, got %q", document.DocType)
	}

	if document.Values == nil {
		t.Fatal("expected initialized document values")
	}

	if document.DocStatus != DocStatusDraft {
		t.Fatalf("expected draft status, got %d", document.DocStatus)
	}
}

func TestValidateDocument(t *testing.T) {
	tests := []struct {
		name    string
		doc     Document
		wantErr bool
	}{
		{
			name: "valid document",
			doc: Document{
				DocType: "SalesInvoice",
				Values:  map[string]any{"customer": "CUST-001"},
			},
		},
		{
			name: "missing doctype",
			doc: Document{
				Values: map[string]any{},
			},
			wantErr: true,
		},
		{
			name: "nil values",
			doc: Document{
				DocType: "SalesInvoice",
			},
			wantErr: true,
		},
		{
			name: "empty field name",
			doc: Document{
				DocType: "SalesInvoice",
				Values:  map[string]any{" ": "value"},
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateDocument(test.doc)
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidateDocument() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestDocumentLifecycle(t *testing.T) {
	document := NewDocument("SalesInvoice", map[string]any{
		"customer": "CUST-001",
	})
	document.Name = "INV-001"

	if err := document.Submit(); err != nil {
		t.Fatalf("Submit() error = %v", err)
	}

	if !document.IsSubmitted() {
		t.Fatal("expected document to be submitted")
	}

	if err := document.Cancel(); err != nil {
		t.Fatalf("Cancel() error = %v", err)
	}

	if !document.IsCancelled() {
		t.Fatal("expected document to be cancelled")
	}
}

func TestDocumentLifecycleRejectsInvalidTransitions(t *testing.T) {
	document := NewDocument("SalesInvoice", nil)

	if err := document.Submit(); err == nil {
		t.Fatal("expected submission to fail for an unsaved document")
	}

	document.Name = "INV-001"

	if err := document.Cancel(); err == nil {
		t.Fatal("expected cancellation to fail for a draft document")
	}
}

func TestNewDocumentCopiesValues(t *testing.T) {
	values := map[string]any{
		"customer": "CUST-001",
	}

	document := NewDocument("SalesInvoice", values)
	values["customer"] = "CUST-002"

	if document.Values["customer"] != "CUST-001" {
		t.Fatal("document values should be independent of the input map")
	}
}

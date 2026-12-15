package documents

import "time"

// Document represents a stored business document.
type Document struct {
	Name      string         `json:"name"`
	DocType   string         `json:"doctype"`
	Owner     string         `json:"owner"`
	Values    map[string]any `json:"values"`
	DocStatus int            `json:"docstatus"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Revision  int       `json:"revision"`
}

// ListOptions defines bounded, server-side document list options.
type ListOptions struct {
	Limit     int
	Offset    int
	Search    string
	Owner     string
	DocStatus *int
	SortBy    string
	Descending bool
}

// NewDocument creates an unsaved document with independent field values.
func NewDocument(docType string, values map[string]any) Document {
	copiedValues := make(map[string]any, len(values))
	for key, value := range values {
		copiedValues[key] = value
	}
	return Document{
		DocType: docType,
		Values: copiedValues,
		Revision: 1,
	}
}

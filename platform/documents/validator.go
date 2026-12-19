package documents

import (
	"errors"
	"strings"
)

// ValidateDocument checks the basic structure of a document.
func ValidateDocument(document Document) error {
	if strings.TrimSpace(document.DocType) == "" {
		return errors.New("document doctype is required")
	}

	if document.Values == nil {
		return errors.New("document values must be initialized")
	}

	for fieldName := range document.Values {
		if strings.TrimSpace(fieldName) == "" {
			return errors.New("document field name cannot be empty")
		}

		if fieldName != strings.TrimSpace(fieldName) {
			return errors.New("document field name cannot contain surrounding whitespace")
		}
	}

	return nil
}

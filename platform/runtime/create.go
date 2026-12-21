package runtime

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/metadata"
)

// Create validates, authorizes, and persists a new document.
func (r *Runtime) Create(ctx context.Context, request Request) error {
	_, err := r.CreateWithResult(ctx, request)
	return err
}

// CreateWithResult creates a document and returns its resolved document name.
func (r *Runtime) CreateWithResult(ctx context.Context, request Request) (string, error) {
	if r == nil || r.documents == nil {
		return "", errors.New("runtime document service is required")
	}

	publishedDefinition, documentName, err := r.resolveNewDocumentName(request.Resource, request.Document)
	if err != nil {
		return "", err
	}

	if err := r.Validate(request, "create"); err != nil {
		return "", err
	}

	document := documents.NewDocument(request.Resource, request.Values)
	document.Name = documentName
	if document.Values == nil {
		document.Values = make(map[string]any)
	}
	for _, field := range publishedDefinition.Fields {
		if _, exists := document.Values[field.Fieldname]; !exists && field.Default != nil {
			document.Values[field.Fieldname] = metadata.CloneFieldDefault(field.Default)
		}
	}

	// Validate caller-supplied values, including read-only restrictions.
	if err := r.validateDocument(ctx, document, request.Values); err != nil {
		return "", err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("before_create", &document); err != nil {
			return "", fmt.Errorf("before_create hook: %w", err)
		}
	}

	// Revalidate the final document after trusted hook modifications.
	if err := r.validateDocument(ctx, document, nil); err != nil {
		return "", err
	}
	if request.ActorID > 0 {
		document.Owner = strconv.Itoa(request.ActorID)
	}

	switch publishedDefinition.NamingRule {
	case "field":
		document.Name, err = documents.NameFromField(document.Values[publishedDefinition.NamingField])
		if err != nil {
			return "", fmt.Errorf("generate document name from %s: %w", publishedDefinition.NamingField, err)
		}
	case "hash":
		document.Name, err = documents.GenerateHashName()
		if err != nil {
			return "", err
		}
	}

	generatedName, err := r.documents.CreateWithNameSeries(ctx, publishedDefinition, document)
	if err != nil {
		return "", err
	}
	document.Name = generatedName

	if r.hooks != nil {
		if err := r.hooks.Run("after_create", &document); err != nil {
			return "", postCommitHookError("after_create", publishedDefinition.Name, document.Name, err)
		}
	}

	return document.Name, nil
}

package documents

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"github.com/incurl/nodra-desk/platform/metadata"
)

// Service handles document operations.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Create creates a new document.
func (s *Service) Create(ctx context.Context, document Document) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	return s.repo.Create(ctx, document)
}

// Get retrieves a document by DocType and name.
func (s *Service) Get(ctx context.Context, docType, name string) (Document, error) {
	if s == nil || s.repo == nil {
		return Document{}, errors.New("document repository is required")
	}
	if docType == "" || name == "" {
		return Document{}, errors.New("doctype and document name are required")
	}
	return s.repo.Get(ctx, docType, name)
}

// Submit submits an existing document and persists its new status.
func (s *Service) Submit(ctx context.Context, docType, name string) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	document, err := s.Get(ctx, docType, name)
	if err != nil {
		return err
	}
	if err := document.Submit(); err != nil {
		return err
	}
	return s.repo.Update(ctx, document)
}

// Cancel cancels an existing document and persists its new status.
func (s *Service) Cancel(ctx context.Context, docType, name string) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	document, err := s.Get(ctx, docType, name)
	if err != nil {
		return err
	}
	if err := document.Cancel(); err != nil {
		return err
	}
	return s.repo.Update(ctx, document)
}

// Update saves changes to an existing document.
func (s *Service) Update(ctx context.Context, document Document) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	if document.Name == "" {
		return errors.New("document name is required for update")
	}
	return s.repo.Update(ctx, document)
}

// Delete removes a document.
func (s *Service) Delete(ctx context.Context, docType, name string) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	if docType == "" || name == "" {
		return errors.New("doctype and document name are required")
	}
	return s.repo.Delete(ctx, docType, name)
}

// ListPhysical returns records from the physical table generated for the
// published DocType definition.
func (s *Service) ListPhysical(ctx context.Context, definition metadata.Definition, options ListOptions) (ListResult, error) {
	if s == nil || s.repo == nil {
		return ListResult{}, errors.New("document repository is required")
	}
	return s.repo.ListPhysical(ctx, definition, options)
}

// SearchLinkOptions searches documents for a Link field.
func (s *Service) SearchLinkOptions(ctx context.Context, docType, query string, searchFields []string, titleField string, limit int) ([]LinkOption, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("document repository is required")
	}
	return s.repo.SearchLinkOptions(ctx, docType, query, searchFields, titleField, limit)
}

func (s *Service) ListGeneric(ctx context.Context, docType string, options ListOptions) (ListResult, error) {
	if s == nil || s.repo == nil {
		return ListResult{}, errors.New("document repository is required")
	}
	return s.repo.ListGeneric(ctx, docType, options)
}

var ErrNotConfigured = errors.New("physical document service is not configured")

func (s *Service) CreatePhysical(ctx context.Context, definition metadata.Definition, document Document) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	return s.repo.CreatePhysical(ctx, definition, document)
}

func (s *Service) GetPhysical(ctx context.Context, definition metadata.Definition, name string) (Document, error) {
	if s == nil || s.repo == nil {
		return Document{}, ErrNotConfigured
	}
	return s.repo.GetPhysical(ctx, definition, name)
}

func (s *Service) UpdatePhysical(ctx context.Context, definition metadata.Definition, document Document) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	return s.repo.UpdatePhysical(ctx, definition, document)
}

func (s *Service) DeletePhysical(ctx context.Context, definition metadata.Definition, name string) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	return s.repo.DeletePhysical(ctx, definition, name)
}

func (s *Service) SearchLinkOptionsPhysical(ctx context.Context, definition metadata.Definition, search string, limit int) ([]LinkOption, error) {
	if s == nil || s.repo == nil {
		return nil, ErrNotConfigured
	}
	return s.repo.SearchLinkOptionsPhysical(ctx, definition, search, limit)
}

// CreateForDefinition writes through the backend selected for this DocType.
func (s *Service) CreateForDefinition(ctx context.Context, definition metadata.Definition, doc Document) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	if doc.Values == nil {
		doc.Values = make(map[string]any)
	}
	for _, field := range definition.Fields {
		if _, exists := doc.Values[field.Fieldname]; !exists && field.Default != nil {
			doc.Values[field.Fieldname] = metadata.CloneFieldDefault(field.Default)
		}
		if field.ReadOnly {
			delete(doc.Values, field.Fieldname)
			if field.Default != nil {
				doc.Values[field.Fieldname] = metadata.CloneFieldDefault(field.Default)
			}
		}
	}
	if err := validateDefinitionValues(definition, doc.Values); err != nil {
		return err
	}
	if (StorageResolver{}).Resolve(definition) == GenericStorage {
		return s.Create(ctx, doc)
	}
	return s.CreatePhysical(ctx, definition, doc)
}

// GetForDefinition reads through the backend selected for this DocType.
func (s *Service) GetForDefinition(ctx context.Context, definition metadata.Definition, name string) (Document, error) {
	if (StorageResolver{}).Resolve(definition) == GenericStorage {
		return s.Get(ctx, definition.Name, name)
	}
	return s.GetPhysical(ctx, definition, name)
}

// UpdateForDefinition updates through the backend selected for this DocType.
func (s *Service) UpdateForDefinition(ctx context.Context, definition metadata.Definition, doc Document) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	current, err := s.GetForDefinition(ctx, definition, doc.Name)
	if err != nil {
		return err
	}
	merged := make(map[string]any, len(current.Values)+len(doc.Values))
	for key, value := range current.Values {
		merged[key] = value
	}
	for key, value := range doc.Values {
		merged[key] = value
	}
	for _, field := range definition.Fields {
		if field.ReadOnly {
			if submitted, exists := doc.Values[field.Fieldname]; exists && !sameFieldValue(submitted, current.Values[field.Fieldname]) {
				return fmt.Errorf("field %q is read-only", field.Fieldname)
			}
			merged[field.Fieldname] = current.Values[field.Fieldname]
		}
	}
	doc.Values = merged
	if err := validateDefinitionValues(definition, doc.Values); err != nil {
		return err
	}
	if (StorageResolver{}).Resolve(definition) == GenericStorage {
		return s.Update(ctx, doc)
	}
	return s.UpdatePhysical(ctx, definition, doc)
}

func validateDefinitionValues(definition metadata.Definition, values map[string]any) error {
	for _, field := range definition.Fields {
		value, exists := values[field.Fieldname]
		empty := !exists || value == nil || value == ""
		if text, ok := value.(string); ok && strings.TrimSpace(text) == "" {
			empty = true
		}
		if field.Required && empty {
			return fmt.Errorf("field %q is required", field.Label)
		}
	}
	return nil
}

func sameFieldValue(left, right any) bool {
	return fmt.Sprintf("%#v", left) == fmt.Sprintf("%#v", right)
}

// DeleteForDefinition deletes through the backend selected for this DocType.
func (s *Service) DeleteForDefinition(ctx context.Context, definition metadata.Definition, name string) error {
	if (StorageResolver{}).Resolve(definition) == GenericStorage {
		return s.Delete(ctx, definition.Name, name)
	}
	return s.DeletePhysical(ctx, definition, name)
}

// ListForDefinition lists documents through the selected persistence backend.
func (s *Service) ListForDefinition(ctx context.Context, definition metadata.Definition, options ListOptions) (ListResult, error) {
	if (StorageResolver{}).Resolve(definition) == GenericStorage {
		options.SearchFields, options.TitleField = searchableListFields(definition)
		return s.ListGeneric(ctx, definition.Name, options)
	}
	return s.ListPhysical(ctx, definition, options)
}

// searchableListFields applies field-type search capabilities to generic
// storage, matching the checks performed by the physical list query.
func searchableListFields(definition metadata.Definition) ([]string, string) {
	fields := make([]string, 0, len(definition.SearchFields))
	seen := map[string]bool{"name": true}
	for _, name := range definition.SearchFields {
		if seen[name] {
			continue
		}
		seen[name] = true
		if definitionFieldSearchable(definition, name) {
			fields = append(fields, name)
		}
	}

	titleField := ""
	if definition.TitleField != "" && definition.TitleField != "name" &&
		definitionFieldSearchable(definition, definition.TitleField) {
		titleField = definition.TitleField
	}
	return fields, titleField
}

// searchableLinkFields keeps the display title independent from searchable fields.
func searchableLinkFields(definition metadata.Definition) ([]string, string) {
	searchFields, searchableTitle := searchableListFields(definition)
	if searchableTitle != "" {
		found := false
		for _, field := range searchFields {
			if field == searchableTitle {
				found = true
				break
			}
		}
		if !found {
			searchFields = append(searchFields, searchableTitle)
		}
	}
	return searchFields, definition.TitleField
}

func definitionFieldSearchable(definition metadata.Definition, name string) bool {
	for _, field := range definition.Fields {
		if field.Fieldname != name {
			continue
		}
		info, ok := metadata.LookupFieldType(field.Fieldtype)
		return ok && info.Searchable
	}
	return false
}

// SearchLinkOptionsForDefinition searches the selected persistence backend.
func (s *Service) SearchLinkOptionsForDefinition(ctx context.Context, definition metadata.Definition, query string, limit int) ([]LinkOption, error) {
	if (StorageResolver{}).Resolve(definition) == GenericStorage {
		searchFields, titleField := searchableLinkFields(definition)
		return s.SearchLinkOptions(ctx, definition.Name, query, searchFields, titleField, limit)
	}
	return s.SearchLinkOptionsPhysical(ctx, definition, query, limit)
}

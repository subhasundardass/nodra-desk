package audit

import (
	"context"
	"errors"
	"strings"
	"encoding/json"
)

// Service handles audit entry creation.
type Service struct {
	repository Repository
}

// NewService creates an audit service.
func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

// Record validates and stores an audit entry.
func (s *Service) Record(ctx context.Context, entry Entry) error {
	if s == nil || s.repository == nil {
		return errors.New("audit repository is required")
	}

	if strings.TrimSpace(entry.Actor) == "" {
		return errors.New("audit actor is required")
	}

	if strings.TrimSpace(entry.Action) == "" {
		return errors.New("audit action is required")
	}

	if strings.TrimSpace(entry.Resource) == "" {
		return errors.New("audit resource is required")
	}

	entry.Changes = sanitizeChanges(entry.Changes)
	return s.repository.Create(ctx, entry)
}


// List returns a bounded, newest-first audit log page.
func (s *Service) List(ctx context.Context, filter Filter) ([]Entry, int, error) {
	if s == nil || s.repository == nil { return nil, 0, errors.New("audit repository is required") }
	repository, ok := s.repository.(QueryRepository)
	if !ok { return nil, 0, errors.New("audit repository does not support queries") }
	filter.Actor = strings.TrimSpace(filter.Actor)
	filter.Action = strings.TrimSpace(filter.Action)
	filter.Resource = strings.TrimSpace(filter.Resource)
	filter.Document = strings.TrimSpace(filter.Document)
	if len(filter.Actor) > 120 || len(filter.Action) > 64 || len(filter.Resource) > 128 || len(filter.Document) > 160 {
		return nil, 0, errors.New("audit filter is too long")
	}
	if filter.Limit <= 0 { filter.Limit = 50 }
	if filter.Limit > 100 { filter.Limit = 100 }
	if filter.Offset < 0 || filter.Offset > 1000000 { return nil, 0, errors.New("audit offset is out of range") }
	if !filter.From.IsZero() && !filter.To.IsZero() && filter.From.After(filter.To) {
		return nil, 0, errors.New("audit date range is invalid")
	}
	return repository.List(ctx, filter)
}

func sanitizeChanges(values map[string]any) map[string]any {
	if values == nil { return nil }
	result := redactMap(values)
	encoded, err := json.Marshal(result)
	if err != nil { return map[string]any{"_redacted": "unserializable audit changes"} }
	if len(encoded) > 32768 { return map[string]any{"_truncated": true} }
	return result
}

func redactMap(values map[string]any) map[string]any {
	result := make(map[string]any, len(values))
	for key, value := range values {
		normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(key, "-", "_"), " ", "_"))
		if strings.Contains(normalized, "password") || strings.Contains(normalized, "token") ||
			strings.Contains(normalized, "secret") || strings.Contains(normalized, "authorization") ||
			strings.Contains(normalized, "credential") || strings.Contains(normalized, "api_key") || strings.Contains(normalized, "apikey") ||
			strings.Contains(normalized, "private_key") {
			result[key] = "[REDACTED]"
			continue
		}
		switch nested := value.(type) {
		case map[string]any:
			result[key] = redactMap(nested)
		case []map[string]any:
			items := make([]any, len(nested))
			for i, item := range nested { items[i] = redactMap(item) }
			result[key] = items
		case []any:
			items := make([]any, len(nested))
			for i, item := range nested {
				if object, ok := item.(map[string]any); ok { items[i] = redactMap(object) } else { items[i] = item }
			}
			result[key] = items
		default:
			result[key] = value
		}
	}
	return result
}

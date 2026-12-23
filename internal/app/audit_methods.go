package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	platformaudit "github.com/incurl/nodra-desk/platform/audit"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
)

func registerAuditMethods(resources *registry.Registry, methodRegistry *methods.Registry, service *platformaudit.Service) error {
	if resources == nil || methodRegistry == nil || service == nil { return fmt.Errorf("audit method dependencies are required") }
	if err := resources.Register(registry.Resource{Name: "Audit", Description: "Administrator audit log", Methods: []string{"Audit.list"}}); err != nil { return fmt.Errorf("register Audit resource: %w", err) }
	return methodRegistry.Register(methods.Method{
		Name: "Audit.list", Resource: "Audit", Description: "List audit log entries", Authenticated: true, RequiredRole: "Administrator", Action: "read",
		Handler: func(ctx context.Context, call methods.Call) (any, error) {
			values := call.Values
			filter := platformaudit.Filter{Actor: auditString(values, "actor"), Action: auditString(values, "action"), Resource: auditString(values, "resource"), Document: auditString(values, "document"), Limit: auditIntValue(values, "limit"), Offset: auditIntValue(values, "offset")}
			var err error
			if raw := auditString(values, "from"); raw != "" { filter.From, err = parseAuditDate(raw, false); if err != nil { return nil, fmt.Errorf("invalid audit start date") } }
			if raw := auditString(values, "to"); raw != "" { filter.To, err = parseAuditDate(raw, true); if err != nil { return nil, fmt.Errorf("invalid audit end date") } }
			entries, total, err := service.List(ctx, filter)
			if err != nil { return nil, err }
			limit := filter.Limit; if limit <= 0 { limit = 50 }; if limit > 100 { limit = 100 }
			return platformaudit.ListResult{Entries: entries, Total: total, Limit: limit, Offset: filter.Offset}, nil
		},
	})
}

func auditString(values map[string]any, key string) string { value, _ := values[key].(string); return strings.TrimSpace(value) }
func auditIntValue(values map[string]any, key string) int {
	switch value := values[key].(type) {
	case int: return value
	case int64: return int(value)
	case float64: if value == float64(int(value)) { return int(value) }
	case string: var parsed int; if _, err := fmt.Sscan(value, &parsed); err == nil { return parsed }
	}
	return 0
}
func parseAuditDate(value string, endOfDay bool) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		parsed, err := time.Parse(layout, value)
		if err == nil { if endOfDay && layout == "2006-01-02" { parsed = parsed.Add(24*time.Hour-time.Nanosecond) }; return parsed.UTC(), nil }
	}
	return time.Time{}, fmt.Errorf("invalid date")
}

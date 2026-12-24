package app

import (
	"context"
	"fmt"
	"strconv"
	"time"

	platformjob "github.com/incurl/nodra-desk/platform/job"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
)

func registerBackgroundJobMethods(resources *registry.Registry, methodRegistry *methods.Registry, engine *platformjob.Engine) error {
	if resources == nil || methodRegistry == nil || engine == nil {
		return fmt.Errorf("background job method dependencies are required")
	}
	names := []string{
		"BackgroundJob.list", "BackgroundJob.enqueue", "BackgroundJob.get",
		"BackgroundJob.cancel", "BackgroundJob.schedule_every", "BackgroundJob.cancel_schedule",
	}
	if err := resources.Register(registry.Resource{Name: "BackgroundJob", Description: "Background job and schedule management", Methods: names}); err != nil {
		return fmt.Errorf("register BackgroundJob resource: %w", err)
	}
	register := func(name, description string, handler methods.Handler) error {
		return methodRegistry.Register(methods.Method{Name: name, Resource: "BackgroundJob", Description: description,
			Authenticated: true, RequiredRole: "Administrator", Handler: handler})
	}
	if err := register("BackgroundJob.list", "List background jobs", func(ctx context.Context, call methods.Call) (any, error) {
		limit, err := intValue(call.Values, "limit", 50)
		if err != nil {
			return nil, err
		}
		offset, err := intValue(call.Values, "offset", 0)
		if err != nil {
			return nil, err
		}
		status, _ := call.Values["status"].(string)
		return engine.List(ctx, limit, offset, platformjob.Status(status))
	}); err != nil {
		return err
	}
	if err := register("BackgroundJob.enqueue", "Enqueue a background job", func(ctx context.Context, call methods.Call) (any, error) {
		name, _ := call.Values["name"].(string)
		payload := payloadValue(call.Values["payload"])
		queue, _ := call.Values["queue"].(string)
		priority, err := intValue(call.Values, "priority", 0)
		if err != nil {
			return nil, err
		}
		attempts, err := intValue(call.Values, "max_attempts", 0)
		if err != nil {
			return nil, err
		}
		timeout, err := intValue(call.Values, "timeout_seconds", 0)
		if err != nil {
			return nil, err
		}
		runAt := time.Time{}
		if raw, ok := call.Values["run_at"].(string); ok && raw != "" && raw != "0001-01-01T00:00:00Z" {
			runAt, err = time.Parse(time.RFC3339Nano, raw)
			if err != nil {
				return nil, fmt.Errorf("run_at must be an RFC3339 timestamp")
			}
		}
		id, err := engine.Enqueue(ctx, name, payload, platformjob.EnqueueOptions{Queue: queue, Priority: priority,
			RunAt: runAt, MaxAttempts: attempts, Timeout: time.Duration(timeout) * time.Second})
		if err != nil {
			return nil, err
		}
		return engine.Get(ctx, id)
	}); err != nil {
		return err
	}
	if err := register("BackgroundJob.get", "Get a background job", func(ctx context.Context, call methods.Call) (any, error) {
		id, _ := call.Values["id"].(string)
		return engine.Get(ctx, id)
	}); err != nil {
		return err
	}
	if err := register("BackgroundJob.cancel", "Cancel a background job", func(ctx context.Context, call methods.Call) (any, error) {
		id, _ := call.Values["id"].(string)
		return nil, engine.Cancel(ctx, id)
	}); err != nil {
		return err
	}
	if err := register("BackgroundJob.schedule_every", "Create a recurring background schedule", func(ctx context.Context, call methods.Call) (any, error) {
		name, _ := call.Values["name"].(string)
		payload := payloadValue(call.Values["payload"])
		queue, _ := call.Values["queue"].(string)
		priority, err := intValue(call.Values, "priority", 0)
		if err != nil {
			return nil, err
		}
		attempts, err := intValue(call.Values, "max_attempts", 0)
		if err != nil {
			return nil, err
		}
		timeout, err := intValue(call.Values, "timeout_seconds", 0)
		if err != nil {
			return nil, err
		}
		interval, err := intValue(call.Values, "interval_seconds", 0)
		if err != nil {
			return nil, err
		}
		return engine.ScheduleEvery(ctx, name, payload, time.Duration(interval)*time.Second,
			platformjob.EnqueueOptions{Queue: queue, Priority: priority, MaxAttempts: attempts, Timeout: time.Duration(timeout) * time.Second})
	}); err != nil {
		return err
	}
	if err := register("BackgroundJob.cancel_schedule", "Cancel a recurring background schedule", func(ctx context.Context, call methods.Call) (any, error) {
		id, _ := call.Values["id"].(string)
		return nil, engine.CancelSchedule(ctx, id)
	}); err != nil {
		return err
	}
	return nil
}

func intValue(values map[string]any, key string, fallback int) (int, error) {
	raw, exists := values[key]
	if !exists || raw == nil {
		return fallback, nil
	}
	switch value := raw.(type) {
	case int:
		return value, nil
	case int64:
		return int(value), nil
	case float64:
		if value != float64(int(value)) {
			return 0, fmt.Errorf("%s must be an integer", key)
		}
		return int(value), nil
	case string:
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return 0, fmt.Errorf("%s must be an integer", key)
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("%s must be an integer", key)
	}
}

func payloadValue(value any) platformjob.Payload {
	if payload, ok := value.(map[string]any); ok {
		return platformjob.Payload(payload)
	}
	return platformjob.Payload{}
}

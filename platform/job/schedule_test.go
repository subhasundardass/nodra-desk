package job_test

import (
	"context"
	"testing"
	"time"

	platformjob "github.com/incurl/nodra-desk/internal/platform/job"
)

func TestRecurringScheduleDispatchesDurableJob(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	schedule := platformjob.Schedule{ID: "schedule-1", Name: "reports.refresh", Queue: "default",
		Payload: platformjob.Payload{"scope": "daily"}, Attempts: 3, Timeout: time.Minute,
		Interval: time.Minute, NextRunAt: time.Now().Add(-time.Second)}
	if err := store.AddSchedule(ctx, schedule); err != nil {
		t.Fatal(err)
	}
	dispatched, err := store.DispatchDueSchedule(ctx)
	if err != nil || !dispatched {
		t.Fatalf("dispatch = %v, err=%v", dispatched, err)
	}
	dispatched, err = store.DispatchDueSchedule(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if dispatched {
		t.Fatal("schedule dispatched twice before its next interval")
	}
	claimed, ok, err := store.Claim(ctx, "", "schedule-lease", time.Minute)
	if err != nil || !ok {
		t.Fatalf("claim scheduled job: ok=%v err=%v", ok, err)
	}
	if claimed.Name != "reports.refresh" || claimed.Payload["scope"] != "daily" {
		t.Fatalf("scheduled job = %#v", claimed)
	}
	if err := store.RemoveSchedule(ctx, "schedule-1"); err != nil {
		t.Fatal(err)
	}
	if err := store.RemoveSchedule(ctx, "schedule-1"); err != platformjob.ErrNotFound {
		t.Fatalf("remove disabled schedule = %v", err)
	}
}

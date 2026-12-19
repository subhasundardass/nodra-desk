package job_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	platformjob "github.com/incurl/nodra-desk/internal/platform/job"
)

func newTestStore(t *testing.T) *platformjob.Store {
	t.Helper()
	db, err := sql.Open("sqlite", t.TempDir()+"/jobs.db")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	store, err := platformjob.NewStore(db, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestStoreEnqueueClaimComplete(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	now := time.Now().UTC()
	j := platformjob.Job{ID: "job-1", Name: "email.send", Queue: "default", Payload: platformjob.Payload{"to": "a@example.test"}, MaxAttempts: 3, Timeout: time.Minute, RunAt: now}
	if err := store.Enqueue(ctx, j); err != nil {
		t.Fatal(err)
	}
	claimed, ok, err := store.Claim(ctx, "", "lease-1", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || claimed.ID != "job-1" || claimed.Attempts != 1 {
		t.Fatalf("claimed = %#v, ok=%v", claimed, ok)
	}
	if err := store.Complete(ctx, claimed.ID, "lease-1", platformjob.Result{"sent": true}); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, "job-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != platformjob.StatusSucceeded || got.Result["sent"] != true {
		t.Fatalf("job = %#v", got)
	}
}

func TestStoreRetryAndCancel(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	j := platformjob.Job{ID: "job-2", Name: "report.build", Queue: "default", MaxAttempts: 2, Timeout: time.Minute}
	if err := store.Enqueue(ctx, j); err != nil {
		t.Fatal(err)
	}
	claimed, ok, err := store.Claim(ctx, "", "lease-2", time.Minute)
	if err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	if err := store.Fail(ctx, claimed.ID, "lease-2", "temporary", 0); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != platformjob.StatusQueued || got.Attempts != 1 {
		t.Fatalf("after retry = %#v", got)
	}
	if err := store.Cancel(ctx, j.ID); err != nil {
		t.Fatal(err)
	}
	got, err = store.Get(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != platformjob.StatusCancelled {
		t.Fatalf("status = %q", got.Status)
	}
	if err := store.Cancel(ctx, "missing"); !errors.Is(err, platformjob.ErrNotFound) {
		t.Fatalf("cancel missing = %v", err)
	}
}

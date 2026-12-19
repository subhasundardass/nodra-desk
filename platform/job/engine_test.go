package job_test

import (
	"context"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	platformjob "github.com/incurl/nodra-desk/internal/platform/job"
)

func TestEngineExecutesRegisteredHandler(t *testing.T) {
	store := newTestStore(t)
	engine, err := platformjob.NewEngine(store, nil, platformjob.Config{Concurrency: 2, PollInterval: 5 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Register("test.echo", func(ctx context.Context, payload platformjob.Payload) (platformjob.Result, error) {
		return platformjob.Result{"value": payload["value"]}, nil
	}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := engine.Start(ctx); err != nil {
		t.Fatal(err)
	}
	id, err := engine.Enqueue(ctx, "test.echo", platformjob.Payload{"value": "ok"}, platformjob.EnqueueOptions{})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		got, getErr := engine.Get(ctx, id)
		if getErr != nil {
			t.Fatal(getErr)
		}
		if got.Status == platformjob.StatusSucceeded {
			if got.Result["value"] != "ok" {
				t.Fatalf("result = %#v", got.Result)
			}
			shutdownCtx, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			if err := engine.Shutdown(shutdownCtx); err != nil {
				t.Fatal(err)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("job did not complete before deadline")
}

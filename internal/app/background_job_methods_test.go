package app

import (
	"context"
	"database/sql"
	"testing"

	platformjob "github.com/incurl/nodra-desk/platform/job"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
	_ "modernc.org/sqlite"
)

func TestRegisterBackgroundJobMethods(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store, err := platformjob.NewStore(db, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	engine, err := platformjob.NewEngine(store, nil, platformjob.Config{})
	if err != nil {
		t.Fatal(err)
	}

	resources := registry.NewRegistry()
	methodRegistry := methods.NewRegistry()
	if err := registerBackgroundJobMethods(resources, methodRegistry, engine); err != nil {
		t.Fatalf("register background job methods: %v", err)
	}
	resource, ok := resources.Get("BackgroundJob")
	if !ok {
		t.Fatal("BackgroundJob resource was not registered")
	}
	if len(resource.Methods) != 6 {
		t.Fatalf("registered %d methods, want 6", len(resource.Methods))
	}
	for _, name := range resource.Methods {
		method, exists := methodRegistry.Get(name)
		if !exists {
			t.Errorf("method %q was not registered", name)
			continue
		}
		if !method.Authenticated {
			t.Errorf("method %q must require authentication", name)
		}
		if method.RequiredRole != "Administrator" {
			t.Errorf("method %q role = %q, want Administrator", name, method.RequiredRole)
		}
		if method.Handler == nil {
			t.Errorf("method %q has no handler", name)
		}
	}
}

func TestIntValue(t *testing.T) {
	tests := []struct {
		name    string
		value   any
		want    int
		wantErr bool
	}{
		{name: "json integer", value: float64(12), want: 12},
		{name: "string integer", value: "7", want: 7},
		{name: "fraction", value: float64(1.5), wantErr: true},
		{name: "invalid string", value: "many", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := intValue(map[string]any{"limit": test.value}, "limit", 5)
			if (err != nil) != test.wantErr {
				t.Fatalf("intValue error = %v, wantErr %v", err, test.wantErr)
			}
			if err == nil && got != test.want {
				t.Fatalf("intValue = %d, want %d", got, test.want)
			}
		})
	}
}

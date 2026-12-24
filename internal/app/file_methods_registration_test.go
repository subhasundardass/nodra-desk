package app

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	platformfiles "github.com/incurl/nodra-desk/platform/files"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
	_ "modernc.org/sqlite"
)

func TestRegisterFileMethods(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "files.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repository, err := platformfiles.NewRepository(db, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	storage, err := platformfiles.NewLocalStorage(filepath.Join(t.TempDir(), "storage"))
	if err != nil {
		t.Fatal(err)
	}
	service, err := platformfiles.NewService(repository, storage, "local", platformfiles.DefaultMaxSize)
	if err != nil {
		t.Fatal(err)
	}

	resources := registry.NewRegistry()
	methodRegistry := methods.NewRegistry()
	runtime := platformruntime.New(resources, methodRegistry, nil, nil, nil, nil)
	if err := registerFileMethods(resources, methodRegistry, service, runtime); err != nil {
		t.Fatalf("register File methods: %v", err)
	}
	resource, ok := resources.Get("File")
	if !ok {
		t.Fatal("File resource was not registered")
	}
	if len(resource.Methods) != 3 {
		t.Fatalf("registered %d methods, want 3", len(resource.Methods))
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
		if method.Public {
			t.Errorf("method %q must not be public", name)
		}
	}
}

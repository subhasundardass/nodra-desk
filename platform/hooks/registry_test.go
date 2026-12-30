package hooks

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	_ "modernc.org/sqlite"
)

// TestRegistryRun verifies registered hooks execute in order.
func TestRegistryRun(t *testing.T) {
	registry := NewRegistry()
	var executed []string

	if err := registry.Register("document.create", func(document any) error {
		executed = append(executed, "first")
		return nil
	}); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if err := registry.Register("document.create", func(document any) error {
		executed = append(executed, "second")
		return nil
	}); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	document := map[string]any{"name": "INV-001"}

	if err := registry.Run("document.create", document); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	want := []string{"first", "second"}
	if !reflect.DeepEqual(executed, want) {
		t.Fatalf("executed = %v, want %v", executed, want)
	}
}

// TestRegistryRunStopsOnError verifies hook execution stops after an error.
func TestRegistryRunStopsOnError(t *testing.T) {
	registry := NewRegistry()
	expectedError := errors.New("hook failed")
	executed := 0

	if err := registry.Register("document.submit", func(document any) error {
		executed++
		return expectedError
	}); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if err := registry.Register("document.submit", func(document any) error {
		executed++
		return nil
	}); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	err := registry.Run("document.submit", nil)
	if !errors.Is(err, expectedError) {
		t.Fatalf("Run() error = %v, want %v", err, expectedError)
	}

	if executed != 1 {
		t.Fatalf("executed = %d, want 1", executed)
	}
}

// TestRegistryRejectsInvalidRegistration verifies invalid hooks are rejected.
func TestRegistryRejectsInvalidRegistration(t *testing.T) {
	registry := NewRegistry()

	if err := registry.Register("", func(document any) error {
		return nil
	}); err == nil {
		t.Fatal("Register() should reject an empty event")
	}

	if err := registry.Register("document.create", nil); err == nil {
		t.Fatal("Register() should reject a nil hook")
	}

	if err := registry.Register(" ", func(document any) error {
		return nil
	}); err == nil {
		t.Fatal("Register() should reject a whitespace event")
	}
}

// TestRegistryRunWithoutHooks verifies events without hooks succeed.
func TestRegistryRunWithoutHooks(t *testing.T) {
	registry := NewRegistry()

	if err := registry.Run("document.create", nil); err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}
}

// TestNilRegistry verifies nil registry handling.
func TestNilRegistry(t *testing.T) {
	var registry *Registry

	if err := registry.Register("document.create", func(document any) error {
		return nil
	}); err == nil {
		t.Fatal("Register() on nil registry should return an error")
	}

	if err := registry.Run("document.create", nil); err == nil {
		t.Fatal("Run() on nil registry should return an error")
	}
}


func TestRegistryRunTransactional(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	registry := NewRegistry()
	var executed []string
	if err := registry.RegisterTransactional("before_submit", func(ctx context.Context, tx *sql.Tx, document any) error {
		executed = append(executed, "first")
		return nil
	}); err != nil {
		t.Fatalf("RegisterTransactional() error = %v", err)
	}
	if err := registry.RegisterTransactional("before_submit", func(ctx context.Context, tx *sql.Tx, document any) error {
		executed = append(executed, "second")
		return nil
	}); err != nil {
		t.Fatalf("RegisterTransactional() error = %v", err)
	}
	if err := registry.RunTransactional(context.Background(), tx, "before_submit", nil); err != nil {
		t.Fatalf("RunTransactional() error = %v", err)
	}
	if !reflect.DeepEqual(executed, []string{"first", "second"}) {
		t.Fatalf("executed = %v, want [first second]", executed)
	}
}

func TestRegistryRunTransactionalRequiresTransaction(t *testing.T) {
	registry := NewRegistry()
	if err := registry.RunTransactional(context.Background(), nil, "before_submit", nil); err == nil {
		t.Fatal("RunTransactional() should reject a nil SQL transaction")
	}
}

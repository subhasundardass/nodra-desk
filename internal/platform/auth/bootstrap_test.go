package auth

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/enttest"
	"github.com/incurl/nodra-desk/ent/role"
	"github.com/incurl/nodra-desk/ent/user"
	_ "modernc.org/sqlite"
)

func newBootstrapTestClient(t *testing.T) *ent.Client {
	t.Helper()

	db, err := sql.Open("sqlite", "file:admin-bootstrap-test?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)

	client := enttest.NewClient(t, enttest.WithOptions(
		ent.Driver(entsql.OpenDB(dialect.SQLite, db)),
	))
	t.Cleanup(func() {
		_ = client.Close()
	})
	return client
}

func TestBootstrapAdministratorIsFirstRunOnly(t *testing.T) {
	ctx := context.Background()
	client := newBootstrapTestClient(t)

	const password = "a-long-test-password-123"

	if err := BootstrapAdministrator(ctx, client, "admin@example.com", password); err == nil ||
		!strings.Contains(err.Error(), "Administrator role does not exist") {
		t.Fatalf("expected missing Administrator role error, got %v", err)
	}

	adminRole, err := client.Role.Create().SetName("Administrator").Save(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := BootstrapAdministrator(ctx, client, "Admin@Example.com", password); err != nil {
		t.Fatalf("bootstrap Administrator: %v", err)
	}

	created, err := client.User.Query().
		Where(user.EmailEQ("admin@example.com")).
		WithRoles().
		Only(ctx)
	if err != nil {
		t.Fatalf("find created user: %v", err)
	}
	if !created.Active {
		t.Fatal("bootstrapped Administrator should be active")
	}
	if len(created.Edges.Roles) != 1 || created.Edges.Roles[0].ID != adminRole.ID {
		t.Fatalf("expected Administrator role assignment, got %#v", created.Edges.Roles)
	}

	if err := BootstrapAdministrator(ctx, client, "another@example.com", password); err == nil ||
		!strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected second bootstrap to be rejected, got %v", err)
	}

	count, err := client.User.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected exactly one user, got %d", count)
	}
}

func TestBootstrapAdministratorRejectsShortPassword(t *testing.T) {
	ctx := context.Background()
	client := newBootstrapTestClient(t)
	if _, err := client.Role.Create().SetName("Administrator").Save(ctx); err != nil {
		t.Fatal(err)
	}

	if err := BootstrapAdministrator(ctx, client, "admin@example.com", "short"); err == nil {
		t.Fatal("expected short password to be rejected")
	}
}

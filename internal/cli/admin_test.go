package cli

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/role"
	"github.com/incurl/nodra-desk/ent/session"
	"github.com/incurl/nodra-desk/ent/user"
	_ "modernc.org/sqlite"
)

func newAdminTestClient(t *testing.T) *ent.Client {
	t.Helper()

	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	if err := client.Schema.Create(context.Background()); err != nil {
		_ = client.Close()
		_ = db.Close()
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})
	return client
}

func TestNormalizeAdminEmail(t *testing.T) {
	got, err := normalizeAdminEmail(" Admin@Example.com ")
	if err != nil {
		t.Fatalf("normalizeAdminEmail returned error: %v", err)
	}
	if got != "admin@example.com" {
		t.Fatalf("normalizeAdminEmail() = %q, want %q", got, "admin@example.com")
	}

	for _, input := range []string{"", "not-an-email", "Admin <admin@example.com>", "admin@example.com\nother@example.com"} {
		if _, err := normalizeAdminEmail(input); err == nil {
			t.Errorf("normalizeAdminEmail(%q) expected an error", input)
		}
	}
}

func TestReadAdminPassword(t *testing.T) {
	got, err := readAdminPassword(strings.NewReader("  valid pass  \n"))
	if err != nil {
		t.Fatalf("readAdminPassword returned error: %v", err)
	}
	if got != "  valid pass  " {
		t.Fatalf("readAdminPassword() = %q; password whitespace should be preserved", got)
	}

	for _, input := range []string{"", "short\n", "valid-pass\nsecond-line\n"} {
		if _, err := readAdminPassword(strings.NewReader(input)); err == nil {
			t.Errorf("readAdminPassword(%q) expected an error", input)
		}
	}
}

func TestCreateFirstAdministrator(t *testing.T) {
	ctx := context.Background()
	client := newAdminTestClient(t)

	if err := createFirstAdministrator(ctx, client, "admin@example.com", "System Admin", "test-password-hash"); err != nil {
		t.Fatalf("create first Administrator: %v", err)
	}

	account, err := client.User.Query().
		Where(user.EmailEQ("admin@example.com")).
		WithRoles().
		Only(ctx)
	if err != nil {
		t.Fatalf("find created Administrator: %v", err)
	}
	if account.Name != "System Admin" || !account.Active || account.PasswordHash != "test-password-hash" {
		t.Fatalf("unexpected Administrator account: name=%q active=%v password_hash_set=%v", account.Name, account.Active, account.PasswordHash != "")
	}
	if len(account.Edges.Roles) != 1 || account.Edges.Roles[0].Name != administratorRoleName {
		t.Fatalf("expected Administrator role assignment, got %#v", account.Edges.Roles)
	}
}

func TestCreateFirstAdministratorRejectsExistingUser(t *testing.T) {
	ctx := context.Background()
	client := newAdminTestClient(t)

	_, err := client.User.Create().
		SetEmail("existing@example.com").
		SetPasswordHash("existing-password-hash").
		Save(ctx)
	if err != nil {
		t.Fatalf("create existing user: %v", err)
	}

	err = createFirstAdministrator(ctx, client, "admin@example.com", "Administrator", "test-password-hash")
	if err == nil || !strings.Contains(err.Error(), "an account already exists") {
		t.Fatalf("expected existing-account rejection, got %v", err)
	}

	roleCount, err := client.Role.Query().Count(ctx)
	if err != nil {
		t.Fatalf("count roles: %v", err)
	}
	if roleCount != 0 {
		t.Fatalf("rejected bootstrap should not create roles, got %d", roleCount)
	}
}

func TestResetAdministratorPasswordRevokesSessions(t *testing.T) {
	ctx := context.Background()
	client := newAdminTestClient(t)

	adminRole, err := client.Role.Create().SetName(administratorRoleName).Save(ctx)
	if err != nil {
		t.Fatalf("create Administrator role: %v", err)
	}
	account, err := client.User.Create().
		SetEmail("admin@example.com").
		SetPasswordHash("old-password-hash").
		AddRoleIDs(adminRole.ID).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Administrator user: %v", err)
	}
	_, err = client.Session.Create().
		SetTokenHash("existing-session-token-hash").
		SetExpiresAt(time.Now().Add(time.Hour)).
		SetUserID(account.ID).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Administrator session: %v", err)
	}

	if err := resetAdministratorPassword(ctx, client, "admin@example.com", "new-password-hash"); err != nil {
		t.Fatalf("reset Administrator password: %v", err)
	}

	updated, err := client.User.Get(ctx, account.ID)
	if err != nil {
		t.Fatalf("reload Administrator: %v", err)
	}
	if updated.PasswordHash != "new-password-hash" {
		t.Fatal("Administrator password hash was not updated")
	}
	sessionCount, err := client.Session.Query().
		Where(session.HasUserWith(user.IDEQ(account.ID))).
		Count(ctx)
	if err != nil {
		t.Fatalf("count remaining sessions: %v", err)
	}
	if sessionCount != 0 {
		t.Fatalf("expected all Administrator sessions to be revoked, got %d", sessionCount)
	}
}

func TestResetAdministratorPasswordRejectsNonAdministrator(t *testing.T) {
	ctx := context.Background()
	client := newAdminTestClient(t)

	account, err := client.User.Create().
		SetEmail("user@example.com").
		SetPasswordHash("old-password-hash").
		Save(ctx)
	if err != nil {
		t.Fatalf("create regular user: %v", err)
	}

	err = resetAdministratorPassword(ctx, client, "user@example.com", "new-password-hash")
	if err == nil || !strings.Contains(err.Error(), "does not have the Administrator role") {
		t.Fatalf("expected non-Administrator rejection, got %v", err)
	}

	unchanged, err := client.User.Get(ctx, account.ID)
	if err != nil {
		t.Fatalf("reload regular user: %v", err)
	}
	if unchanged.PasswordHash != "old-password-hash" {
		t.Fatal("password was changed for a non-Administrator user")
	}
}

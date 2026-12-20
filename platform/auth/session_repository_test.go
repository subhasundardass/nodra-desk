package auth

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	_ "modernc.org/sqlite"
)

func newSessionRepositoryTest(t *testing.T) (*Repository, *ent.Client) {
	t.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	if err := client.Schema.Create(ctx); err != nil {
		_ = client.Close()
		_ = db.Close()
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})
	return NewRepository(client), client
}

func createSessionTestUser(t *testing.T, client *ent.Client, email string) *ent.User {
	t.Helper()
	user, err := client.User.Create().
		SetEmail(email).
		SetPasswordHash("test-hash").
		SetActive(true).
		Save(context.Background())
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

func TestSessionRepositoryListsAndRevokesOnlyOwnedSessions(t *testing.T) {
	ctx := context.Background()
	repo, client := newSessionRepositoryTest(t)
	owner := createSessionTestUser(t, client, "owner@example.com")
	other := createSessionTestUser(t, client, "other@example.com")
	expiresAt := NewSessionExpiry(time.Now())

	ownerHash, _ := HashSessionToken("owner-session-token")
	otherHash, _ := HashSessionToken("other-session-token")
	if err := repo.CreateSession(ctx, owner.ID, ownerHash, expiresAt); err != nil {
		t.Fatalf("create owner session: %v", err)
	}
	if err := repo.CreateSession(ctx, other.ID, otherHash, expiresAt); err != nil {
		t.Fatalf("create other session: %v", err)
	}

	ownerSessions, err := repo.ListActiveUserSessions(ctx, owner.ID, time.Now())
	if err != nil {
		t.Fatalf("list owner sessions: %v", err)
	}
	if len(ownerSessions) != 1 {
		t.Fatalf("expected one owner session, got %d", len(ownerSessions))
	}
	if ownerSessions[0].CreatedAt.IsZero() {
		t.Fatal("expected session creation timestamp")
	}

	if err := repo.DeleteSessionForUser(ctx, owner.ID, ownerSessions[0].ID); err != nil {
		t.Fatalf("revoke owned session: %v", err)
	}
	if err := repo.DeleteSessionForUser(ctx, owner.ID, ownerSessions[0].ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found after revocation, got %v", err)
	}

	otherSessions, err := repo.ListActiveUserSessions(ctx, other.ID, time.Now())
	if err != nil {
		t.Fatalf("list other sessions: %v", err)
	}
	if len(otherSessions) != 1 {
		t.Fatalf("revoking owner's session affected another user: got %d sessions", len(otherSessions))
	}
}

func TestSessionRepositoryRefreshesOnlyActiveSession(t *testing.T) {
	ctx := context.Background()
	repo, client := newSessionRepositoryTest(t)
	user := createSessionTestUser(t, client, "refresh@example.com")
	tokenHash, _ := HashSessionToken("refresh-session-token")
	now := time.Now()
	initialExpiry := now.Add(30 * time.Minute)
	if err := repo.CreateSession(ctx, user.ID, tokenHash, initialExpiry); err != nil {
		t.Fatalf("create session: %v", err)
	}

	nextExpiry := now.Add(45 * time.Minute)
	if err := repo.RefreshSessionExpiry(ctx, tokenHash, now, nextExpiry); err != nil {
		t.Fatalf("refresh active session: %v", err)
	}
	session, err := repo.FindSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		t.Fatalf("find refreshed session: %v", err)
	}
	if !session.ExpiresAt.Equal(nextExpiry) {
		t.Fatalf("expiry = %s, want %s", session.ExpiresAt, nextExpiry)
	}

	if err := repo.RefreshSessionExpiry(ctx, tokenHash, nextExpiry.Add(time.Second), nextExpiry.Add(time.Hour)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected expired session refresh to fail, got %v", err)
	}
}

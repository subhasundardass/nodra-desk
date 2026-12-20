package auth

import (
	"testing"
	"time"
)

func TestNewSessionExpiryUsesIdleTimeout(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	got := NewSessionExpiry(now)
	want := now.Add(30 * time.Minute)
	if !got.Equal(want) {
		t.Fatalf("NewSessionExpiry() = %s, want %s", got, want)
	}
}

func TestNewIdleSessionExpiryNeverExceedsAbsoluteLifetime(t *testing.T) {
	createdAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	now := createdAt.Add(23*time.Hour + 50*time.Minute)
	got := NewIdleSessionExpiry(now, createdAt)
	want := createdAt.Add(24 * time.Hour)
	if !got.Equal(want) {
		t.Fatalf("NewIdleSessionExpiry() = %s, want absolute cap %s", got, want)
	}
}

func TestNewIdleSessionExpirySlidesWithinAbsoluteLifetime(t *testing.T) {
	createdAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	now := createdAt.Add(2 * time.Hour)
	got := NewIdleSessionExpiry(now, createdAt)
	want := now.Add(30 * time.Minute)
	if !got.Equal(want) {
		t.Fatalf("NewIdleSessionExpiry() = %s, want sliding expiry %s", got, want)
	}
}

package database

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSecureSQLiteFileRestrictsDatabasePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file permission bits are not supported on Windows")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "nodra.db")
	if err := os.WriteFile(path, []byte("test"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := secureSQLiteFile(path); err != nil {
		t.Fatalf("secureSQLiteFile() error = %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("database permissions = %04o, want 0600", got)
	}
}

func TestSecureSQLiteFileRejectsPermissiveDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file permission bits are not supported on Windows")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "nodra.db")
	if err := os.WriteFile(path, []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := secureSQLiteFile(path); err == nil {
		t.Fatal("secureSQLiteFile() expected an error for a permissive directory")
	}
}

func TestSecureSQLiteFileRejectsDatabaseSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires platform-specific privileges on Windows")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "real.db")
	if err := os.WriteFile(target, []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "nodra.db")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := secureSQLiteFile(link); err == nil {
		t.Fatal("secureSQLiteFile() expected an error for a symlink")
	}
}

func TestSecureSQLiteFileRejectsMemoryDatabase(t *testing.T) {
	if err := secureSQLiteFile(":memory:"); err == nil {
		t.Fatal("secureSQLiteFile() expected an error for an in-memory database")
	}
}

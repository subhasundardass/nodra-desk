package files

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLocalStorageSaveOpenDelete(t *testing.T) {
	storage, err := NewLocalStorage(filepath.Join(t.TempDir(), "files"))
	if err != nil {
		t.Fatal(err)
	}
	content := []byte("nodra uploaded file")
	size, checksum, err := storage.Save(context.Background(), "files/ab/object", bytes.NewReader(content), 1024)
	if err != nil {
		t.Fatal(err)
	}
	if size != int64(len(content)) || checksum == "" {
		t.Fatalf("size=%d checksum=%q", size, checksum)
	}
	reader, err := storage.Open(context.Background(), "files/ab/object")
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("content = %q", got)
	}
	if err := storage.Delete(context.Background(), "files/ab/object"); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.Open(context.Background(), "files/ab/object"); !os.IsNotExist(err) {
		t.Fatalf("open after delete = %v", err)
	}
}

func TestLocalStorageRejectsTraversal(t *testing.T) {
	storage, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := storage.Save(context.Background(), "../escape", bytes.NewReader([]byte("x")), 10); err == nil {
		t.Fatal("expected traversal key rejection")
	}
}

func TestLocalStorageRejectsSymlinkParent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink permissions vary on Windows")
	}
	root := t.TempDir()
	outside := t.TempDir()
	storage, err := NewLocalStorage(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "files")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, _, err := storage.Save(context.Background(), "files/object", bytes.NewReader([]byte("x")), 10); err == nil {
		t.Fatal("expected symlink parent rejection")
	}
}

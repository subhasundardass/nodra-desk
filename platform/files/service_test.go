package files

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func newFileService(t *testing.T) *Service {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "files.db"))
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	repository, err := NewRepository(db, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	storage, err := NewLocalStorage(filepath.Join(t.TempDir(), "storage"))
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(repository, storage, "local", 1024)
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func TestServiceUploadOpenDelete(t *testing.T) {
	service := newFileService(t)
	ctx := context.Background()
	content := []byte("private file data")
	created, err := service.Upload(ctx, UploadInput{FileName: "report.txt", Owner: "user-1"}, bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if !created.Private {
		t.Fatal("uploaded files must be private by default")
	}
	if created.Size != int64(len(content)) || created.Checksum == "" {
		t.Fatalf("created metadata = %#v", created)
	}
	stored, reader, err := service.Open(ctx, created.Name)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != created.Name || !stored.Private {
		t.Fatalf("opened metadata = %#v", stored)
	}
	defer reader.Close()
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("download content = %q", got)
	}
	if err := service.Delete(ctx, created.Name); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Get(ctx, created.Name); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after delete = %v", err)
	}
}

func TestServiceRejectsInvalidAttachmentAndOversizedFile(t *testing.T) {
	service := newFileService(t)
	ctx := context.Background()
	if _, err := service.Upload(ctx, UploadInput{FileName: "a.txt", AttachedToDocType: "Invoice"}, bytes.NewReader([]byte("x"))); !errors.Is(err, ErrInvalid) {
		t.Fatalf("incomplete attachment = %v", err)
	}
	if _, err := service.Upload(ctx, UploadInput{FileName: "large.bin"}, bytes.NewReader(make([]byte, 2048))); err == nil {
		t.Fatal("expected oversized file rejection")
	}
}

package files

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestS3StorageSaveOpenDelete(t *testing.T) {
	var stored []byte
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		if r.Header.Get("Authorization") == "" || !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			t.Error("request is missing AWS Signature Version 4 authorization")
		}
		switch r.Method {
		case http.MethodPut:
			var err error
			stored, err = io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			_, _ = w.Write(stored)
		case http.MethodDelete:
			stored = nil
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()

	storage, err := NewS3Storage(S3Config{Endpoint: server.URL, Bucket: "uploads", Region: "ap-south-1", AccessKey: "test-access", SecretKey: "test-secret"}, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	content := []byte("S3 compatible file content")
	size, checksum, err := storage.Save(context.Background(), "files/ab/test-file", bytes.NewReader(content), 1024)
	if err != nil {
		t.Fatal(err)
	}
	if size != int64(len(content)) || checksum == "" {
		t.Fatalf("size/checksum = %d/%q", size, checksum)
	}
	if !bytes.Equal(stored, content) {
		t.Fatalf("stored content = %q", stored)
	}

	reader, err := storage.Open(context.Background(), "files/ab/test-file")
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("download content = %q", got)
	}
	if err := storage.Delete(context.Background(), "files/ab/test-file"); err != nil {
		t.Fatal(err)
	}
	if len(methods) != 3 {
		t.Fatalf("request methods = %#v", methods)
	}
}

func TestNewS3StorageRejectsIncompleteConfiguration(t *testing.T) {
	_, err := NewS3Storage(S3Config{Endpoint: "https://s3.example.com", Bucket: "files", Region: "ap-south-1"}, nil)
	if err == nil {
		t.Fatal("expected incomplete credentials to be rejected")
	}
}

func TestS3StorageRejectsUnsafeKey(t *testing.T) {
	storage, err := NewS3Storage(S3Config{Endpoint: "https://s3.example.com", Bucket: "files", Region: "ap-south-1", AccessKey: "key", SecretKey: "secret"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := storage.objectURL("../escape"); err == nil {
		t.Fatal("expected path traversal key to be rejected")
	}
}

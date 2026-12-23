package files

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrNotFound = errors.New("file not found")
	ErrInvalid  = errors.New("invalid file")
)

const DefaultMaxSize int64 = 32 << 20

type Service struct {
	repository *Repository
	storage    Storage
	backend    string
	maxSize    int64
}

func NewService(repository *Repository, storage Storage, backend string, maxSize int64) (*Service, error) {
	if repository == nil {
		return nil, errors.New("file repository is required")
	}
	if storage == nil {
		return nil, errors.New("file storage is required")
	}
	if backend == "" {
		backend = "local"
	}
	if backend != "local" && backend != "s3" {
		return nil, fmt.Errorf("unsupported file storage backend %q", backend)
	}
	if maxSize <= 0 {
		maxSize = DefaultMaxSize
	}
	return &Service{repository: repository, storage: storage, backend: backend, maxSize: maxSize}, nil
}

func (s *Service) Upload(ctx context.Context, input UploadInput, source io.Reader) (File, error) {
	filename := strings.TrimSpace(input.FileName)
	if filename == "" || filename == "." || filename == ".." || strings.ContainsAny(filename, "/\\") {
		return File{}, fmt.Errorf("%w: valid file name is required", ErrInvalid)
	}
	if source == nil {
		return File{}, fmt.Errorf("%w: file content is required", ErrInvalid)
	}
	source = contextReader{ctx: ctx, reader: source}
	if (input.AttachedToDocType == "") != (input.AttachedToName == "") {
		return File{}, fmt.Errorf("%w: both attachment reference fields are required", ErrInvalid)
	}
	var idBytes [16]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return File{}, fmt.Errorf("generate file ID: %w", err)
	}
	id := hex.EncodeToString(idBytes[:])
	key := "files/" + id[:2] + "/" + id
	buffer := make([]byte, 512)
	n, readErr := io.ReadFull(source, buffer)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		return File{}, fmt.Errorf("read file content: %w", readErr)
	}
	contentType := strings.TrimSpace(input.ContentType)
	if contentType == "" {
		contentType = http.DetectContentType(buffer[:n])
	}
	if _, _, err := mime.ParseMediaType(contentType); err != nil {
		return File{}, fmt.Errorf("%w: invalid content type", ErrInvalid)
	}
	size, checksum, err := s.storage.Save(ctx, key, io.MultiReader(bytes.NewReader(buffer[:n]), source), s.maxSize)
	if err != nil {
		return File{}, err
	}
	now := time.Now().UTC()
	f := File{Name: id, FileName: filepath.Base(filename), StorageKey: key, StorageBackend: s.backend, MIMEType: contentType, Size: size, Checksum: checksum, Private: !input.Public, Owner: input.Owner, AttachedToDocType: input.AttachedToDocType, AttachedToName: input.AttachedToName, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.Create(ctx, f); err != nil {
		cleanupErr := s.storage.Delete(ctx, key)
		if cleanupErr != nil {
			return File{}, errors.Join(fmt.Errorf("save file metadata: %w", err), fmt.Errorf("cleanup stored file: %w", cleanupErr))
		}
		return File{}, fmt.Errorf("save file metadata: %w", err)
	}
	return f, nil
}

func (s *Service) Get(ctx context.Context, name string) (File, error) {
	return s.repository.Get(ctx, name)
}

func (s *Service) Open(ctx context.Context, name string) (File, io.ReadCloser, error) {
	f, err := s.repository.Get(ctx, name)
	if err != nil {
		return File{}, nil, err
	}
	reader, err := s.storage.Open(ctx, f.StorageKey)
	if err != nil {
		return File{}, nil, fmt.Errorf("open stored file: %w", err)
	}
	return f, reader, nil
}

func (s *Service) Delete(ctx context.Context, name string) error {
	f, err := s.repository.Get(ctx, name)
	if err != nil {
		return err
	}
	if err := s.storage.Delete(ctx, f.StorageKey); err != nil {
		return fmt.Errorf("delete stored file: %w", err)
	}
	if err := s.repository.Delete(ctx, name); err != nil {
		return fmt.Errorf("delete file metadata after storage removal: %w", err)
	}
	return nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(buffer)
}

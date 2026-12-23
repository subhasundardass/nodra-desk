package files

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LocalStorage struct{ root string }

func NewLocalStorage(root string) (*LocalStorage, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, errors.New("local file storage path is required")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("create local file storage: %w", err)
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, fmt.Errorf("inspect local file storage: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, errors.New("local file storage root must be a real directory")
	}
	if err := os.Chmod(root, 0o700); err != nil {
		return nil, fmt.Errorf("secure local file storage: %w", err)
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve local file storage: %w", err)
	}
	return &LocalStorage{root: absolute}, nil
}

func (s *LocalStorage) path(key string) (string, error) {
	if s == nil || s.root == "" {
		return "", errors.New("local file storage is not initialized")
	}
	key = filepath.Clean(filepath.FromSlash(key))
	if key == "." || filepath.IsAbs(key) || key == ".." || strings.HasPrefix(key, ".."+string(os.PathSeparator)) {
		return "", errors.New("invalid storage key")
	}
	path := filepath.Join(s.root, key)
	rel, err := filepath.Rel(s.root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", errors.New("invalid storage key")
	}
	return path, nil
}

func (s *LocalStorage) Save(ctx context.Context, key string, source io.Reader, maxSize int64) (int64, string, error) {
	if source == nil {
		return 0, "", errors.New("file content is required")
	}
	path, err := s.path(key)
	if err != nil {
		return 0, "", err
	}
	if err := s.ensureParent(key); err != nil {
		return 0, "", err
	}
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return 0, "", fmt.Errorf("generate temporary file name: %w", err)
	}
	temp := path + ".tmp-" + hex.EncodeToString(random[:])
	out, err := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return 0, "", fmt.Errorf("create stored file: %w", err)
	}
	ok := false
	defer func() {
		_ = out.Close()
		if !ok {
			_ = os.Remove(temp)
		}
	}()
	hash := sha256.New()
	limited := io.LimitReader(source, maxSize+1)
	n, err := io.Copy(io.MultiWriter(out, hash), limited)
	if err != nil {
		return 0, "", fmt.Errorf("write stored file: %w", err)
	}
	if n > maxSize {
		return 0, "", fmt.Errorf("file exceeds maximum size of %d bytes", maxSize)
	}
	if err := out.Sync(); err != nil {
		return 0, "", fmt.Errorf("sync stored file: %w", err)
	}
	if err := out.Close(); err != nil {
		return 0, "", fmt.Errorf("close stored file: %w", err)
	}
	if err := os.Rename(temp, path); err != nil {
		return 0, "", fmt.Errorf("finalize stored file: %w", err)
	}
	ok = true
	return n, hex.EncodeToString(hash.Sum(nil)), nil
}

func (s *LocalStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	path, err := s.path(key)
	if err != nil {
		return nil, err
	}
	if err := s.validateParents(key); err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, errors.New("stored file is not a regular file")
	}
	return os.Open(path)
}

func (s *LocalStorage) Delete(ctx context.Context, key string) error {
	path, err := s.path(key)
	if err != nil {
		return err
	}
	if err := s.validateParents(key); err != nil {
		return err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *LocalStorage) ensureParent(key string) error {
	clean := filepath.Clean(filepath.FromSlash(key))
	parts := strings.Split(filepath.Dir(clean), string(os.PathSeparator))
	current := s.root
	for _, part := range parts {
		if part == "." || part == "" {
			continue
		}
		current = filepath.Join(current, part)
		if err := os.Mkdir(current, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			return fmt.Errorf("create file directory: %w", err)
		}
		info, err := os.Lstat(current)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return errors.New("file storage directory is not safe")
		}
	}
	return nil
}

func (s *LocalStorage) validateParents(key string) error {
	clean := filepath.Clean(filepath.FromSlash(key))
	parts := strings.Split(filepath.Dir(clean), string(os.PathSeparator))
	current := s.root
	for _, part := range parts {
		if part == "." || part == "" {
			continue
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return errors.New("file storage directory is not safe")
		}
	}
	return nil
}

package documents

import (
	"context"
	"errors"
	"testing"
)

type memoryStore struct {
	records map[string]Document
}

func newMemoryStore() *memoryStore {
	return &memoryStore{records: make(map[string]Document)}
}

func documentKey(docType, name string) string { return docType + "/" + name }

func (s *memoryStore) Create(_ context.Context, doc Document) error {
	key := documentKey(doc.DocType, doc.Name)
	if _, ok := s.records[key]; ok { return errors.New("duplicate") }
	s.records[key] = doc
	return nil
}
func (s *memoryStore) Get(_ context.Context, docType, name string) (Document, error) {
	doc, ok := s.records[documentKey(docType, name)]
	if !ok { return Document{}, ErrNotFound }
	return doc, nil
}
func (s *memoryStore) Update(_ context.Context, doc Document) error {
	key := documentKey(doc.DocType, doc.Name)
	if _, ok := s.records[key]; !ok { return ErrNotFound }
	s.records[key] = doc
	return nil
}
func (s *memoryStore) Delete(_ context.Context, docType, name string) error {
	key := documentKey(docType, name)
	if _, ok := s.records[key]; !ok { return ErrNotFound }
	delete(s.records, key)
	return nil
}

func TestHybridRepositoryKeepsLegacyRecordsAndRoutesNewWrites(t *testing.T) {
	ctx := context.Background()
	physical, legacy := newMemoryStore(), newMemoryStore()
	old := NewDocument("Customer", map[string]any{"title": "Legacy"})
	old.Name = "CUS-OLD"
	if err := legacy.Create(ctx, old); err != nil { t.Fatal(err) }

	repo, err := NewHybridRepository(physical, legacy)
	if err != nil { t.Fatal(err) }

	got, err := repo.Get(ctx, "Customer", "CUS-OLD")
	if err != nil { t.Fatalf("read legacy record: %v", err) }
	if got.Values["title"] != "Legacy" { t.Fatalf("legacy value changed: %#v", got.Values) }

	if err := repo.Create(ctx, old); err == nil {
		t.Fatal("expected duplicate legacy key to be rejected")
	}
	unchanged, err := legacy.Get(ctx, "Customer", "CUS-OLD")
	if err != nil || unchanged.Values["title"] != "Legacy" {
		t.Fatalf("legacy record was modified: %#v, %v", unchanged, err)
	}

	fresh := NewDocument("Customer", map[string]any{"title": "Physical"})
	fresh.Name = "CUS-NEW"
	if err := repo.Create(ctx, fresh); err != nil { t.Fatalf("create physical record: %v", err) }
	if _, err := physical.Get(ctx, "Customer", "CUS-NEW"); err != nil {
		t.Fatalf("new record was not written to physical storage: %v", err)
	}
	if _, err := legacy.Get(ctx, "Customer", "CUS-NEW"); err != ErrNotFound {
		t.Fatalf("new record unexpectedly written to legacy storage: %v", err)
	}
}

func TestHybridRepositoryFallsBackForLegacyUpdatesAndDeletes(t *testing.T) {
	ctx := context.Background()
	physical, legacy := newMemoryStore(), newMemoryStore()
	doc := NewDocument("Customer", map[string]any{"title": "Before"})
	doc.Name = "CUS-LEGACY"
	if err := legacy.Create(ctx, doc); err != nil { t.Fatal(err) }
	repo, err := NewHybridRepository(physical, legacy)
	if err != nil { t.Fatal(err) }

	doc.Values["title"] = "After"
	if err := repo.Update(ctx, doc); err != nil { t.Fatalf("update legacy record: %v", err) }
	got, err := legacy.Get(ctx, "Customer", "CUS-LEGACY")
	if err != nil || got.Values["title"] != "After" { t.Fatalf("legacy update not routed: %#v, %v", got, err) }

	if err := repo.Delete(ctx, "Customer", "CUS-LEGACY"); err != nil { t.Fatalf("delete legacy record: %v", err) }
	if _, err := legacy.Get(ctx, "Customer", "CUS-LEGACY"); err != ErrNotFound {
		t.Fatalf("legacy delete not routed: %v", err)
	}
}

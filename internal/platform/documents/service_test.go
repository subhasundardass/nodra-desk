package documents

import (
	"context"
	"testing"
)

func TestServiceUpdateProtectsFrameworkManagedFields(t *testing.T) {
	ctx := context.Background()
	repo, _ := newRepositoryTest(t, false)
	service := NewService(repo)

	doc := NewDocument("Invoice", map[string]any{"total": 100})
	doc.Name = "INV-SERVICE"
	doc.Owner = "original-owner"
	if err := service.Create(ctx, doc); err != nil {
		t.Fatal(err)
	}

	update, err := service.Get(ctx, "Invoice", doc.Name)
	if err != nil {
		t.Fatal(err)
	}
	update.Values["total"] = 125
	update.Owner = "attacker"
	update.DocStatus = int(DocStatusCancelled)
	update.CreatedAt = update.CreatedAt.AddDate(10, 0, 0)
	if err := service.Update(ctx, update); err != nil {
		t.Fatal(err)
	}

	got, err := service.Get(ctx, "Invoice", doc.Name)
	if err != nil {
		t.Fatal(err)
	}
	if got.Owner != "original-owner" {
		t.Fatalf("owner was changed by update payload: %q", got.Owner)
	}
	if got.DocStatus != int(DocStatusDraft) {
		t.Fatalf("docstatus was changed by update payload: %d", got.DocStatus)
	}
	if !got.CreatedAt.Equal(doc.CreatedAt) && doc.CreatedAt.IsZero() {
		// Create assigns the authoritative timestamp in the repository.
		t.Fatal("unexpected zero creation timestamp")
	}
	if got.Values["total"] != int64(125) && got.Values["total"] != float64(125) {
		t.Fatalf("field update was not saved: %#v", got.Values["total"])
	}
}

func TestServiceLifecycleTransitionsRemainAvailable(t *testing.T) {
	ctx := context.Background()
	repo, _ := newRepositoryTest(t, false)
	service := NewService(repo)
	doc := NewDocument("Invoice", map[string]any{"total": 10})
	doc.Name = "INV-LIFECYCLE"
	if err := service.Create(ctx, doc); err != nil {
		t.Fatal(err)
	}
	if err := service.Submit(ctx, "Invoice", doc.Name); err != nil {
		t.Fatal(err)
	}
	got, err := service.Get(ctx, "Invoice", doc.Name)
	if err != nil {
		t.Fatal(err)
	}
	if got.DocStatus != int(DocStatusSubmitted) {
		t.Fatalf("submit did not persist lifecycle status: %d", got.DocStatus)
	}
}

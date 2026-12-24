package desktop

import (
	"context"
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestValidateDocType(t *testing.T) {
	service, token := newTestDesktopService(t, "Administrator")
	result, err := service.ValidateDocType(context.Background(), token, metadata.Definition{
		Name:   "ValidatedDocument",
		Module: "Testing",
	})
	if err != nil {
		t.Fatalf("validate DocType: %v", err)
	}
	if !result.Valid || result.Definition.Name != "ValidatedDocument" {
		t.Fatalf("unexpected validation result: %+v", result)
	}
}

func TestValidateDocTypeRequiresAdministrator(t *testing.T) {
	service, token := newTestDesktopService(t, "Guest")
	_, err := service.ValidateDocType(context.Background(), token, metadata.Definition{
		Name:   "ValidatedDocument",
		Module: "Testing",
	})
	if err == nil {
		t.Fatal("expected non-administrator validation to be rejected")
	}
}

func TestPlanDocTypeMigrationRequiresMatchingName(t *testing.T) {
	service, token := newTestDesktopService(t, "Administrator")
	_, err := service.PlanDocTypeMigration(context.Background(), token, "DifferentName", metadata.Definition{
		Name:   "TestDocument",
		Module: "Testing",
	})
	if err == nil {
		t.Fatal("expected mismatched path and definition names to be rejected")
	}
}

func TestPlanDocTypeMigrationUsesPublishedDefinition(t *testing.T) {
	service, token := newTestDesktopService(t, "Administrator")
	plan, err := service.PlanDocTypeMigration(context.Background(), token, "TestDocument", metadata.Definition{
		Name:   "TestDocument",
		Module: "Testing",
	})
	if err != nil {
		t.Fatalf("plan DocType migration: %v", err)
	}
	if plan.DocType != "TestDocument" || plan.FromVersion != 1 || plan.ToVersion != 2 {
		t.Fatalf("unexpected migration plan: %+v", plan)
	}
}

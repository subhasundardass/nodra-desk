package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

func TestGenerateDocTypeCreatesValidDefinition(t *testing.T) {
	dir := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"generate", "doctype", "Customer", "--module", "Sales", "--description", "Customer master"})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute generator: %v", err)
	}

	path := filepath.Join(dir, "doctypes", "sales", "Customer", "doctype.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read generated definition: %v", err)
	}
	var definition metadata.Definition
	if err := json.Unmarshal(body, &definition); err != nil {
		t.Fatalf("decode definition: %v", err)
	}
	if err := definition.Validate(); err != nil {
		t.Fatalf("generated definition invalid: %v", err)
	}
	if definition.Name != "Customer" || definition.Module != "Sales" || definition.Description != "Customer master" {
		t.Fatalf("unexpected generated definition: %+v", definition)
	}
}

func TestGenerateDocTypeRejectsInvalidDefinitionWithHelpfulError(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"generate", "doctype", "Invalid-Name"})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected invalid DocType name to be rejected")
	}
	if !strings.Contains(err.Error(), "cannot generate DocType") || !strings.Contains(err.Error(), "name: must start with a letter") {
		t.Fatalf("expected an actionable validation error, got: %v", err)
	}
}

func TestGenerateDocTypeSupportsChild(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SalesInvoiceItem.json")
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"generate", "doctype", "SalesInvoiceItem", "--child", "--output", path})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute child generator: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var definition metadata.Definition
	if err := json.Unmarshal(body, &definition); err != nil {
		t.Fatal(err)
	}
	if !definition.IsChild {
		t.Fatal("expected generated DocType to be a child")
	}
	if err := definition.Validate(); err != nil {
		t.Fatalf("generated child definition invalid: %v", err)
	}
}

func TestGenerateDocTypeDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "doctype.json")
	original := []byte("keep this file")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"generate", "doctype", "Customer", "--output", path})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected existing-file error, got %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("existing file modified: %q", got)
	}
}

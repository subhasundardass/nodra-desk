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
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"generate", "doctype", "Customer", "--module", "Sales", "--description", "Customer master"})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute generate doctype: %v", err)
	}

	path := filepath.Join(dir, "doctypes", "sales", "Customer", "doctype.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read generated definition: %v", err)
	}

	var definition metadata.Definition
	if err := json.Unmarshal(body, &definition); err != nil {
		t.Fatalf("decode generated definition: %v", err)
	}
	if err := definition.Validate(); err != nil {
		t.Fatalf("generated definition is invalid: %v", err)
	}
	if definition.Name != "Customer" || definition.Module != "Sales" || definition.Description != "Customer master" {
		t.Fatalf("unexpected generated definition: %+v", definition)
	}
}

func TestGenerateDocTypeDefaultsModuleAndIncludesStarterField(t *testing.T) {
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
	cmd.SetArgs([]string{"generate", "doctype", "Test"})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute generate doctype with default module: %v", err)
	}

	path := filepath.Join(dir, "doctypes", "custom", "Test", "doctype.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read generated definition: %v", err)
	}
	var definition metadata.Definition
	if err := json.Unmarshal(body, &definition); err != nil {
		t.Fatalf("decode generated definition: %v", err)
	}
	if definition.Module != "Custom" {
		t.Fatalf("expected default module Custom, got %q", definition.Module)
	}
	if err := definition.Validate(); err != nil {
		t.Fatalf("generated definition is invalid: %v", err)
	}
	if definition.TitleField != "title" || len(definition.Fields) != 1 ||
		definition.Fields[0].Fieldname != "title" || definition.Fields[0].Fieldtype != "Data" {
		t.Fatalf("unexpected starter fields: %+v", definition.Fields)
	}
}

func TestGenerateDocTypeDoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doctype.json")
	original := []byte("keep this file")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"generate", "doctype", "Customer", "--module", "Sales", "--output", path})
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
		t.Fatalf("existing file was modified: %q", got)
	}
}

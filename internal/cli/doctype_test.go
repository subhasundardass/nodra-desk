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

func writeDocTypeFixture(t *testing.T, dir string, definition metadata.Definition) string {
	t.Helper()
	body, err := json.Marshal(definition)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "doctype.json")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func executeDocTypeValidate(path string) (string, error) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"doctype", "validate", path})
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	err := cmd.Execute()
	return output.String(), err
}

func TestDocTypeValidateAcceptsValidDefinition(t *testing.T) {
	dir := t.TempDir()
	definition := metadata.Definition{
		Name:         "Customer",
		Module:       "Sales",
		TitleField:   "name",
		SearchFields: []string{"name"},
		Fields:       []metadata.Field{},
	}
	path := writeDocTypeFixture(t, dir, definition)

	output, err := executeDocTypeValidate(path)
	if err != nil {
		t.Fatalf("validate valid DocType: %v", err)
	}
	if !strings.Contains(output, "Valid DocType Customer") {
		t.Fatalf("unexpected validation output: %s", output)
	}
}

func TestDocTypeValidateRejectsInvalidDefinition(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doctype.json")
	if err := os.WriteFile(path, []byte(`{"name":"Customer","module":""}`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := executeDocTypeValidate(path)
	if err == nil || !strings.Contains(err.Error(), "module: is required") {
		t.Fatalf("expected metadata validation error, got %v", err)
	}
}

func TestDocTypeValidateReportsMalformedJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doctype.json")
	if err := os.WriteFile(path, []byte(`{"name":`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := executeDocTypeValidate(path)
	if err == nil || !strings.Contains(err.Error(), "decode DocType definition") {
		t.Fatalf("expected JSON decode error, got %v", err)
	}
}

func TestDocTypeValidateRejectsUnknownFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doctype.json")
	if err := os.WriteFile(path, []byte(`{"name":"Customer","module":"Sales","unknown":true}`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := executeDocTypeValidate(path)
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}

func TestDocTypeValidateRequiresOneJSONValue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doctype.json")
	if err := os.WriteFile(path, []byte(`{"name":"Customer","module":"Sales","fields":[]} {}`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := executeDocTypeValidate(path)
	if err == nil || !strings.Contains(err.Error(), "multiple JSON values") {
		t.Fatalf("expected multiple JSON values error, got %v", err)
	}
}

func TestDocTypeValidateRequiresPath(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"doctype", "validate"})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected missing path error")
	}
}

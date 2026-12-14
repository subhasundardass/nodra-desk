package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

func TestDocTypeListCommandIsRegistered(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"doctype", "list", "--help"})

	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute doctype list help: %v", err)
	}

	for _, want := range []string{
		"List DocType definitions published in the application's configured database.",
		"--module",
		"--format",
		"--config",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("help output missing %q: %s", want, output.String())
		}
	}
}

func TestWriteDocTypeTable(t *testing.T) {
	items := []metadata.VersionedDefinition{
		{
			Definition: metadata.Definition{
				Name:        "Customer",
				Module:      "Sales",
				Description: "Customer records",
			},
			Version: 2,
		},
	}

	var output bytes.Buffer
	if err := writeDocTypeTable(&output, items); err != nil {
		t.Fatalf("write DocType table: %v", err)
	}

	got := output.String()
	for _, want := range []string{
		"NAME",
		"MODULE",
		"VERSION",
		"DESCRIPTION",
		"Customer",
		"Sales",
		"2",
		"Customer records",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("table output missing %q: %s", want, got)
		}
	}
}

func TestWriteDocTypeTableWhenEmpty(t *testing.T) {
	var output bytes.Buffer
	if err := writeDocTypeTable(&output, nil); err != nil {
		t.Fatalf("write empty DocType table: %v", err)
	}
	if !strings.Contains(output.String(), "(no published DocTypes)") {
		t.Fatalf("empty table output is unclear: %s", output.String())
	}
}

func TestDocTypeListRejectsUnsupportedFormatBeforeDatabaseAccess(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"doctype", "list", "--format", "yaml"})

	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), `unsupported output format "yaml"`) {
		t.Fatalf("expected unsupported format error, got: %v", err)
	}
}

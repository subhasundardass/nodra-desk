package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateCommandIsRegistered(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"generate", "--help"})

	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute generate help: %v", err)
	}

<<<<<<< HEAD
	if !strings.Contains(output.String(), "Generate metadata and other resources for a Nodra application.") {
		t.Fatalf("generate help output is missing its description: %s", output.String())
=======
	if !strings.Contains(output.String(), "Generate metadata and other resources for a Nodra application") {
		t.Fatalf("generate help output is missing its long description: %s", output.String())
>>>>>>> origin/feat/cli-generate-doctype
	}
}

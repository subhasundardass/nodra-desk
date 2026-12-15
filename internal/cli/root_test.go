package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCommandShowsHelp(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"--help"})

	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute root command: %v", err)
	}

<<<<<<< HEAD
	if !strings.Contains(output.String(), "Nodra is a metadata-driven application framework. Use this CLI to manage your Nodra application.") {
		t.Fatalf("help output does not contain root description: %s", output.String())
=======
	if !strings.Contains(output.String(), "Nodra is a metadata-driven application framework") {
		t.Fatalf("help output does not contain root long description: %s", output.String())
>>>>>>> origin/feat/cli-generate-doctype
	}
}

func TestVersionCommand(t *testing.T) {
	oldVersion, oldCommit, oldBuildDate := Version, Commit, BuildDate
	Version, Commit, BuildDate = "1.2.3", "abc123", "2026-12-13"
	t.Cleanup(func() {
		Version, Commit, BuildDate = oldVersion, oldCommit, oldBuildDate
	})

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"version"})

	var output bytes.Buffer
	cmd.SetOut(&output)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute version command: %v", err)
	}

	got := output.String()
	for _, want := range []string{"nodra version 1.2.3", "commit: abc123", "built: 2026-12-13"} {
		if !strings.Contains(got, want) {
			t.Errorf("version output missing %q: %s", want, got)
		}
	}
}

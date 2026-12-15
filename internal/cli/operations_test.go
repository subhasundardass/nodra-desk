package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestOperationalCommandsAreRegistered(t *testing.T) {
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"db", "status", "--help"}, []string{"Verify that the configured database accepts connections", "--config"}},
		{[]string{"db", "migrate", "--help"}, []string{"Synchronize all published DocType tables", "--config"}},
		{[]string{"doctype", "publish", "--help"}, []string{"Publish a DocType definition", "--config"}},
		{[]string{"doctor", "--help"}, []string{"Check application configuration, database connectivity", "--config"}},
	}

	for _, test := range tests {
		t.Run(strings.Join(test.args, "_"), func(t *testing.T) {
			cmd := NewRootCommand()
			cmd.SetArgs(test.args)

			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetErr(&output)

			if err := cmd.Execute(); err != nil {
				t.Fatalf("execute %v: %v", test.args, err)
			}
			for _, want := range test.want {
				if !strings.Contains(output.String(), want) {
					t.Errorf("help output missing %q: %s", want, output.String())
				}
			}
		})
	}
}

func TestMigrationCommandsAreConsolidatedUnderDB(t *testing.T) {
	cmd := NewRootCommand()
	for _, name := range []string{"db", "doctor", "doctype", "generate", "version"} {
		if _, _, err := cmd.Find([]string{name}); err != nil {
			t.Errorf("expected root command %q: %v", name, err)
		}
	}
	for _, child := range cmd.Commands() {
		if child.Name() == "migrate" {
			t.Error("separate migrate command should not be registered at the root")
		}
	}
}

func TestDBMigrateDoesNotAcceptDocTypeArguments(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"db", "migrate", "Customer"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected db migrate to reject positional arguments")
	}
}

func TestDocTypePublishRequiresDefinitionPath(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"doctype", "publish"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected publish command to require a definition path")
	}
}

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
		{[]string{"db", "status", "--help"}, []string{"database accepts connections", "--config"}},
		{[]string{"db", "sync", "--help"}, []string{"--apply", "--allow-breaking", "--config"}},
		{[]string{"migrate", "status", "--help"}, []string{"List recorded framework and DocType migrations", "--format", "--config"}},
		{[]string{"migrate", "plan", "--help"}, []string{"<DocType>", "--format", "--config"}},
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

func TestDBSyncRejectsBreakingApprovalWithoutApply(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"db", "sync", "--allow-breaking"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "--allow-breaking requires --apply") {
		t.Fatalf("expected flag validation error, got: %v", err)
	}
}

func TestMigrationPlanRequiresDocType(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"migrate", "plan"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected missing DocType argument error")
	}
}

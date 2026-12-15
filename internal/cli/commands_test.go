package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLISubcommandsAreRegistered(t *testing.T) {
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"generate", "doctype", "--help"}, []string{"Generate a DocType definition", "--module", "--child", "--output"}},
		{[]string{"doctype", "validate", "--help"}, []string{"Validate a DocType definition"}},
		{[]string{"doctype", "publish", "--help"}, []string{"Publish a DocType definition", "--config"}},
		{[]string{"doctype", "list", "--help"}, []string{"List published DocTypes", "--format"}},
		{[]string{"db", "status", "--help"}, []string{"Show database connection status", "--config"}},
		{[]string{"db", "migrate", "--help"}, []string{"Create and synchronize DocType database schemas", "--config"}},
		{[]string{"doctor", "--help"}, []string{"Diagnose the Nodra application environment", "--config"}},
	}
	for _, test := range tests {
		t.Run(strings.Join(test.args, "_"), func(t *testing.T) {
			cmd := NewRootCommand()
			cmd.SetArgs(test.args)
			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetErr(&output)
			if err := cmd.Execute(); err != nil { t.Fatalf("execute %v: %v", test.args, err) }
			for _, expected := range test.want {
				if !strings.Contains(output.String(), expected) {
					t.Errorf("help output missing %q: %s", expected, output.String())
				}
			}
		})
	}
}

func TestDBMigrateRejectsArguments(t *testing.T) {
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"db", "migrate", "Customer"})
	if err := cmd.Execute(); err == nil { t.Fatal("expected db migrate to reject positional arguments") }
}

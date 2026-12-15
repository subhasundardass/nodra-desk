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
		{[]string{"generate", "doctype", "--help"}, []string{"Create a starter doctype.json file", "--module", "--child", "--output"}},
		{[]string{"doctype", "validate", "--help"}, []string{"Load a doctype.json file and validate it"}},
		{[]string{"doctype", "publish", "--help"}, []string{"immutable metadata revision", "--config"}},
		{[]string{"doctype", "list", "--help"}, []string{"published in the application's configured database", "--format"}},
		{[]string{"db", "status", "--help"}, []string{"accepts connections without running schema migrations", "--config"}},
		{[]string{"db", "migrate", "--help"}, []string{"Synchronize all published DocType tables", "--config"}},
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
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected db migrate to reject positional arguments")
	}
}

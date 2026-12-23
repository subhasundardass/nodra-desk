package app

import (
	"testing"

	platformfiles "github.com/incurl/nodra-desk/platform/files"
)

func TestCanReadStoredFile(t *testing.T) {
	file := platformfiles.File{Private: true, Owner: "12"}
	tests := []struct {
		name    string
		roles   []string
		actorID int
		want    bool
	}{
		{name: "owner", actorID: 12, want: true},
		{name: "administrator", roles: []string{"Administrator"}, actorID: 99, want: true},
		{name: "other user", actorID: 99, want: false},
		{name: "public file", actorID: 99, want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := file
			if test.name == "public file" {
				candidate.Private = false
			}
			if got := canReadStoredFile(candidate, test.roles, test.actorID); got != test.want {
				t.Fatalf("canReadStoredFile() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestHasRole(t *testing.T) {
	if !hasRole([]string{"System User", "Administrator"}, "Administrator") {
		t.Fatal("expected Administrator role to be found")
	}
	if hasRole([]string{"System User"}, "Administrator") {
		t.Fatal("unexpected Administrator role")
	}
}

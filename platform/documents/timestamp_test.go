package documents

import (
	"testing"
	"time"
)

func TestAsTime(t *testing.T) {
	expected := time.Date(2026, time.December, 14, 12, 30, 45, 123000000, time.UTC)
	tests := []struct {
		name  string
		value any
	}{
		{name: "time value", value: expected},
		{name: "RFC3339 string", value: expected.Format(time.RFC3339Nano)},
		{name: "SQLite byte value", value: []byte("2026-12-14 12:30:45.123")},
		{name: "nil", value: nil},
		{name: "unsupported", value: 42},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := asTime(test.value)
			if test.name == "nil" || test.name == "unsupported" {
				if !got.IsZero() {
					t.Fatalf("expected zero time, got %v", got)
				}
				return
			}
			if !got.Equal(expected) {
				t.Fatalf("expected %v, got %v", expected, got)
			}
		})
	}
}

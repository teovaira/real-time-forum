package clock

import (
	"testing"
	"time"
)

func TestFormat(t *testing.T) {
	t.Parallel()

	athens := time.FixedZone("EET", 2*60*60)

	tests := []struct {
		name string
		in   time.Time
		want string
	}{
		{
			name: "non-UTC input is converted to UTC",
			in:   time.Date(2026, time.December, 6, 12, 30, 15, 0, athens),
			want: "2026-12-06T10:30:15Z",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Format(tt.in); got != tt.want {
				t.Errorf("Format() = %q, want %q", got, tt.want)
			}
		})
	}
}

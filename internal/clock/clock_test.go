package clock

import (
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want time.Time
	}{
		{
			name: "non-UTC input is returned in UTC",
			in:   "2026-12-06T12:30:15+02:00",
			want: time.Date(2026, time.December, 6, 10, 30, 15, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := Parse(tt.in)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.in, err)
			}
			if !got.Equal(tt.want) {
				t.Errorf("Parse(%q) = %v, want the instant %v", tt.in, got, tt.want)
			}
			if got.Location() != time.UTC {
				t.Errorf("Parse(%q) location = %v, want UTC", tt.in, got.Location())
			}
		})
	}
}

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

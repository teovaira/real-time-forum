package clock

import (
	"strings"
	"testing"
	"time"
)

func TestNowString(t *testing.T) {
	t.Parallel()

	before := time.Now().Truncate(time.Second)
	got := NowString()
	after := time.Now()

	if !strings.HasSuffix(got, "Z") {
		t.Errorf("NowString() = %q, want a UTC time ending in Z", got)
	}

	parsed, err := Parse(got)
	if err != nil {
		t.Fatalf("NowString() = %q is not a stored timestamp: %v", got, err)
	}
	if parsed.Before(before) || parsed.After(after) {
		t.Errorf("NowString() = %v, want a time between %v and %v", parsed, before, after)
	}
}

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

func TestParseRejectsMalformedInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
	}{
		{name: "empty", in: ""},
		{name: "not a time", in: "yesterday"},
		{name: "date without a zone", in: "2026-12-06T10:30:15"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := Parse(tt.in)
			if err == nil {
				t.Errorf("Parse(%q) = %v, want an error", tt.in, got)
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
		{
			name: "fraction of a second is dropped",
			in:   time.Date(2026, time.December, 6, 10, 30, 15, 123456789, time.UTC),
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

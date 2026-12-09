package clock

import "time"

// NowString returns the current time in the stored format, so callers never
// format time.Now() themselves and drift from each other.
func NowString() string {
	return Format(time.Now())
}

// Format renders t as an RFC3339 UTC string. Converting to UTC matters because
// stored timestamps are compared as text, which only sorts correctly when they
// all share one zone.
func Format(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// Parse reads a stored timestamp back into a time.Time, so the format is
// defined in this package alone.
func Parse(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

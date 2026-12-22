package chat

import (
	"strings"
	"testing"
)

func TestValidateMessageBodyTrims(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "plain text is kept", body: "hello", want: "hello"},
		{name: "surrounding whitespace is removed", body: " \t hello \n", want: "hello"},
		{name: "inner whitespace is kept", body: "  γεια  σου  ", want: "γεια  σου"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ValidateMessageBody(tt.body)
			if err != nil {
				t.Fatalf("ValidateMessageBody(%q) returned an error: %v", tt.body, err)
			}
			if got != tt.want {
				t.Errorf("ValidateMessageBody(%q) = %q, want %q", tt.body, got, tt.want)
			}
		})
	}
}

func TestValidateMessageBodyRejectsEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "empty", body: ""},
		{name: "spaces only", body: "   "},
		{name: "tabs and newlines only", body: "\t\r\n"},
		{name: "non-breaking space only", body: "\u00a0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got, err := ValidateMessageBody(tt.body); err == nil {
				t.Errorf("ValidateMessageBody(%q) = %q with no error, want an error", tt.body, got)
			}
		})
	}
}

// The bodies are too long to print, so the failures report lengths.
func TestValidateMessageBodyLimitsLength(t *testing.T) {
	t.Parallel()

	// The limit is written as a number, so a changed constant fails here.
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "2000 characters", body: strings.Repeat("a", 2000)},
		{name: "2001 characters", body: strings.Repeat("a", 2001), wantErr: true},
		{name: "2000 Greek characters", body: strings.Repeat("ω", 2000)},
		{name: "2001 Greek characters", body: strings.Repeat("ω", 2001), wantErr: true},
		{name: "2000 emoji", body: strings.Repeat("🎌", 2000)},
		{name: "2000 characters between spaces", body: "  " + strings.Repeat("a", 2000) + "  "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ValidateMessageBody(tt.body)
			if tt.wantErr {
				if err == nil {
					t.Errorf("returned %d bytes with no error, want an error", len(got))
				}
				return
			}
			if err != nil {
				t.Fatalf("returned an error: %v", err)
			}
			if want := strings.TrimSpace(tt.body); got != want {
				t.Errorf("returned %d bytes, want the %d trimmed bytes", len(got), len(want))
			}
		})
	}
}

package chat

import "testing"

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

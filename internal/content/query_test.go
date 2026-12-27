package content

import (
	"net/url"
	"reflect"
	"testing"
)

func TestParsePostQuery(t *testing.T) {
	t.Parallel()

	const viewerID int64 = 7

	tests := []struct {
		name  string
		query string
		want  PostFilter
	}{
		{name: "an empty query takes the defaults", query: "", want: PostFilter{Limit: 20}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			values, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatalf("bad test query %q: %v", tt.query, err)
			}

			got, err := ParsePostQuery(values, viewerID)
			if err != nil {
				t.Fatalf("ParsePostQuery(%q) error = %v, want none", tt.query, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParsePostQuery(%q) = %+v, want %+v", tt.query, got, tt.want)
			}
		})
	}
}

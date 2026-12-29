package content

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

// The handler sends these messages to the client as they are, so none may
// repeat what the client sent.
func TestParsePostQueryDoesNotEchoARefusedValue(t *testing.T) {
	t.Parallel()

	const value = "<script>"

	for _, key := range []string{"category", "filter", "limit", "offset"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()

			_, err := ParsePostQuery(url.Values{key: {value}}, 1)
			if err == nil {
				t.Fatalf("ParsePostQuery(%s=%s) error = nil, want one", key, value)
			}
			if strings.Contains(err.Error(), value) {
				t.Errorf("error = %q, want one without the client's value", err)
			}
		})
	}
}

func TestParsePostQuery(t *testing.T) {
	t.Parallel()

	const viewerID int64 = 7
	categoryID := int64(3)
	zero, negative := int64(0), int64(-1)
	viewer := viewerID

	tests := []struct {
		name    string
		query   string
		want    PostFilter
		wantErr bool
	}{
		{name: "an empty query takes the defaults", query: "", want: PostFilter{Limit: 20}},
		{name: "the smallest limit", query: "limit=1", want: PostFilter{Limit: 1}},
		{name: "the largest limit", query: "limit=50", want: PostFilter{Limit: 50}},
		{name: "a limit of zero", query: "limit=0", wantErr: true},
		{name: "a limit above the largest", query: "limit=51", wantErr: true},
		{name: "a limit that is not a number", query: "limit=ten", wantErr: true},
		{name: "an empty limit", query: "limit=", wantErr: true},
		{name: "an offset", query: "offset=40", want: PostFilter{Limit: 20, Offset: 40}},
		{name: "a huge offset", query: "offset=1000000000", want: PostFilter{Limit: 20, Offset: 1000000000}},
		{name: "a negative offset", query: "offset=-1", wantErr: true},
		{name: "an offset that is not a number", query: "offset=ten", wantErr: true},
		{name: "an empty offset", query: "offset=", wantErr: true},
		{name: "a category", query: "category=3", want: PostFilter{CategoryID: &categoryID, Limit: 20}},
		// No category has such an id, so these match no post rather than all.
		{name: "a category of zero", query: "category=0", want: PostFilter{CategoryID: &zero, Limit: 20}},
		{name: "a negative category", query: "category=-1", want: PostFilter{CategoryID: &negative, Limit: 20}},
		{name: "an empty category filters nothing", query: "category=", want: PostFilter{Limit: 20}},
		{name: "a category that is not a number", query: "category=action", wantErr: true},
		{name: "the viewer's posts", query: "filter=mine", want: PostFilter{CreatedByUserID: &viewer, Limit: 20}},
		{name: "the posts the viewer liked", query: "filter=liked", want: PostFilter{LikedByUserID: &viewer, Limit: 20}},
		{name: "an empty filter filters nothing", query: "filter=", want: PostFilter{Limit: 20}},
		{name: "an unknown filter", query: "filter=all", wantErr: true},
		{
			name:  "a filter and a category together",
			query: "filter=mine&category=3",
			want:  PostFilter{CategoryID: &categoryID, CreatedByUserID: &viewer, Limit: 20},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			values, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatalf("bad test query %q: %v", tt.query, err)
			}

			got, err := ParsePostQuery(values, viewerID)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParsePostQuery(%q) = %+v, want an error", tt.query, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsePostQuery(%q) error = %v, want none", tt.query, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParsePostQuery(%q) = %+v, want %+v", tt.query, got, tt.want)
			}
		})
	}
}

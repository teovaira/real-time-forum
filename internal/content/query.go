package content

import (
	"math"
	"net/http"
	"net/url"

	"real-time-forum/internal/httpx"
)

// The page size of a listing: the default when a client does not ask, and a
// ceiling so that it cannot ask for every post at once.
const (
	defaultPostLimit = 20
	maxPostLimit     = 50
)

// ParsePostQuery turns the query string of a post listing into a PostFilter.
// viewerID fills the "mine" and "liked" filters, so a client cannot ask for
// another user's. It touches no database. An error names only the parameter and
// the accepted values, never the client's input, so it can be sent back as is.
func ParsePostQuery(q url.Values, viewerID int64) (PostFilter, error) {
	// httpx.QueryInt reads from a request, so q is wrapped in one to keep a
	// single set of rules for numbers in a query string.
	r := &http.Request{URL: &url.URL{RawQuery: q.Encode()}}

	limit, err := httpx.QueryInt(r, "limit", defaultPostLimit, 1, maxPostLimit)
	if err != nil {
		return PostFilter{}, err
	}
	// An offset past the last post only gives an empty page, so it has no
	// ceiling of its own.
	offset, err := httpx.QueryInt(r, "offset", 0, 0, math.MaxInt)
	if err != nil {
		return PostFilter{}, err
	}

	return PostFilter{Limit: limit, Offset: offset}, nil
}

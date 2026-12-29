package content

import (
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"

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
	// httpx.QueryInt reads from a request, so q is wrapped in one to page this
	// list by the same rules as any other.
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

	filter := PostFilter{Limit: limit, Offset: offset}

	// An empty value means no filter, unlike an empty limit: a feed with no
	// category chosen can send the key alone. A category that does not exist is
	// not an error here, as finding out takes the database; it matches no post.
	if category := q.Get("category"); category != "" {
		id, err := strconv.ParseInt(category, 10, 64)
		if err != nil {
			return PostFilter{}, errors.New("category must be an integer")
		}
		filter.CategoryID = &id
	}

	switch q.Get("filter") {
	case "mine":
		filter.CreatedByUserID = &viewerID
	case "liked":
		filter.LikedByUserID = &viewerID
	case "":
		// No filter chosen, as with an empty category.
	default:
		// Ignoring it would answer every post, and a misspelled filter would
		// look as if it had worked.
		return PostFilter{}, errors.New("filter must be mine or liked")
	}

	return filter, nil
}

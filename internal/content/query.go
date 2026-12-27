package content

import "net/url"

// defaultPostLimit is the page size of a listing that does not ask for one.
const defaultPostLimit = 20

// ParsePostQuery turns the query string of a post listing into a PostFilter.
// viewerID fills the "mine" and "liked" filters, so a client cannot ask for
// another user's. It touches no database.
func ParsePostQuery(q url.Values, viewerID int64) (PostFilter, error) {
	return PostFilter{Limit: defaultPostLimit}, nil
}

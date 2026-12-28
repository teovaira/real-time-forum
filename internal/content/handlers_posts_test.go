package content

import (
	"cmp"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"real-time-forum/internal/httpx"
	"real-time-forum/internal/models"
	"real-time-forum/internal/testutil"
)

func TestListCategoriesHandlerHidesADatabaseError(t *testing.T) {
	t.Parallel()

	db := testutil.NewTestDB(t)
	cookie := testutil.LoginAs(t, db, testutil.CreateUser(t, db, "alice").ID)
	// Only the handler's table goes: closing the database would make the session
	// lookup answer the 500, before the handler runs.
	if _, err := db.Exec("DROP TABLE categories"); err != nil {
		t.Fatalf("drop the categories table: %v", err)
	}

	rec := httptest.NewRecorder()
	req := testutil.NewJSONRequest(t, http.MethodGet, "/api/categories", nil, cookie)
	newContentHandler(db).ServeHTTP(rec, req)

	testutil.AssertError(t, rec, http.StatusInternalServerError, httpx.CodeInternal)
	if body := rec.Body.String(); strings.Contains(body, "no such table") {
		t.Errorf("body = %s, want no database error in it", body)
	}
}

func TestListCategoriesHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		stored []models.Category // the ids are those a fresh table gives
		want   []models.Category
	}{
		{
			name: "every stored category",
			stored: []models.Category{
				{Name: "Action", Kind: "genre"},
				{Name: "News", Kind: "discussion"},
			},
			want: []models.Category{
				{ID: 1, Name: "Action", Kind: "genre"},
				{ID: 2, Name: "News", Kind: "discussion"},
			},
		},
		{name: "no categories as an empty list", want: []models.Category{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newPostTestDB(t)
			for _, category := range tt.stored {
				insertPostTestCategory(t, db, category.Name, category.Kind)
			}
			cookie := testutil.LoginAs(t, db, testutil.CreateUser(t, db, "alice").ID)

			rec := httptest.NewRecorder()
			req := testutil.NewJSONRequest(t, http.MethodGet, "/api/categories", nil, cookie)
			newContentHandler(db).ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
			}
			got := testutil.DecodeBody[struct {
				Categories []models.Category `json:"categories"`
			}](t, rec).Categories
			// The list has no promised order.
			slices.SortFunc(got, func(a, b models.Category) int { return cmp.Compare(a.ID, b.ID) })
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("categories = %#v, want %#v", got, tt.want)
			}
		})
	}
}

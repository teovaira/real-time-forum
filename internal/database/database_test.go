package database

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// openTemp connects to a fresh database file. A file, not :memory:, because
// every pooled connection would get its own empty in-memory database.
//
// openTemp and newDB repeat what testutil.NewTestDB does on purpose: testutil
// imports this package, so these tests cannot import testutil without an
// import cycle.
func openTemp(t *testing.T) *sql.DB {
	t.Helper()

	db, err := Connect(filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}
	t.Cleanup(func() { db.Close() })

	return db
}

func TestInitCreatesTheSchema(t *testing.T) {
	t.Parallel()

	db := openTemp(t)

	if err := Init(db); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	var tables int
	err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'users'").Scan(&tables)
	if err != nil {
		t.Fatalf("reading sqlite_master: %v", err)
	}
	if tables != 1 {
		t.Errorf("users tables after Init() = %d, want 1", tables)
	}
}

func TestConnectRejectsAPathThatWouldBreakTheURI(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		file string
	}{
		{name: "question mark ends the path", file: "forum?.db"},
		{name: "hash cuts the path", file: "forum#1.db"},
		{name: "percent escape names another file", file: "forum%41.db"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), tt.file)

			db, err := Connect(path)
			if err == nil {
				db.Close()
				t.Errorf("Connect(%q) error = nil, want an error", path)
			}
		})
	}
}

func TestConnectFailsForAPathInAMissingDirectory(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "missing", "forum.db")

	db, err := Connect(path)
	if err == nil {
		db.Close()
		t.Errorf("Connect(%q) error = nil, want an error", path)
	}
}

func TestConnectLetsAReadThenWriteTransactionWaitItsTurn(t *testing.T) {
	t.Parallel()

	// How long the other writer gets to commit while the transaction is open,
	// and how long its write may then wait for the lock.
	const (
		otherWriterHeadStart = 300 * time.Millisecond
		otherWriterDeadline  = 6 * time.Second
	)

	db := newDB(t)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Begin() error = %v", err)
	}
	var categories int
	if err := tx.QueryRow("SELECT COUNT(*) FROM categories").Scan(&categories); err != nil {
		t.Fatalf("reading in the transaction: %v", err)
	}

	otherDone := make(chan error, 1)
	go func() {
		_, err := db.Exec("INSERT INTO categories (name, kind) VALUES ('Other', 'genre')")
		otherDone <- err
	}()
	var otherErr error
	otherFinished := false
	select {
	case otherErr = <-otherDone:
		otherFinished = true
	case <-time.After(otherWriterHeadStart):
	}

	_, txErr := tx.Exec("INSERT INTO categories (name, kind) VALUES ('Mine', 'genre')")
	if txErr == nil {
		txErr = tx.Commit()
	} else {
		tx.Rollback()
	}
	if !otherFinished {
		select {
		case otherErr = <-otherDone:
		case <-time.After(otherWriterDeadline):
			t.Fatal("the other write never finished")
		}
	}

	if txErr != nil {
		t.Errorf("transaction write after reading: error = %v, want none", txErr)
	}
	if otherErr != nil {
		t.Errorf("other connection's write: error = %v, want none", otherErr)
	}
}

func TestConnectSetsTheBusyTimeout(t *testing.T) {
	t.Parallel()

	const wantMillis = 5000

	db := openTemp(t)

	var millis int
	if err := db.QueryRow("PRAGMA busy_timeout").Scan(&millis); err != nil {
		t.Fatalf("reading busy_timeout: %v", err)
	}
	if millis != wantMillis {
		t.Errorf("PRAGMA busy_timeout = %d, want %d", millis, wantMillis)
	}
}

func TestConnectUsesWriteAheadLogging(t *testing.T) {
	t.Parallel()

	db := openTemp(t)

	var mode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatalf("reading journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Errorf("PRAGMA journal_mode = %q, want %q", mode, "wal")
	}
}

// newDB returns a connected database with the schema applied.
func newDB(t *testing.T) *sql.DB {
	t.Helper()

	db := openTemp(t)
	if err := Init(db); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	return db
}

// insertUser inserts a user with the given identifying fields and returns the
// database's error, so a test can assert on a rejected row.
func insertUser(db *sql.DB, nickname, email string, age int, gender string) error {
	_, err := db.Exec(
		`INSERT INTO users (nickname, email, password_hash, first_name, last_name, age, gender, created_at)
		 VALUES (?, ?, 'hash', 'Teo', 'V', ?, ?, '2026-12-06T10:30:15Z')`,
		nickname, email, age, gender,
	)
	return err
}

func TestSchemaAcceptsOnlyAgesFromThirteenToOneHundredTwenty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		age     int
		wantErr bool
	}{
		{name: "one below the minimum", age: 12, wantErr: true},
		{name: "minimum", age: 13},
		{name: "maximum", age: 120},
		{name: "one above the maximum", age: 121, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)

			err := insertUser(db, "teo", "teo@test.dev", tt.age, "male")

			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
					t.Errorf("age %d: error = %v, want a CHECK failure", tt.age, err)
				}
			} else if err != nil {
				t.Errorf("age %d: error = %v, want none", tt.age, err)
			}
		})
	}
}

func TestSchemaAcceptsOnlyTheThreeGenders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		gender  string
		wantErr bool
	}{
		{name: "male", gender: "male"},
		{name: "female", gender: "female"},
		{name: "other", gender: "other"},
		{name: "unknown value", gender: "robot", wantErr: true},
		{name: "wrong case", gender: "Male", wantErr: true},
		{name: "empty", gender: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)

			err := insertUser(db, "teo", "teo@test.dev", 30, tt.gender)

			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
					t.Errorf("gender %q: error = %v, want a CHECK failure", tt.gender, err)
				}
			} else if err != nil {
				t.Errorf("gender %q: error = %v, want none", tt.gender, err)
			}
		})
	}
}

func TestSchemaTreatsNicknameAndEmailAsCaseInsensitive(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		nickname   string
		email      string
		wantFailOn string
	}{
		{name: "nickname differing in case", nickname: "TEO", email: "other@test.dev", wantFailOn: "users.nickname"},
		{name: "email differing in case", nickname: "other", email: "TEO@TEST.DEV", wantFailOn: "users.email"},
		{name: "different nickname and email", nickname: "other", email: "other@test.dev"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)
			if err := insertUser(db, "Teo", "teo@test.dev", 30, "male"); err != nil {
				t.Fatalf("inserting the first user: %v", err)
			}

			err := insertUser(db, tt.nickname, tt.email, 30, "male")

			if tt.wantFailOn != "" {
				want := "UNIQUE constraint failed: " + tt.wantFailOn
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("second user (%q, %q): error = %v, want %q", tt.nickname, tt.email, err, want)
				}
			} else if err != nil {
				t.Errorf("second user (%q, %q): error = %v, want none", tt.nickname, tt.email, err)
			}
		})
	}
}

func TestSchemaRejectsMessageToOneself(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		sender   int
		receiver int
		wantErr  bool
	}{
		{name: "to oneself", sender: 1, receiver: 1, wantErr: true},
		{name: "to another user", sender: 1, receiver: 2},
		{name: "in the other direction", sender: 2, receiver: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)
			// A fresh database numbers its first two users 1 and 2.
			for _, nickname := range []string{"teo", "eleana"} {
				if err := insertUser(db, nickname, nickname+"@test.dev", 30, "male"); err != nil {
					t.Fatalf("inserting user %q: %v", nickname, err)
				}
			}

			_, err := db.Exec(
				"INSERT INTO messages (sender_id, receiver_id, body, created_at) VALUES (?, ?, 'hi', '2026-12-06T10:30:15Z')",
				tt.sender, tt.receiver,
			)

			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
					t.Errorf("message %d -> %d: error = %v, want a CHECK failure", tt.sender, tt.receiver, err)
				}
			} else if err != nil {
				t.Errorf("message %d -> %d: error = %v, want none", tt.sender, tt.receiver, err)
			}
		})
	}
}

func TestInitOnAnExistingDatabaseChangesNothing(t *testing.T) {
	t.Parallel()

	db := newDB(t)

	if err := insertUser(db, "teo", "teo@test.dev", 30, "male"); err != nil {
		t.Fatalf("inserting a user: %v", err)
	}

	// Ids are part of the snapshot: posts link to categories by id, so a
	// second Init that renumbered them would break every link.
	snapshot := func() []string {
		t.Helper()

		var rows []string
		for _, query := range []string{
			"SELECT id || '|' || name || '|' || kind FROM categories ORDER BY id",
			"SELECT id || '|' || nickname || '|' || email || '|' || age || '|' || gender FROM users ORDER BY id",
		} {
			rows = append(rows, readStrings(t, db, query)...)
		}
		return rows
	}
	before := snapshot()

	if err := Init(db); err != nil {
		t.Fatalf("second Init() error = %v", err)
	}

	after := snapshot()
	if len(after) != len(before) {
		t.Fatalf("rows after a second Init() = %d, want the %d from before", len(after), len(before))
	}
	for i := range before {
		if after[i] != before[i] {
			t.Errorf("row %d after a second Init() = %q, want %q", i, after[i], before[i])
		}
	}
}

// readStrings runs a query that selects one text column and returns its rows.
func readStrings(t *testing.T, db *sql.DB, query string) []string {
	t.Helper()

	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	defer rows.Close()

	var values []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			t.Fatalf("%s: scanning: %v", query, err)
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return values
}

func TestSchemaRejectsRowsPointingAtAMissingParent(t *testing.T) {
	t.Parallel()

	// Every row points one reference at the missing id 999; the other ids
	// (user 1, post 1, category 1) exist.
	tests := []struct {
		name   string
		insert string
	}{
		{
			name:   "comment on an unknown post",
			insert: "INSERT INTO comments (post_id, user_id, body, created_at) VALUES (999, 1, 'b', '2026-12-06T10:30:15Z')",
		},
		{
			name:   "comment by an unknown user",
			insert: "INSERT INTO comments (post_id, user_id, body, created_at) VALUES (1, 999, 'b', '2026-12-06T10:30:15Z')",
		},
		{
			name:   "session of an unknown user",
			insert: "INSERT INTO sessions (token, user_id, created_at, expires_at) VALUES ('t', 999, '2026-12-06T10:30:15Z', '2026-12-06T12:30:15Z')",
		},
		{
			name:   "reaction by an unknown user",
			insert: "INSERT INTO reactions (user_id, target_id, target_type, value, created_at) VALUES (999, 1, 'post', 1, '2026-12-06T10:30:15Z')",
		},
		{
			name:   "category link of an unknown post",
			insert: "INSERT INTO post_categories (post_id, category_id) VALUES (999, 1)",
		},
		{
			name:   "category link of an unknown category",
			insert: "INSERT INTO post_categories (post_id, category_id) VALUES (1, 999)",
		},
		{
			name:   "message from an unknown sender",
			insert: "INSERT INTO messages (sender_id, receiver_id, body, created_at) VALUES (999, 1, 'hi', '2026-12-06T10:30:15Z')",
		},
		{
			name:   "message to an unknown receiver",
			insert: "INSERT INTO messages (sender_id, receiver_id, body, created_at) VALUES (1, 999, 'hi', '2026-12-06T10:30:15Z')",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)
			if err := insertUser(db, "teo", "teo@test.dev", 30, "male"); err != nil {
				t.Fatalf("inserting the user: %v", err)
			}
			_, err := db.Exec("INSERT INTO posts (user_id, title, body, created_at) VALUES (1, 't', 'b', '2026-12-06T10:30:15Z')")
			if err != nil {
				t.Fatalf("inserting the post: %v", err)
			}

			_, err = db.Exec(tt.insert)

			if err == nil || !strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
				t.Errorf("error = %v, want a foreign key failure", err)
			}
		})
	}
}

func TestSchemaAcceptsOnlyPostAndCommentReactionTargets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		targetType string
		wantErr    bool
	}{
		{name: "post", targetType: "post"},
		{name: "comment", targetType: "comment"},
		{name: "unknown value", targetType: "message", wantErr: true},
		{name: "wrong case", targetType: "Post", wantErr: true},
		{name: "empty", targetType: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)
			if err := insertUser(db, "teo", "teo@test.dev", 30, "male"); err != nil {
				t.Fatalf("inserting the user: %v", err)
			}

			_, err := db.Exec(
				`INSERT INTO reactions (user_id, target_id, target_type, value, created_at)
				 VALUES (1, 1, ?, 1, '2026-12-06T10:30:15Z')`,
				tt.targetType,
			)

			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
					t.Errorf("target type %q: error = %v, want a CHECK failure", tt.targetType, err)
				}
			} else if err != nil {
				t.Errorf("target type %q: error = %v, want none", tt.targetType, err)
			}
		})
	}
}

func TestSchemaAcceptsOnlyLikeAndDislikeReactionValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		value   int
		wantErr bool
	}{
		{name: "like", value: 1},
		{name: "dislike", value: -1},
		{name: "zero", value: 0, wantErr: true},
		{name: "above like", value: 2, wantErr: true},
		{name: "below dislike", value: -2, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)
			if err := insertUser(db, "teo", "teo@test.dev", 30, "male"); err != nil {
				t.Fatalf("inserting the user: %v", err)
			}

			_, err := db.Exec(
				`INSERT INTO reactions (user_id, target_id, target_type, value, created_at)
				 VALUES (1, 1, 'post', ?, '2026-12-06T10:30:15Z')`,
				tt.value,
			)

			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
					t.Errorf("value %d: error = %v, want a CHECK failure", tt.value, err)
				}
			} else if err != nil {
				t.Errorf("value %d: error = %v, want none", tt.value, err)
			}
		})
	}
}

func TestSchemaAcceptsOnlyTheFourCategoryKinds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		kind    string
		wantErr bool
	}{
		{name: "demographic", kind: "demographic"},
		{name: "genre", kind: "genre"},
		{name: "theme", kind: "theme"},
		{name: "discussion", kind: "discussion"},
		{name: "unknown value", kind: "unknown", wantErr: true},
		{name: "wrong case", kind: "Genre", wantErr: true},
		{name: "empty", kind: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)

			_, err := db.Exec("INSERT INTO categories (name, kind) VALUES ('Test', ?)", tt.kind)

			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
					t.Errorf("kind %q: error = %v, want a CHECK failure", tt.kind, err)
				}
			} else if err != nil {
				t.Errorf("kind %q: error = %v, want none", tt.kind, err)
			}
		})
	}
}

func TestInitSeedsTheCategories(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind string
		want int
	}{
		{kind: "demographic", want: 4},
		{kind: "genre", want: 9},
		{kind: "theme", want: 5},
		{kind: "discussion", want: 6},
	}

	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)

			var got int
			if err := db.QueryRow("SELECT COUNT(*) FROM categories WHERE kind = ?", tt.kind).Scan(&got); err != nil {
				t.Fatalf("counting %s categories: %v", tt.kind, err)
			}
			if got != tt.want {
				t.Errorf("%s categories after Init() = %d, want %d", tt.kind, got, tt.want)
			}
		})
	}
}

func TestSchemaRejectsPostOfUnknownUser(t *testing.T) {
	t.Parallel()

	db := newDB(t)

	_, err := db.Exec(
		"INSERT INTO posts (user_id, title, body, created_at) VALUES (999, 't', 'b', '2026-12-06T10:30:15Z')",
	)
	if err == nil || !strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
		t.Errorf("insert with unknown user_id: error = %v, want a foreign key failure", err)
	}
}

func TestConnectEnablesForeignKeys(t *testing.T) {
	t.Parallel()

	db := openTemp(t)

	var enabled int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&enabled); err != nil {
		t.Fatalf("reading foreign_keys: %v", err)
	}
	if enabled != 1 {
		t.Errorf("PRAGMA foreign_keys = %d, want 1", enabled)
	}
}

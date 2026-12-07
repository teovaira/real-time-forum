package database

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

// openTemp connects to a fresh database file. A file, not :memory:, because
// every pooled connection would get its own empty in-memory database.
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

func TestConnectWaitsForALockedDatabase(t *testing.T) {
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

			_, err := db.Exec(
				`INSERT INTO users (nickname, email, password_hash, first_name, last_name, age, gender, created_at)
				 VALUES ('teo', 'teo@test.dev', 'hash', 'Teo', 'V', ?, 'male', '2026-12-06T10:30:15Z')`,
				tt.age,
			)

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

			_, err := db.Exec(
				`INSERT INTO users (nickname, email, password_hash, first_name, last_name, age, gender, created_at)
				 VALUES ('teo', 'teo@test.dev', 'hash', 'Teo', 'V', 30, ?, '2026-12-06T10:30:15Z')`,
				tt.gender,
			)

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

	const insertUser = `INSERT INTO users (nickname, email, password_hash, first_name, last_name, age, gender, created_at)
		VALUES (?, ?, 'hash', 'Teo', 'V', 30, 'male', '2026-12-06T10:30:15Z')`

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := newDB(t)
			if _, err := db.Exec(insertUser, "Teo", "teo@test.dev"); err != nil {
				t.Fatalf("inserting the first user: %v", err)
			}

			_, err := db.Exec(insertUser, tt.nickname, tt.email)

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
			_, err := db.Exec(
				`INSERT INTO users (id, nickname, email, password_hash, first_name, last_name, age, gender, created_at)
				 VALUES (1, 'teo', 'teo@test.dev', 'hash', 'Teo', 'V', 30, 'male', '2026-12-06T10:30:15Z'),
				        (2, 'eleana', 'eleana@test.dev', 'hash', 'Eleana', 'G', 30, 'female', '2026-12-06T10:30:15Z')`,
			)
			if err != nil {
				t.Fatalf("inserting the users: %v", err)
			}

			_, err = db.Exec(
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

	_, err := db.Exec(
		`INSERT INTO users (nickname, email, password_hash, first_name, last_name, age, gender, created_at)
		 VALUES ('teo', 'teo@test.dev', 'hash', 'Teo', 'V', 30, 'male', '2026-12-06T10:30:15Z')`,
	)
	if err != nil {
		t.Fatalf("inserting a user: %v", err)
	}

	count := func(query string) int {
		t.Helper()

		var n int
		if err := db.QueryRow(query).Scan(&n); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return n
	}
	categoriesBefore := count("SELECT COUNT(*) FROM categories")

	if err := Init(db); err != nil {
		t.Fatalf("second Init() error = %v", err)
	}

	if got := count("SELECT COUNT(*) FROM users"); got != 1 {
		t.Errorf("users after a second Init() = %d, want the 1 inserted before", got)
	}
	if got := count("SELECT COUNT(*) FROM categories"); got != categoriesBefore {
		t.Errorf("categories after a second Init() = %d, want %d", got, categoriesBefore)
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

package database

import (
	"database/sql"
	_ "embed"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// connectionOptions are driver options, set in the DSN because they apply to
// each connection of the pool and a one-off PRAGMA would reach only one:
// foreign keys are off in SQLite unless asked for; WAL lets reads continue
// during a write; the busy timeout (milliseconds) makes a second writer wait
// instead of failing at once with "database is locked"; and an immediate
// transaction lock takes the write lock when a transaction begins, because a
// transaction that reads first and writes later would otherwise fail at once,
// with no wait, if another connection wrote in between. Since even a read-only
// transaction then holds the write lock until it ends, pure reads stay outside
// transactions and transactions stay short.
const connectionOptions = "_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000&_txlock=immediate"

// uriBreakingChars cannot appear in a database path, because the file: URI
// reads each one as syntax and a different file would be opened: a "?" ends
// the path and also swallows the first option above, a "#" ends the path, and
// a "%" starts an escape that is decoded into another character.
const uriBreakingChars = "?#%"

// Connect opens the SQLite database at path. Opening goes through here so that
// every connection in the pool gets the same settings. It opens one connection
// at once, because sql.Open alone touches nothing and a bad path would only
// fail at the first query.
func Connect(path string) (*sql.DB, error) {
	if strings.ContainsAny(path, uriBreakingChars) {
		return nil, fmt.Errorf("database path %q must not contain any of %q", path, uriBreakingChars)
	}

	db, err := sql.Open("sqlite3", "file:"+path+"?"+connectionOptions)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// schema is embedded at build time, so the binary carries it and needs no
// schema file beside it at run time.
//
//go:embed schema.sql
var schema string

// Init creates the schema. It is safe to run on every start, so the server
// needs no separate setup step.
func Init(db *sql.DB) error {
	_, err := db.Exec(schema)
	return err
}

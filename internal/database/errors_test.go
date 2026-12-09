package database

import (
	"errors"
	"fmt"
	"testing"

	"github.com/mattn/go-sqlite3"
)

func TestIsUniqueViolationClassifiesErrors(t *testing.T) {
	t.Parallel()

	unique := sqlite3.Error{Code: sqlite3.ErrConstraint, ExtendedCode: sqlite3.ErrConstraintUnique}
	notNull := sqlite3.Error{Code: sqlite3.ErrConstraint, ExtendedCode: sqlite3.ErrConstraintNotNull}

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "another constraint", err: notNull, want: false},
		{name: "plain error whose text mentions the words", err: errors.New("unique constraint failed: users.email"), want: false},
		{name: "nil", err: nil, want: false},
		{name: "wrapped unique violation", err: fmt.Errorf("create user: %w", unique), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := IsUniqueViolation(tt.err); got != tt.want {
				t.Errorf("IsUniqueViolation(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestIsUniqueViolationDetectsADuplicate(t *testing.T) {
	t.Parallel()

	db := newDB(t)
	if err := insertUser(db, "teo", "teo@test.dev", 30, "male"); err != nil {
		t.Fatalf("inserting the first user: %v", err)
	}

	err := insertUser(db, "teo", "other@test.dev", 30, "male")

	if !IsUniqueViolation(err) {
		t.Errorf("IsUniqueViolation(%v) = false, want true", err)
	}
}

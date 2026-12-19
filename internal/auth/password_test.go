package auth

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword(t *testing.T) {
	t.Parallel()

	hash1, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}
	if hash1 == "" {
		t.Fatal("HashPassword returned an empty hash")
	}

	hash2, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}
	if hash1 == hash2 {
		t.Error("hashing the same password twice produced identical hashes; expected different salts")
	}
}

// The stored hashes are only as strong as their cost, and nothing else in the
// suite would notice a cost lowered to speed the tests up.
func TestHashPasswordUsesTheProductionCost(t *testing.T) {
	t.Parallel()

	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}

	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		t.Fatalf("bcrypt.Cost returned an error: %v", err)
	}
	if cost != bcrypt.DefaultCost {
		t.Errorf("cost = %d, want %d", cost, bcrypt.DefaultCost)
	}
}

// bcrypt reads at most 72 bytes of a password, so HashPassword must refuse a
// longer one instead of silently ignoring its tail: two passwords that differ
// only after byte 72 would otherwise hash the same.
func TestHashPasswordRejectsMoreThan72Bytes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		length  int
		wantErr bool
	}{
		{name: "72 bytes is the longest accepted", length: 72, wantErr: false},
		{name: "73 bytes is refused", length: 73, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPassword(strings.Repeat("a", tt.length))
			if (err != nil) != tt.wantErr {
				t.Errorf("HashPassword(%d bytes) error = %v, want an error: %v", tt.length, err, tt.wantErr)
			}
			if tt.wantErr && hash != "" {
				t.Errorf("HashPassword(%d bytes) = %q, want an empty hash with the error", tt.length, hash)
			}
		})
	}
}

func TestCheckPassword(t *testing.T) {
	t.Parallel()

	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}

	if !CheckPassword(hash, "correct horse battery staple") {
		t.Error("CheckPassword returned false for the correct password")
	}

	if CheckPassword(hash, "wrong password") {
		t.Error("CheckPassword returned true for an incorrect password")
	}
}

func TestCheckPasswordReturnsFalseForAMalformedHash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		hash string
	}{
		{name: "empty", hash: ""},
		{name: "not a bcrypt hash", hash: "not-a-hash"},
		{name: "truncated bcrypt hash", hash: "$2a$10$abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if CheckPassword(tt.hash, "correct horse battery staple") {
				t.Errorf("CheckPassword returned true for the hash %q", tt.hash)
			}
		})
	}
}

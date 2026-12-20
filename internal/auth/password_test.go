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

// bcrypt compares only the first 72 bytes, so without its own limit
// CheckPassword would accept a longer password that merely starts with the
// registered one. No stored hash comes from such a password, because
// HashPassword refuses it.
func TestCheckPasswordRejectsMoreThan72Bytes(t *testing.T) {
	t.Parallel()

	password := strings.Repeat("a", 72)
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{name: "72 bytes is the longest accepted", password: password, want: true},
		{name: "73 bytes with the same first 72 is refused", password: password + "b", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := CheckPassword(hash, tt.password); got != tt.want {
				t.Errorf("CheckPassword(%d bytes) = %v, want %v", len(tt.password), got, tt.want)
			}
		})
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

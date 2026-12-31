package security

import (
	"strings"
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "StrongPassword123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("unexpected hash format: %s", hash)
	}

	if hash == password {
		t.Fatal("password must not be stored in plaintext")
	}
}

func TestVerifyPassword(t *testing.T) {
	password := "StrongPassword123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	valid, err := VerifyPassword(password, hash)
	if err != nil {
		t.Fatalf("VerifyPassword returned error: %v", err)
	}
	if !valid {
		t.Fatal("correct password was rejected")
	}

	valid, err = VerifyPassword("WrongPassword123!", hash)
	if err != nil {
		t.Fatalf("VerifyPassword returned error: %v", err)
	}
	if valid {
		t.Fatal("incorrect password was accepted")
	}
}

func TestHashPasswordUsesUniqueSalts(t *testing.T) {
	password := "StrongPassword123!"

	first, err := HashPassword(password)
	if err != nil {
		t.Fatalf("first HashPassword returned error: %v", err)
	}

	second, err := HashPassword(password)
	if err != nil {
		t.Fatalf("second HashPassword returned error: %v", err)
	}

	if first == second {
		t.Fatal("identical passwords must produce different hashes")
	}
}

func TestHashPasswordRejectsInvalidLengths(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{name: "too short", password: "short"},
		{name: "too long", password: strings.Repeat("a", 129)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := HashPassword(test.password)
			if err != ErrInvalidPassword {
				t.Fatalf("expected ErrInvalidPassword, got %v", err)
			}
		})
	}
}

func TestVerifyPasswordRejectsMalformedHash(t *testing.T) {
	_, err := VerifyPassword("StrongPassword123!", "not-a-valid-hash")
	if err != ErrInvalidHash {
		t.Fatalf("expected ErrInvalidHash, got %v", err)
	}
}

func TestVerifyPasswordRejectsInvalidPasswordLength(t *testing.T) {
	hash, err := HashPassword("StrongPassword123!")
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	valid, err := VerifyPassword("", hash)
	if err != nil {
		t.Fatalf("VerifyPassword returned error: %v", err)
	}
	if valid {
		t.Fatal("empty password must not be accepted")
	}
}

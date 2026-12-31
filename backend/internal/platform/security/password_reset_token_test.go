package security

import (
	"encoding/base64"
	"encoding/hex"
	"testing"
)

func TestGeneratePasswordResetToken(t *testing.T) {
	first, err := GeneratePasswordResetToken()
	if err != nil {
		t.Fatalf("GeneratePasswordResetToken() error = %v", err)
	}

	second, err := GeneratePasswordResetToken()
	if err != nil {
		t.Fatalf("GeneratePasswordResetToken() second call error = %v", err)
	}

	if first == second {
		t.Fatal("GeneratePasswordResetToken() returned duplicate tokens")
	}

	decoded, err := base64.RawURLEncoding.DecodeString(first)
	if err != nil {
		t.Fatalf("generated token is not valid URL-safe base64: %v", err)
	}

	if len(decoded) != 32 {
		t.Fatalf("decoded token length = %d, want 32", len(decoded))
	}
}

func TestHashPasswordResetToken(t *testing.T) {
	token := "example-password-reset-token"

	firstHash := HashPasswordResetToken(token)
	secondHash := HashPasswordResetToken(token)

	if firstHash != secondHash {
		t.Fatal("HashPasswordResetToken() is not deterministic")
	}

	if firstHash == token {
		t.Fatal("HashPasswordResetToken() returned the raw token")
	}

	if len(firstHash) != 64 {
		t.Fatalf("hash length = %d, want 64", len(firstHash))
	}

	if _, err := hex.DecodeString(firstHash); err != nil {
		t.Fatalf("hash is not valid hexadecimal: %v", err)
	}
}

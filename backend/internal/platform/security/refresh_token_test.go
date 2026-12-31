package security

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestGenerateRefreshToken(t *testing.T) {
	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken returned error: %v", err)
	}

	if token == "" {
		t.Fatal("expected a non-empty refresh token")
	}

	if strings.Contains(token, "=") {
		t.Fatal("expected unpadded URL-safe Base64 encoding")
	}

	if len(token) != 43 {
		t.Fatalf("expected 43 characters, got %d", len(token))
	}
}

func TestGenerateRefreshTokenUsesUniqueValues(t *testing.T) {
	first, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("first GenerateRefreshToken returned error: %v", err)
	}

	second, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("second GenerateRefreshToken returned error: %v", err)
	}

	if first == second {
		t.Fatal("expected independently generated refresh tokens to differ")
	}
}

func TestHashRefreshToken(t *testing.T) {
	token := "example-refresh-token"

	firstHash, err := HashRefreshToken(token)
	if err != nil {
		t.Fatalf("HashRefreshToken returned error: %v", err)
	}

	secondHash, err := HashRefreshToken(token)
	if err != nil {
		t.Fatalf("second HashRefreshToken returned error: %v", err)
	}

	if firstHash != secondHash {
		t.Fatal("expected identical tokens to produce identical hashes")
	}

	if len(firstHash) != 64 {
		t.Fatalf("expected 64 hexadecimal characters, got %d", len(firstHash))
	}

	if _, err := hex.DecodeString(firstHash); err != nil {
		t.Fatalf("expected valid hexadecimal hash: %v", err)
	}
}

func TestHashRefreshTokenProducesDifferentHashes(t *testing.T) {
	firstHash, err := HashRefreshToken("first-refresh-token")
	if err != nil {
		t.Fatalf("first HashRefreshToken returned error: %v", err)
	}

	secondHash, err := HashRefreshToken("second-refresh-token")
	if err != nil {
		t.Fatalf("second HashRefreshToken returned error: %v", err)
	}

	if firstHash == secondHash {
		t.Fatal("expected different tokens to produce different hashes")
	}
}

func TestHashRefreshTokenRejectsEmptyToken(t *testing.T) {
	_, err := HashRefreshToken("")
	if err != ErrEmptyRefreshToken {
		t.Fatalf("expected ErrEmptyRefreshToken, got %v", err)
	}
}

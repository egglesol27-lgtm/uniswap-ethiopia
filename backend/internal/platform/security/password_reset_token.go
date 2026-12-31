package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// GeneratePasswordResetToken creates a cryptographically secure,
// URL-safe token containing 32 random bytes.
func GeneratePasswordResetToken() (string, error) {
	raw := make([]byte, 32)

	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// HashPasswordResetToken returns the SHA-256 hex digest used for
// storing and looking up password-reset tokens in the database.
func HashPasswordResetToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

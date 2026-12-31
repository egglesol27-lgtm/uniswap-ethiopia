package security

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testJWTSecret = "test-secret-with-at-least-32-characters"

func TestGenerateAndValidateAccessToken(t *testing.T) {
	service, err := NewJWTService(testJWTSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTService returned error: %v", err)
	}

	userID := uuid.NewString()

	token, err := service.GenerateAccessToken(userID, "STUDENT")
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	claims, err := service.ValidateAccessToken(token)
	if err != nil {
		t.Fatalf("ValidateAccessToken returned error: %v", err)
	}

	if claims.Subject != userID {
		t.Fatalf("expected subject %s, got %s", userID, claims.Subject)
	}

	if claims.Role != "STUDENT" {
		t.Fatalf("expected role STUDENT, got %s", claims.Role)
	}

	if claims.Issuer != accessTokenIssuer {
		t.Fatalf("unexpected issuer: %s", claims.Issuer)
	}

	if claims.ID == "" {
		t.Fatal("expected a token ID")
	}
}

func TestGenerateAccessTokenRejectsInvalidUserID(t *testing.T) {
	service, err := NewJWTService(testJWTSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTService returned error: %v", err)
	}

	_, err = service.GenerateAccessToken("invalid-user-id", "STUDENT")
	if err == nil {
		t.Fatal("expected invalid user ID to be rejected")
	}
}

func TestGenerateAccessTokenRejectsInvalidRole(t *testing.T) {
	service, err := NewJWTService(testJWTSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTService returned error: %v", err)
	}

	_, err = service.GenerateAccessToken(uuid.NewString(), "UNKNOWN_ROLE")
	if err != ErrInvalidRole {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}
}

func TestValidateAccessTokenRejectsExpiredToken(t *testing.T) {
	service, err := NewJWTService(testJWTSecret, -time.Minute)
	if err == nil {
		t.Fatal("expected non-positive token lifetime to be rejected")
	}

	service, err = NewJWTService(testJWTSecret, time.Nanosecond)
	if err != nil {
		t.Fatalf("NewJWTService returned error: %v", err)
	}

	token, err := service.GenerateAccessToken(uuid.NewString(), "STUDENT")
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	time.Sleep(1100 * time.Millisecond)

	_, err = service.ValidateAccessToken(token)
	if err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}

func TestValidateAccessTokenRejectsWrongSecret(t *testing.T) {
	first, err := NewJWTService(testJWTSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("first NewJWTService returned error: %v", err)
	}

	second, err := NewJWTService("another-test-secret-with-32-characters", 15*time.Minute)
	if err != nil {
		t.Fatalf("second NewJWTService returned error: %v", err)
	}

	token, err := first.GenerateAccessToken(uuid.NewString(), "STUDENT")
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	_, err = second.ValidateAccessToken(token)
	if err == nil {
		t.Fatal("expected token signed with another secret to be rejected")
	}
}

func TestValidateAccessTokenRejectsMalformedToken(t *testing.T) {
	service, err := NewJWTService(testJWTSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTService returned error: %v", err)
	}

	_, err = service.ValidateAccessToken("not-a-valid-jwt")
	if err == nil {
		t.Fatal("expected malformed token to be rejected")
	}
}

func TestNewJWTServiceRejectsInvalidConfiguration(t *testing.T) {
	if _, err := NewJWTService("short", 15*time.Minute); err == nil {
		t.Fatal("expected short secret to be rejected")
	}

	if _, err := NewJWTService(testJWTSecret, 0); err == nil {
		t.Fatal("expected zero token lifetime to be rejected")
	}
}

func TestValidateAccessTokenRejectsUnexpectedSigningAlgorithm(t *testing.T) {
	service, err := NewJWTService(testJWTSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTService returned error: %v", err)
	}

	claims := AccessClaims{
		Role: "STUDENT",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    accessTokenIssuer,
			Subject:   uuid.NewString(),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS384, claims)
	signedToken, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}

	_, err = service.ValidateAccessToken(signedToken)
	if err == nil {
		t.Fatal("expected unexpected signing algorithm to be rejected")
	}
}

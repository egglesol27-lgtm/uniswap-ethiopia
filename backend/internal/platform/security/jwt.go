package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const accessTokenIssuer = "uniswap-ethiopia"

var (
	ErrInvalidToken = errors.New("invalid or expired access token")
	ErrInvalidRole  = errors.New("invalid user role")
)

type AccessClaims struct {
	Role               string `json:"role"`
	MustChangePassword bool   `json:"must_change_password"`
	jwt.RegisteredClaims
}

type JWTService struct {
	secret []byte
	ttl    time.Duration
}

func NewJWTService(secret string, ttl time.Duration) (*JWTService, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT secret must contain at least 32 characters")
	}
	if ttl <= 0 {
		return nil, errors.New("JWT access token lifetime must be positive")
	}
	return &JWTService{secret: []byte(secret), ttl: ttl}, nil
}

func (s *JWTService) GenerateAccessToken(userID, role string) (string, error) {
	return s.GenerateAccessTokenWithPasswordChange(userID, role, false)
}

func (s *JWTService) GenerateAccessTokenWithPasswordChange(
	userID, role string,
	mustChangePassword bool,
) (string, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return "", errors.New("invalid user ID")
	}
	if !isValidRole(role) {
		return "", ErrInvalidRole
	}

	now := time.Now()
	claims := AccessClaims{
		Role:               role,
		MustChangePassword: mustChangePassword,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    accessTokenIssuer,
			Subject:   userID,
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signedToken, nil
}

func (s *JWTService) ValidateAccessToken(tokenString string) (*AccessClaims, error) {
	claims := &AccessClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}
			return s.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(accessTokenIssuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil || token == nil || !token.Valid {
		return nil, ErrInvalidToken
	}
	if claims.Subject == "" || claims.ID == "" || claims.IssuedAt == nil {
		return nil, ErrInvalidToken
	}
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return nil, ErrInvalidToken
	}
	if !isValidRole(claims.Role) {
		return nil, ErrInvalidToken
	}
	if claims.MustChangePassword && claims.Role != "UNIVERSITY_OFFICER" {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func isValidRole(role string) bool {
	switch role {
	case "STUDENT", "UNIVERSITY_OFFICER", "SYSTEM_ADMIN":
		return true
	default:
		return false
	}
}

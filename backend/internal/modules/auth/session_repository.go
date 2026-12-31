package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/uniswap-ethiopia/backend/internal/platform/security"
)

var ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")

func (r *Repository) CreateSession(
	ctx context.Context,
	userID string,
	refreshTTL time.Duration,
) (string, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return "", errors.New("invalid user ID")
	}

	if refreshTTL <= 0 {
		return "", errors.New("refresh token lifetime must be positive")
	}

	rawToken, err := security.GenerateRefreshToken()
	if err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}

	tokenHash, err := security.HashRefreshToken(rawToken)
	if err != nil {
		return "", fmt.Errorf("hash refresh token: %w", err)
	}

	tag, err := r.db.Exec(ctx, `
INSERT INTO auth_sessions (
user_id,
token_hash,
token_family_id,
expires_at
)
SELECT
id,
$2,
$3,
NOW() + ($4 * INTERVAL '1 second')
FROM users
WHERE id = $1
  AND is_active = TRUE
`, userID, tokenHash, uuid.NewString(), refreshTTL.Seconds())
	if err != nil {
		return "", fmt.Errorf("create authentication session: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return "", ErrStudentNotFound
	}

	return rawToken, nil
}

func (r *Repository) RotateRefreshToken(
	ctx context.Context,
	rawToken string,
	refreshTTL time.Duration,
) (AuthUser, string, error) {
	if rawToken == "" || refreshTTL <= 0 {
		return AuthUser{}, "", ErrInvalidRefreshToken
	}

	oldHash, err := security.HashRefreshToken(rawToken)
	if err != nil {
		return AuthUser{}, "", fmt.Errorf("hash refresh token: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return AuthUser{}, "", fmt.Errorf("begin refresh transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var (
		sessionID      string
		familyID       string
		expiresAt      time.Time
		isRevoked      bool
		hasReplacement bool
		user           AuthUser
	)

	err = tx.QueryRow(ctx, `
SELECT
s.id::text,
s.token_family_id::text,
s.expires_at,
(s.revoked_at IS NOT NULL),
(s.replaced_by_session_id IS NOT NULL),
u.id::text,
u.role::text,
u.password_hash,
u.is_active,
u.must_change_password
FROM auth_sessions s
INNER JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
FOR UPDATE OF s
`, oldHash).Scan(
		&sessionID,
		&familyID,
		&expiresAt,
		&isRevoked,
		&hasReplacement,
		&user.ID,
		&user.Role,
		&user.PasswordHash,
		&user.IsActive,
		&user.MustChangePassword,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return AuthUser{}, "", ErrInvalidRefreshToken
	}
	if err != nil {
		return AuthUser{}, "", fmt.Errorf("find refresh session: %w", err)
	}

	if hasReplacement {
		_, err = tx.Exec(ctx, `
UPDATE auth_sessions
SET revoked_at = COALESCE(revoked_at, NOW())
WHERE token_family_id = $1
  AND revoked_at IS NULL
`, familyID)
		if err != nil {
			return AuthUser{}, "", fmt.Errorf("revoke compromised session family: %w", err)
		}

		if err := tx.Commit(ctx); err != nil {
			return AuthUser{}, "", fmt.Errorf("commit session-family revocation: %w", err)
		}

		return AuthUser{}, "", ErrInvalidRefreshToken
	}

	if isRevoked || !expiresAt.After(time.Now()) || !user.IsActive {
		if !user.IsActive {
			_, err = tx.Exec(ctx, `
UPDATE auth_sessions
SET revoked_at = COALESCE(revoked_at, NOW())
WHERE token_family_id = $1
  AND revoked_at IS NULL
`, familyID)
			if err != nil {
				return AuthUser{}, "", fmt.Errorf("revoke invalid user's sessions: %w", err)
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return AuthUser{}, "", fmt.Errorf("commit invalid-session handling: %w", err)
		}

		return AuthUser{}, "", ErrInvalidRefreshToken
	}

	newRawToken, err := security.GenerateRefreshToken()
	if err != nil {
		return AuthUser{}, "", fmt.Errorf("generate replacement refresh token: %w", err)
	}

	newHash, err := security.HashRefreshToken(newRawToken)
	if err != nil {
		return AuthUser{}, "", fmt.Errorf("hash replacement refresh token: %w", err)
	}

	newSessionID := uuid.NewString()

	_, err = tx.Exec(ctx, `
INSERT INTO auth_sessions (
id,
user_id,
token_hash,
token_family_id,
expires_at
)
VALUES ($1, $2, $3, $4, NOW() + ($5 * INTERVAL '1 second'))
`, newSessionID, user.ID, newHash, familyID, refreshTTL.Seconds())
	if err != nil {
		return AuthUser{}, "", fmt.Errorf("create replacement session: %w", err)
	}

	_, err = tx.Exec(ctx, `
UPDATE auth_sessions
SET
revoked_at = NOW(),
last_used_at = NOW(),
replaced_by_session_id = $2
WHERE id = $1
`, sessionID, newSessionID)
	if err != nil {
		return AuthUser{}, "", fmt.Errorf("rotate previous session: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return AuthUser{}, "", fmt.Errorf("commit refresh-token rotation: %w", err)
	}

	return user, newRawToken, nil
}

func (r *Repository) RevokeRefreshToken(
	ctx context.Context,
	rawToken string,
) error {
	if rawToken == "" {
		return nil
	}

	tokenHash, err := security.HashRefreshToken(rawToken)
	if err != nil {
		return fmt.Errorf("hash refresh token: %w", err)
	}

	_, err = r.db.Exec(ctx, `
UPDATE auth_sessions
SET
revoked_at = COALESCE(revoked_at, NOW()),
last_used_at = NOW()
WHERE token_hash = $1
  AND revoked_at IS NULL
`, tokenHash)
	if err != nil {
		return fmt.Errorf("revoke authentication session: %w", err)
	}

	return nil
}

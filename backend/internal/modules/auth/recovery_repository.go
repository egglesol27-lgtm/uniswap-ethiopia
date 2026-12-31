package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRecoveryAccountNotFound       = errors.New("recovery account not found")
	ErrOfficerRecoveryAlreadyPending = errors.New("officer recovery request already pending")
	ErrInvalidPasswordResetToken     = errors.New("invalid or expired password reset token")
	ErrOfficerRecoveryRequestInvalid = errors.New("officer recovery request is not eligible")
)

type RecoveryAccount struct {
	UserID string
	Email  string
	Role   string
}

type OfficerRecoveryRequest struct {
	ID          string
	OfficerID   string
	FullName    string
	Email       string
	RequestedAt time.Time
	Status      string
}

type RecoveryRepository struct {
	db *pgxpool.Pool
}

func NewRecoveryRepository(db *pgxpool.Pool) *RecoveryRepository {
	return &RecoveryRepository{db: db}
}

// FindStudentRecoveryAccount verifies the student ID and email against the same active account.
func (r *RecoveryRepository) FindStudentRecoveryAccount(
	ctx context.Context,
	studentID string,
	email string,
) (RecoveryAccount, error) {
	var account RecoveryAccount

	err := r.db.QueryRow(ctx, `
SELECT u.id::text, u.email, u.role::text
FROM users u
JOIN student_profiles sp ON sp.user_id = u.id
WHERE sp.university_student_id = $1
  AND LOWER(u.email) = LOWER($2)
  AND u.role = 'STUDENT'
  AND u.is_active = TRUE
`, studentID, email).Scan(&account.UserID, &account.Email, &account.Role)

	if errors.Is(err, pgx.ErrNoRows) {
		return RecoveryAccount{}, ErrRecoveryAccountNotFound
	}
	if err != nil {
		return RecoveryAccount{}, fmt.Errorf("find student recovery account: %w", err)
	}

	return account, nil
}

// FindOfficerRecoveryAccount only returns active university officers.
func (r *RecoveryRepository) FindOfficerRecoveryAccount(
	ctx context.Context,
	email string,
) (RecoveryAccount, error) {
	var account RecoveryAccount

	err := r.db.QueryRow(ctx, `
SELECT u.id::text, u.email, u.role::text
FROM users u
JOIN university_officers uo ON uo.user_id = u.id
WHERE LOWER(u.email) = LOWER($1)
  AND u.role = 'UNIVERSITY_OFFICER'
  AND u.is_active = TRUE
`, email).Scan(&account.UserID, &account.Email, &account.Role)

	if errors.Is(err, pgx.ErrNoRows) {
		return RecoveryAccount{}, ErrRecoveryAccountNotFound
	}
	if err != nil {
		return RecoveryAccount{}, fmt.Errorf("find officer recovery account: %w", err)
	}

	return account, nil
}

// CreateOfficerRecoveryRequest creates at most one active request per officer.
func (r *RecoveryRepository) CreateOfficerRecoveryRequest(
	ctx context.Context,
	officerID string,
) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("begin officer recovery request transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var requestID string
	err = tx.QueryRow(ctx, `
INSERT INTO officer_password_recovery_requests (officer_user_id)
SELECT u.id
FROM users u
JOIN university_officers uo ON uo.user_id = u.id
WHERE u.id = $1
  AND u.role = 'UNIVERSITY_OFFICER'
  AND u.is_active = TRUE
ON CONFLICT (officer_user_id)
WHERE status IN ('PENDING', 'SENDING', 'LINK_SENT')
DO NOTHING
RETURNING id::text
`, officerID).Scan(&requestID)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrOfficerRecoveryAlreadyPending
	}
	if err != nil {
		return "", fmt.Errorf("create officer recovery request: %w", err)
	}

	result, err := tx.Exec(ctx, `
INSERT INTO notifications (
recipient_user_id,
type,
title,
message,
is_read,
created_at
)
SELECT
u.id,
'OFFICER_PASSWORD_RECOVERY_REQUESTED',
'Officer password recovery request',
'A university officer has requested password recovery. Review the request in the admin dashboard.',
FALSE,
NOW()
FROM users u
WHERE u.role = 'SYSTEM_ADMIN'
  AND u.is_active = TRUE
`)
	if err != nil {
		return "", fmt.Errorf("notify administrators about officer recovery request: %w", err)
	}
	if result.RowsAffected() == 0 {
		return "", fmt.Errorf("cannot create officer recovery request: no active system administrator is available")
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit officer recovery request: %w", err)
	}

	return requestID, nil
}

// ListPendingOfficerRecoveryRequests returns requests awaiting admin action.// ListPendingOfficerRecoveryRequests returns requests awaiting admin action.
func (r *RecoveryRepository) ListPendingOfficerRecoveryRequests(
	ctx context.Context,
) ([]OfficerRecoveryRequest, error) {
	rows, err := r.db.Query(ctx, `
SELECT
r.id::text,
r.officer_user_id::text,
COALESCE(u.full_name, ''),
u.email,
r.requested_at,
r.status
FROM officer_password_recovery_requests r
JOIN users u ON u.id = r.officer_user_id
WHERE r.status IN ('PENDING', 'SENDING', 'LINK_SENT')
  AND u.role = 'UNIVERSITY_OFFICER'
  AND u.is_active = TRUE
ORDER BY r.requested_at ASC
`)
	if err != nil {
		return nil, fmt.Errorf("list pending officer recovery requests: %w", err)
	}
	defer rows.Close()

	requests := make([]OfficerRecoveryRequest, 0)
	for rows.Next() {
		var request OfficerRecoveryRequest
		if err := rows.Scan(
			&request.ID,
			&request.OfficerID,
			&request.FullName,
			&request.Email,
			&request.RequestedAt,
			&request.Status,
		); err != nil {
			return nil, fmt.Errorf("scan officer recovery request: %w", err)
		}
		requests = append(requests, request)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate officer recovery requests: %w", err)
	}

	return requests, nil
}

// PrepareOfficerReset records admin authorization and creates a hashed reset token.
// The raw token is never stored by this repository.
func (r *RecoveryRepository) PrepareOfficerReset(
	ctx context.Context,
	requestID string,
	adminID string,
	tokenHash string,
	expiresAt time.Time,
) (RecoveryAccount, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return RecoveryAccount{}, fmt.Errorf("begin officer reset authorization: %w", err)
	}
	defer tx.Rollback(ctx)

	var account RecoveryAccount
	var status string

	err = tx.QueryRow(ctx, `
SELECT u.id::text, u.email, u.role::text, r.status
FROM officer_password_recovery_requests r
JOIN users u ON u.id = r.officer_user_id
JOIN university_officers uo ON uo.user_id = u.id
WHERE r.id = $1
  AND r.status IN ('PENDING', 'SENDING', 'LINK_SENT')
  AND u.role = 'UNIVERSITY_OFFICER'
  AND u.is_active = TRUE
FOR UPDATE OF r, u
`, requestID).Scan(&account.UserID, &account.Email, &account.Role, &status)

	if errors.Is(err, pgx.ErrNoRows) {
		return RecoveryAccount{}, ErrOfficerRecoveryRequestInvalid
	}
	if err != nil {
		return RecoveryAccount{}, fmt.Errorf("load officer recovery request: %w", err)
	}

	_, err = tx.Exec(ctx, `
UPDATE password_reset_tokens
SET consumed_at = COALESCE(consumed_at, NOW())
WHERE user_id = $1
  AND consumed_at IS NULL
`, account.UserID)
	if err != nil {
		return RecoveryAccount{}, fmt.Errorf("invalidate previous officer reset tokens: %w", err)
	}

	_, err = tx.Exec(ctx, `
INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
`, account.UserID, tokenHash, expiresAt)
	if err != nil {
		return RecoveryAccount{}, fmt.Errorf("create officer reset token: %w", err)
	}

	tag, err := tx.Exec(ctx, `
UPDATE officer_password_recovery_requests
SET status = 'SENDING',
    authorized_by_admin_user_id = $2,
    authorized_at = NOW(),
    last_link_sent_at = NULL,
    current_token_hash = $3,
    updated_at = NOW()
WHERE id = $1
  AND EXISTS (
      SELECT 1
      FROM users admin
      WHERE admin.id = $2
        AND admin.role = 'SYSTEM_ADMIN'
        AND admin.is_active = TRUE
  )
`, requestID, adminID, tokenHash)
	if err != nil {
		return RecoveryAccount{}, fmt.Errorf("record officer reset authorization: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return RecoveryAccount{}, ErrOfficerRecoveryRequestInvalid
	}

	if err := tx.Commit(ctx); err != nil {
		return RecoveryAccount{}, fmt.Errorf("commit officer reset authorization: %w", err)
	}

	return account, nil
}

// MarkOfficerResetDelivered activates the exact token after SMTP delivery succeeds.
func (r *RecoveryRepository) MarkOfficerResetDelivered(
	ctx context.Context,
	requestID string,
	officerID string,
	tokenHash string,
) error {
	tag, err := r.db.Exec(ctx, `
UPDATE officer_password_recovery_requests
SET status = 'LINK_SENT',
    last_link_sent_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND officer_user_id = $2
  AND status = 'SENDING'
  AND current_token_hash = $3
`, requestID, officerID, tokenHash)
	if err != nil {
		return fmt.Errorf("mark officer reset email delivered: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrOfficerRecoveryRequestInvalid
	}
	return nil
}

// FailOfficerResetDelivery invalidates an undelivered token and makes the request retryable.
func (r *RecoveryRepository) FailOfficerResetDelivery(
	ctx context.Context,
	requestID string,
	officerID string,
	tokenHash string,
) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin failed officer reset delivery recovery: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
UPDATE password_reset_tokens
SET consumed_at = COALESCE(consumed_at, NOW())
WHERE user_id = $1
  AND token_hash = $2
  AND consumed_at IS NULL
`, officerID, tokenHash)
	if err != nil {
		return fmt.Errorf("invalidate undelivered officer reset token: %w", err)
	}

	_, err = tx.Exec(ctx, `
UPDATE officer_password_recovery_requests
SET status = 'PENDING',
    authorized_by_admin_user_id = NULL,
    authorized_at = NULL,
    last_link_sent_at = NULL,
    current_token_hash = NULL,
    updated_at = NOW()
WHERE id = $1
  AND officer_user_id = $2
  AND status = 'SENDING'
  AND current_token_hash = $3
`, requestID, officerID, tokenHash)
	if err != nil {
		return fmt.Errorf("restore officer recovery request: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit failed officer reset delivery recovery: %w", err)
	}
	return nil
}

// CompletePasswordReset consumes the token, updates the password, and revokes sessions atomically.
func (r *RecoveryRepository) CompletePasswordReset(
	ctx context.Context,
	tokenHash string,
	passwordHash string,
) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin password reset transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var userID string
	var role string

	err = tx.QueryRow(ctx, `
SELECT u.id::text, u.role::text
FROM password_reset_tokens t
JOIN users u ON u.id = t.user_id
WHERE t.token_hash = $1
  AND t.consumed_at IS NULL
  AND t.expires_at > NOW()
  AND u.is_active = TRUE
  AND u.role IN ('STUDENT', 'UNIVERSITY_OFFICER')
  AND (
      u.role = 'STUDENT'
      OR EXISTS (
          SELECT 1
          FROM officer_password_recovery_requests r
          WHERE r.officer_user_id = u.id
            AND r.status = 'LINK_SENT'
            AND r.current_token_hash = t.token_hash
      )
  )
FOR UPDATE OF t, u
`, tokenHash).Scan(&userID, &role)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidPasswordResetToken
	}
	if err != nil {
		return fmt.Errorf("validate password reset token: %w", err)
	}

	tag, err := tx.Exec(ctx, `
UPDATE users
SET password_hash = $2,
    must_change_password = FALSE,
    updated_at = NOW()
WHERE id = $1
  AND role IN ('STUDENT', 'UNIVERSITY_OFFICER')
  AND is_active = TRUE
`, userID, passwordHash)
	if err != nil {
		return fmt.Errorf("update account password: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrInvalidPasswordResetToken
	}

	_, err = tx.Exec(ctx, `
UPDATE auth_sessions
SET revoked_at = COALESCE(revoked_at, NOW()),
    last_used_at = NOW()
WHERE user_id = $1
  AND revoked_at IS NULL
`, userID)
	if err != nil {
		return fmt.Errorf("revoke account sessions: %w", err)
	}

	tag, err = tx.Exec(ctx, `
UPDATE password_reset_tokens
SET consumed_at = NOW()
WHERE token_hash = $1
  AND consumed_at IS NULL
`, tokenHash)
	if err != nil {
		return fmt.Errorf("consume password reset token: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrInvalidPasswordResetToken
	}

	if role == "UNIVERSITY_OFFICER" {
		tag, err = tx.Exec(ctx, `
UPDATE officer_password_recovery_requests
SET status = 'COMPLETED',
    completed_at = NOW(),
    updated_at = NOW()
WHERE officer_user_id = $1
  AND status = 'LINK_SENT'
  AND current_token_hash = $2
`, userID, tokenHash)
		if err != nil {
			return fmt.Errorf("complete officer recovery request: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return ErrInvalidPasswordResetToken
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit password reset transaction: %w", err)
	}
	return nil
}

// CreateStudentResetToken replaces any previous unused token and stores only its hash.
func (r *RecoveryRepository) CreateStudentResetToken(
	ctx context.Context,
	studentID string,
	tokenHash string,
	expiresAt time.Time,
) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin student reset token transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var lockedStudentID string
	err = tx.QueryRow(ctx, `
SELECT u.id::text
FROM users u
JOIN student_profiles sp ON sp.user_id = u.id
WHERE u.id = $1
  AND u.role = 'STUDENT'
  AND u.is_active = TRUE
FOR UPDATE OF u
`, studentID).Scan(&lockedStudentID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRecoveryAccountNotFound
	}
	if err != nil {
		return fmt.Errorf("lock student account for password reset: %w", err)
	}

	_, err = tx.Exec(ctx, `
UPDATE password_reset_tokens
SET consumed_at = COALESCE(consumed_at, NOW())
WHERE user_id = $1
  AND consumed_at IS NULL
`, studentID)
	if err != nil {
		return fmt.Errorf("invalidate previous student reset tokens: %w", err)
	}

	_, err = tx.Exec(ctx, `
INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
`, studentID, tokenHash, expiresAt)
	if err != nil {
		return fmt.Errorf("create student reset token: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit student reset token transaction: %w", err)
	}
	return nil
}

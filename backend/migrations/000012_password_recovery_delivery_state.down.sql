UPDATE password_reset_tokens t
SET consumed_at = COALESCE(t.consumed_at, NOW())
FROM officer_password_recovery_requests r
WHERE r.status = 'SENDING'
  AND r.current_token_hash = t.token_hash
  AND t.consumed_at IS NULL;

UPDATE officer_password_recovery_requests
SET status = 'PENDING',
    authorized_by_admin_user_id = NULL,
    authorized_at = NULL,
    last_link_sent_at = NULL,
    completed_at = NULL,
    current_token_hash = NULL,
    updated_at = NOW()
WHERE status = 'SENDING';

DROP INDEX idx_officer_password_recovery_active;

ALTER TABLE officer_password_recovery_requests
    DROP CONSTRAINT officer_password_recovery_state;

ALTER TABLE officer_password_recovery_requests
    DROP CONSTRAINT officer_password_recovery_token_hash_format;

ALTER TABLE officer_password_recovery_requests
    DROP COLUMN current_token_hash;

ALTER TABLE officer_password_recovery_requests
    ADD CONSTRAINT officer_password_recovery_state
    CHECK (
        (status = 'PENDING'
            AND authorized_by_admin_user_id IS NULL
            AND authorized_at IS NULL
            AND last_link_sent_at IS NULL
            AND completed_at IS NULL)
        OR
        (status = 'LINK_SENT'
            AND authorized_by_admin_user_id IS NOT NULL
            AND authorized_at IS NOT NULL
            AND last_link_sent_at IS NOT NULL
            AND completed_at IS NULL)
        OR
        (status = 'COMPLETED'
            AND authorized_by_admin_user_id IS NOT NULL
            AND authorized_at IS NOT NULL
            AND last_link_sent_at IS NOT NULL
            AND completed_at IS NOT NULL)
    );

CREATE UNIQUE INDEX idx_officer_password_recovery_active
    ON officer_password_recovery_requests (officer_user_id)
    WHERE status IN ('PENDING', 'LINK_SENT');
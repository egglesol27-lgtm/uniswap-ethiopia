ALTER TABLE officer_password_recovery_requests
    ADD COLUMN current_token_hash CHAR(64);

ALTER TABLE officer_password_recovery_requests
    DROP CONSTRAINT officer_password_recovery_state;

DROP INDEX idx_officer_password_recovery_active;

UPDATE officer_password_recovery_requests r
SET current_token_hash = (
    SELECT t.token_hash
    FROM password_reset_tokens t
    WHERE t.user_id = r.officer_user_id
      AND t.consumed_at IS NULL
      AND t.expires_at > NOW()
    ORDER BY t.created_at DESC
    LIMIT 1
)
WHERE r.status = 'LINK_SENT';

UPDATE officer_password_recovery_requests
SET status = 'PENDING',
    authorized_by_admin_user_id = NULL,
    authorized_at = NULL,
    last_link_sent_at = NULL,
    updated_at = NOW()
WHERE status = 'LINK_SENT'
  AND current_token_hash IS NULL;

ALTER TABLE officer_password_recovery_requests
    ADD CONSTRAINT officer_password_recovery_token_hash_format
    CHECK (
        current_token_hash IS NULL
        OR current_token_hash ~ '^[0-9a-f]{64}$'
    );

ALTER TABLE officer_password_recovery_requests
    ADD CONSTRAINT officer_password_recovery_state
    CHECK (
        (status = 'PENDING'
            AND authorized_by_admin_user_id IS NULL
            AND authorized_at IS NULL
            AND last_link_sent_at IS NULL
            AND completed_at IS NULL
            AND current_token_hash IS NULL)
        OR
        (status = 'SENDING'
            AND authorized_by_admin_user_id IS NOT NULL
            AND authorized_at IS NOT NULL
            AND last_link_sent_at IS NULL
            AND completed_at IS NULL
            AND current_token_hash IS NOT NULL)
        OR
        (status = 'LINK_SENT'
            AND authorized_by_admin_user_id IS NOT NULL
            AND authorized_at IS NOT NULL
            AND last_link_sent_at IS NOT NULL
            AND completed_at IS NULL
            AND current_token_hash IS NOT NULL)
        OR
        (status = 'COMPLETED'
            AND authorized_by_admin_user_id IS NOT NULL
            AND authorized_at IS NOT NULL
            AND last_link_sent_at IS NOT NULL
            AND completed_at IS NOT NULL)
    );

CREATE UNIQUE INDEX idx_officer_password_recovery_active
    ON officer_password_recovery_requests (officer_user_id)
    WHERE status IN ('PENDING', 'SENDING', 'LINK_SENT');
CREATE TABLE password_reset_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT password_reset_tokens_hash_format
        CHECK (token_hash ~ '^[0-9a-f]{64}$'),
    CONSTRAINT password_reset_tokens_expiry
        CHECK (expires_at > created_at)
);

CREATE INDEX idx_password_reset_tokens_user_created
    ON password_reset_tokens (user_id, created_at DESC);

CREATE INDEX idx_password_reset_tokens_active_expiry
    ON password_reset_tokens (expires_at)
    WHERE consumed_at IS NULL;

CREATE TABLE officer_password_recovery_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    officer_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'PENDING',
    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    authorized_by_admin_user_id UUID REFERENCES users(id) ON DELETE RESTRICT,
    authorized_at TIMESTAMPTZ,
    last_link_sent_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    CONSTRAINT officer_password_recovery_state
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
        )
);

CREATE UNIQUE INDEX idx_officer_password_recovery_active
    ON officer_password_recovery_requests (officer_user_id)
    WHERE status IN ('PENDING', 'LINK_SENT');

CREATE INDEX idx_officer_password_recovery_status_requested
    ON officer_password_recovery_requests (status, requested_at DESC);

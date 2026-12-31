CREATE TABLE auth_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    token_hash CHAR(64) NOT NULL UNIQUE
        CHECK (token_hash ~ '^[a-f0-9]{64}$'),

    token_family_id UUID NOT NULL,

    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,

    replaced_by_session_id UUID REFERENCES auth_sessions(id),

    CONSTRAINT ck_auth_session_expiry
        CHECK (expires_at > created_at),

    CONSTRAINT ck_auth_session_replacement
        CHECK (
            replaced_by_session_id IS NULL
            OR revoked_at IS NOT NULL
        )
);

CREATE INDEX idx_auth_sessions_user_id
    ON auth_sessions(user_id);

CREATE INDEX idx_auth_sessions_family_id
    ON auth_sessions(token_family_id);

CREATE INDEX idx_auth_sessions_expires_at
    ON auth_sessions(expires_at);

CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id UUID NOT NULL REFERENCES exchange_agreements(id) ON DELETE CASCADE,
    sender_user_id UUID NOT NULL REFERENCES student_profiles(user_id) ON DELETE CASCADE,
    body TEXT NOT NULL CHECK (char_length(btrim(body)) BETWEEN 1 AND 4000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    read_at TIMESTAMPTZ
);

CREATE INDEX idx_messages_agreement_created
    ON messages(agreement_id, created_at ASC);

CREATE INDEX idx_messages_unread
    ON messages(agreement_id, created_at ASC)
    WHERE read_at IS NULL;

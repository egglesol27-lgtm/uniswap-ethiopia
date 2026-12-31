CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    agreement_id UUID REFERENCES exchange_agreements(id) ON DELETE SET NULL,
    type TEXT NOT NULL CHECK (
        type IN (
            'INVITATION_RECEIVED',
            'INVITATION_ACCEPTED',
            'INVITATION_DECLINED',
            'UNIVERSITY_APPROVED',
            'UNIVERSITY_REJECTED',
            'EXCHANGE_APPROVED',
            'EXCHANGE_REJECTED'
        )
    ),
    title TEXT NOT NULL,
    message TEXT NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notifications_recipient_created
    ON notifications(recipient_user_id, created_at DESC);

CREATE INDEX idx_notifications_recipient_unread
    ON notifications(recipient_user_id, created_at DESC)
    WHERE is_read = FALSE;

ALTER TYPE exchange_agreement_status ADD VALUE IF NOT EXISTS 'APPROVED';

ALTER TABLE exchange_agreements
DROP CONSTRAINT ck_agreement_status_consistency;

ALTER TABLE exchange_agreements
ADD CONSTRAINT ck_agreement_status_consistency CHECK (
    (status = 'PENDING_STUDENT' AND partner_decision = 'PENDING')
    OR (status = 'PENDING_UNIVERSITY' AND partner_decision = 'ACCEPTED')
    OR (status = 'APPROVED' AND partner_decision = 'ACCEPTED')
    OR (status = 'REJECTED' AND partner_decision IN ('DECLINED','ACCEPTED'))
);

ALTER TABLE university_officers
ADD CONSTRAINT uq_university_officers_user_university UNIQUE (user_id, university_id);

CREATE TYPE university_agreement_decision AS ENUM ('APPROVED','REJECTED');

CREATE TABLE university_agreement_decisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agreement_id UUID NOT NULL REFERENCES exchange_agreements(id) ON DELETE RESTRICT,
    university_id UUID NOT NULL REFERENCES universities(id) ON DELETE RESTRICT,
    decision university_agreement_decision NOT NULL,
    reason VARCHAR(1000),
    decided_by_user_id UUID NOT NULL,
    decided_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_university_agreement_decision UNIQUE (agreement_id, university_id),
    CONSTRAINT fk_university_decision_officer
        FOREIGN KEY (decided_by_user_id, university_id)
        REFERENCES university_officers(user_id, university_id) ON DELETE RESTRICT,
    CONSTRAINT ck_university_rejection_reason
        CHECK (decision <> 'REJECTED' OR length(trim(reason)) >= 10)
);

CREATE INDEX idx_university_decisions_university
ON university_agreement_decisions(university_id, decided_at DESC);

CREATE FUNCTION prevent_university_decision_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'University decisions are immutable';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_university_decisions_immutable
BEFORE UPDATE OR DELETE ON university_agreement_decisions
FOR EACH ROW EXECUTE FUNCTION prevent_university_decision_mutation();
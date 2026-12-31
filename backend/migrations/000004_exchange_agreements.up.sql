CREATE TYPE student_agreement_decision AS ENUM ('PENDING','ACCEPTED','DECLINED');
CREATE TYPE exchange_agreement_status AS ENUM ('PENDING_STUDENT','PENDING_UNIVERSITY','REJECTED');
CREATE TABLE exchange_agreements (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 initiator_student_id UUID NOT NULL REFERENCES student_profiles(user_id),
 partner_student_id UUID NOT NULL REFERENCES student_profiles(user_id),
 initiator_decision student_agreement_decision NOT NULL DEFAULT 'ACCEPTED',
 partner_decision student_agreement_decision NOT NULL DEFAULT 'PENDING',
 status exchange_agreement_status NOT NULL DEFAULT 'PENDING_STUDENT',
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 CONSTRAINT ck_agreement_two_distinct_students CHECK (initiator_student_id <> partner_student_id),
 CONSTRAINT ck_agreement_initiator_accepted CHECK (initiator_decision = 'ACCEPTED'),
 CONSTRAINT ck_agreement_status_consistency CHECK (
  (status = 'PENDING_STUDENT' AND partner_decision = 'PENDING') OR
  (status = 'PENDING_UNIVERSITY' AND partner_decision = 'ACCEPTED') OR
  (status = 'REJECTED' AND partner_decision = 'DECLINED')
 )
);
CREATE UNIQUE INDEX uq_exchange_agreement_pair ON exchange_agreements
 (LEAST(initiator_student_id,partner_student_id),GREATEST(initiator_student_id,partner_student_id));
CREATE INDEX idx_exchange_agreements_initiator ON exchange_agreements(initiator_student_id,created_at DESC);
CREATE INDEX idx_exchange_agreements_partner ON exchange_agreements(partner_student_id,created_at DESC);
CREATE TABLE exchange_agreement_decision_history (
 id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 agreement_id UUID NOT NULL REFERENCES exchange_agreements(id) ON DELETE RESTRICT,
 student_id UUID NOT NULL REFERENCES student_profiles(user_id),
 decision student_agreement_decision NOT NULL CHECK (decision IN ('ACCEPTED','DECLINED')),
 reason VARCHAR(1000),
 decided_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO exchange_agreement_decision_history(agreement_id,student_id,decision)
 SELECT id,initiator_student_id,'ACCEPTED' FROM exchange_agreements;

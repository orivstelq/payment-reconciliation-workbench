ALTER TABLE rule ADD COLUMN exact_only boolean NOT NULL DEFAULT false;
ALTER TABLE proposal DROP CONSTRAINT proposal_kind_check;
ALTER TABLE proposal ADD CHECK (kind IN ('journal','journal_reversal','manual_match','match_reversal','reopen','bank_reference'));

-- Each policy version narrows the existing independent approver role.
CREATE TABLE approval_policy (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 kind text NOT NULL CHECK (kind IN ('journal','journal_reversal','manual_match','match_reversal','reopen','bank_reference')),
 checker bigint REFERENCES app_user,
 audit_seq bigint UNIQUE NOT NULL REFERENCES audit_event
);
CREATE TRIGGER immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON approval_policy
 FOR EACH STATEMENT EXECUTE FUNCTION refuse_change();

CREATE FUNCTION enforce_policy() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE required bigint;
BEGIN
 SELECT pol.checker INTO required FROM proposal p JOIN approval_policy pol ON pol.kind=p.kind
 WHERE p.id=NEW.proposal_id ORDER BY pol.id DESC LIMIT 1;
 IF required IS NOT NULL AND NEW.checker<>required THEN
  RAISE EXCEPTION 'wrong policy approver' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END
$$;
CREATE TRIGGER enforce_policy BEFORE INSERT ON approval FOR EACH ROW EXECUTE FUNCTION enforce_policy();

-- Both source rows and the checked decision remain append-only.
CREATE VIEW reference_correction AS
 SELECT p.id proposal_id,a.audit_seq,(p.details->>'OriginalID')::bigint evidence_id,
  x.evidence_id replacement_id,b.reference
 FROM proposal p JOIN approval a ON a.proposal_id=p.id AND a.approved
 JOIN exception x ON x.id=p.exception_id JOIN evidence b ON b.id=x.evidence_id
 WHERE p.kind='bank_reference';

CREATE VIEW bank_revision AS
 SELECT x.id exception_id,e.id original_id,b.id replacement_id,e.reference original_reference,
 b.reference new_reference,e.effective,e.account_id,e.currency,e.net::text units
 FROM exception x JOIN evidence b ON b.id=x.evidence_id
 JOIN evidence e ON e.account_id=b.account_id AND e.source_namespace=b.source_namespace AND e.source_id=b.source_id
 WHERE x.kind='conflicting_source_record' AND b.quarantined AND NOT e.quarantined AND b.source_id<>''
 AND b.body->>'Format'='bank_csv' AND e.category IN ('bank_credit','bank_debit')
 AND b.import_id<>e.import_id AND b.reference<>'' AND b.reference<>e.reference
 AND (b.body - ARRAY['Reference','Row','Quarantined'])=(e.body - ARRAY['Reference','Row','Quarantined']);

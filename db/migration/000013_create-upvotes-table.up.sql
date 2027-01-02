BEGIN;

CREATE TABLE upvotes (
  citizen_id UUID NOT NULL REFERENCES citizens(account_id) ON DELETE CASCADE,
  report_id VARCHAR(13) NOT NULL REFERENCES reports(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (citizen_id, report_id)
);

CREATE INDEX upvotes_citizen_id_idx ON upvotes (citizen_id);
CREATE INDEX upvotes_report_id_idx ON upvotes (report_id);

COMMIT;
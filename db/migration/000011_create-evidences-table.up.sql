BEGIN;

CREATE TABLE evidences (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  filename VARCHAR(100) NOT NULL,
  description VARCHAR(200) NOT NULL,
  mime_type VARCHAR(50) NOT NULL,
  size BIGINT NOT NULL CHECK (size > 0),
  report_id VARCHAR(13) NOT NULL REFERENCES reports(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER evidences_updated_at
BEFORE UPDATE ON evidences
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE INDEX evidences_report_id_idx ON evidences (report_id);

COMMIT;
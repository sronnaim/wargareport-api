BEGIN;

CREATE TYPE event_type 
AS ENUM ('statement', 'status_change', 'dispatch', 'assignment');

CREATE TABLE events_logs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  report_id VARCHAR(13) NOT NULL REFERENCES reports (id) ON DELETE CASCADE,
  actor_id UUID NOT NULL REFERENCES accounts (id),
  title VARCHAR(200) NOT NULL,
  type event_type NOT NULL,
  status_id SMALLINT NOT NULL REFERENCES statuses (id),
  is_public BOOLEAN NOT NULL DEFAULT TRUE,
  details JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX events_logs_report_created_idx ON events_logs (report_id, created_at DESC);

COMMIT;
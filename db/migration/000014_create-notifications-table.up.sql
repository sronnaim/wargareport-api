BEGIN;

CREATE TYPE notif_type AS ENUM ('status', 'reply');

CREATE TABLE notifications (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  citizen_id UUID NOT NULL REFERENCES citizens (account_id) ON DELETE CASCADE,
  type notif_type NOT NULL,
  report_id VARCHAR(13) NOT NULL REFERENCES reports (id) ON DELETE CASCADE,
  report_status_id SMALLINT NOT NULL REFERENCES statuses (id),
  title VARCHAR(100) NOT NULL,
  details JSONB,
  read_at TIMESTAMPTZ DEFAULT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX notifications_citizen_created_idx ON notifications (citizen_id, created_at DESC);

COMMIT;
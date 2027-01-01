BEGIN;

CREATE TYPE officer_level AS ENUM ('officer', 'lead');
CREATE SEQUENCE officers_badge_id_seq;

CREATE TABLE officers (
  account_id UUID PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
  full_name VARCHAR(200) NOT NULL,
  agency_id UUID NOT NULL REFERENCES agencies (id),
  phone VARCHAR(16) NOT NULL,
  level officer_level NOT NULL DEFAULT 'officer',
  badge_id VARCHAR(15) NOT NULL UNIQUE
    DEFAULT 'WR-OFF-' || nextval('officers_badge_id_seq')::TEXT,
  deactivated_at TIMESTAMPTZ
);

ALTER SEQUENCE officers_badge_id_seq OWNED BY officers.badge_id;

COMMIT;
BEGIN;

CREATE TABLE citizens (
  account_id UUID PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
  full_name VARCHAR(200) NOT NULL,
  phone VARCHAR(16) NOT NULL UNIQUE,
  avatar TEXT,
  nik CHAR(16) UNIQUE,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW() 
);

CREATE TRIGGER citizens_updated_at
BEFORE UPDATE ON citizens
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TABLE notif_preferences (
  citizen_id UUID PRIMARY KEY REFERENCES citizens(account_id) ON DELETE CASCADE,
  status_updates BOOLEAN NOT NULL DEFAULT FALSE,
  urgent_alerts BOOLEAN NOT NULL DEFAULT FALSE,
  weekly_digest BOOLEAN NOT NULL DEFAULT FALSE
);

COMMIT;
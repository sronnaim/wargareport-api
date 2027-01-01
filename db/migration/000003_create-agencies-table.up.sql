BEGIN;

CREATE TABLE agencies (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(200) NOT NULL,
  jurisdiction VARCHAR(255) NOT NULL,
  phone VARCHAR(16) NOT NULL,
  email VARCHAR(150) NOT NULL,
  address VARCHAR(255) NOT NULL,
  avg_response_day NUMERIC(3, 1) NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX agencies_name_lower_key ON agencies(LOWER(name));

CREATE TRIGGER agencies_update_at
BEFORE UPDATE ON agencies 
FOR EACH ROW 
EXECUTE FUNCTION set_updated_at();
COMMIT;
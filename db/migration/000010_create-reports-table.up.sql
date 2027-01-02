BEGIN;
CREATE TABLE reports_counters (
  year SMALLINT PRIMARY KEY,
  last INT NOT NULL
);

CREATE FUNCTION next_report_id() RETURNS TEXT
LANGUAGE plpgsql AS
$$
DECLARE
  y SMALLINT := EXTRACT(year FROM NOW() AT TIME ZONE 'Asia/Jakarta');
  n INT;
BEGIN
  INSERT INTO reports_counters AS exs (year, last) 
  VALUES (y, 1)
  ON CONFLICT (year)
  DO UPDATE SET
    last = exs.last + 1
  RETURNING last INTO n;

  IF n > 99999 THEN
    RAISE EXCEPTION 'report counter exhausted for year %', y;
  END IF;

  RETURN 'WR-' || y::TEXT || '-' || LPAD(n::TEXT, 5, '0');
END;
$$;


CREATE TYPE report_priority AS ENUM ('low', 'normal', 'high');

CREATE TABLE reports (
  id VARCHAR(13) PRIMARY KEY DEFAULT next_report_id(),
  title VARCHAR(100) NOT NULL,
  details VARCHAR(100) NOT NULL,
  is_anon BOOLEAN NOT NULL DEFAULT FALSE,
  district_id UUID NOT NULL REFERENCES districts (id),
  category_id SMALLINT NOT NULL REFERENCES categories (id),
  address VARCHAR(255) NOT NULL,
  long NUMERIC(9, 6) NOT NULL CHECK(long BETWEEN -180 AND 180),
  lat NUMERIC(9, 6) NOT NULL CHECK(lat BETWEEN -90 AND 90),
  full_name VARCHAR(200) NOT NULL,
  email VARCHAR(100) NOT NULL,
  phone VARCHAR(16),
  status_id SMALLINT NOT NULL REFERENCES statuses(id) DEFAULT 1,
  email_alert BOOLEAN NOT NULL,
  sms_alert BOOLEAN NOT NULL CHECK(NOT sms_alert OR phone IS NOT NULL),
  citizen_id UUID NOT NULL REFERENCES citizens(account_id),
  officer_id UUID REFERENCES officers (account_id),
  agency_id UUID REFERENCES agencies (id),
  priority report_priority NOT NULL DEFAULT 'normal',
  due_at TIMESTAMPTZ DEFAULT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX reports_citizen_created_idx ON reports (citizen_id, created_at DESC);
CREATE INDEX reports_agency_created_idx ON reports (agency_id, created_at DESC);
CREATE INDEX reports_officer_created_idx ON reports (officer_id, created_at DESC);
CREATE INDEX reports_created_at_idx ON reports (created_at DESC);
CREATE INDEX reports_status_created_idx ON reports (status_id, created_at DESC);

CREATE TRIGGER reports_updated_at
BEFORE UPDATE ON reports
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
COMMIT;
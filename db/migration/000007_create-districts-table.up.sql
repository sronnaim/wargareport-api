BEGIN;

CREATE TABLE districts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(200) NOT NULL,
  regency_id UUID NOT NULL REFERENCES regencies(id),
  long NUMERIC(9,6) NOT NULL,
  lat NUMERIC(9,6) NOT NULL
);

CREATE UNIQUE INDEX districts_regency_name_key
ON districts (regency_id, LOWER(name));
COMMIT;
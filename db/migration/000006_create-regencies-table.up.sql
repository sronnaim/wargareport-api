BEGIN;

CREATE TABLE regencies (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(200) NOT NULL
);

CREATE UNIQUE INDEX regencies_name_lower_key
ON regencies(LOWER(name));

COMMIT;
BEGIN;

CREATE TYPE pipeline_stage AS ENUM ('submitted', 'verified', 'dispatched', 'fixed');

CREATE TABLE statuses (
  id SMALLSERIAL PRIMARY KEY,
  label VARCHAR(20) NOT NULL UNIQUE,
  description VARCHAR(200) NOT NULL,
  stage pipeline_stage NOT NULL
);

COMMIT;
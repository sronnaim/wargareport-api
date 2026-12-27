CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX ON agencies USING gin (name gin_trgm_ops);
CREATE INDEX ON agencies USING gin (jurisdiction gin_trgm_ops);

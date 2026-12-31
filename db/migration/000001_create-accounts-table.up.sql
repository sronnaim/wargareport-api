BEGIN;

CREATE TYPE account_roles AS ENUM ('citizen', 'admin', 'officer');

CREATE TABLE accounts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email VARCHAR(100) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  role account_roles NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

COMMIT;
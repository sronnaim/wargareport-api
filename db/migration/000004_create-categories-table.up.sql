BEGIN;

CREATE TYPE category_icon AS ENUM ('general', 'water', 'light', 'trash', 'tree', 'sound', 'building');

CREATE TABLE categories (
  id SMALLSERIAL PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  label VARCHAR(150) NOT NULL,
  description VARCHAR(200) NOT NULL,
  sla_hours SMALLINT NOT NULL DEFAULT 24 CHECK (sla_hours > 0),
  default_agency_id UUID REFERENCES agencies (id),
  icon category_icon NOT NULL DEFAULT 'general',
  deactivated_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX categories_name_lower_key 
ON categories(LOWER(name));

CREATE UNIQUE INDEX categories_label_lower_key 
ON categories(LOWER(label));

CREATE TRIGGER categories_updated_at 
BEFORE UPDATE ON categories
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

COMMIT;
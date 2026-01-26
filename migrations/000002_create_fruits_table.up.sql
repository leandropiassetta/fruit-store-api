CREATE TABLE IF NOT EXISTS fruits (
  id uuid PRIMARY KEY,
  name text NOT NULL,
  price numeric(10,2) NOT NULL CHECK (price >= 0),
  quantity_in_stock int NOT NULL CHECK (quantity_in_stock >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS fruits_name_idx ON fruits (name);

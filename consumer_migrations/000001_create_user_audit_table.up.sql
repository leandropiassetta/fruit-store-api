CREATE TABLE IF NOT EXISTS user_audit (
  id         uuid PRIMARY KEY,
  username   text NOT NULL,
  role       text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS user_audit_id_uq ON user_audit(id);

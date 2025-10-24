CREATE TYPE task_status AS ENUM ('pending','completed','in_progress');

CREATE TABLE tasks (
  id              BIGSERIAL PRIMARY KEY,
  title           TEXT NOT NULL,
  user_id       BIGINT NOT NULL REFERENCES users(id),
  description     TEXT,
  status          task_status NOT NULL DEFAULT 'pending',
  priority        SMALLINT DEFAULT 0,
  deadline        TIMESTAMPTZ,           -- optional
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  completed_at    TIMESTAMPTZ,
  deleted_at      TIMESTAMPTZ
);
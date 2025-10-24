CREATE TABLE subtasks (
  id             BIGSERIAL PRIMARY KEY,
  task_id        BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  title          TEXT NOT NULL,
  is_completed   BOOLEAN NOT NULL DEFAULT FALSE,
  due_date       TIMESTAMPTZ,
  position       INTEGER DEFAULT 0,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  completed_at   TIMESTAMPTZ,
  deleted_at     TIMESTAMPTZ
);

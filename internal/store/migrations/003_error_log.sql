-- Persistent error log: every failed generation, chat or 500, with the raw model output when there is one.
CREATE TABLE IF NOT EXISTS error_log (
  id         BIGSERIAL PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  source     TEXT NOT NULL,             -- lesson_generation, course_generation, course_extend, practice, grade, chat, http, panic
  ref        TEXT NOT NULL DEFAULT '',  -- what it was about, e.g. "lesson 4: How to Read Mathematics"
  provider   TEXT NOT NULL DEFAULT '',
  model      TEXT NOT NULL DEFAULT '',
  message    TEXT NOT NULL,
  detail     TEXT NOT NULL DEFAULT ''   -- raw model output / stack trace
);
CREATE INDEX IF NOT EXISTS error_log_created_idx ON error_log (created_at DESC);

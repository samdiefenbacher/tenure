-- Sam's notes, attached to a section of a lesson (optionally quoting a passage).
CREATE TABLE IF NOT EXISTS notes (
  id         BIGSERIAL PRIMARY KEY,
  lesson_id  BIGINT NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
  anchor     TEXT NOT NULL DEFAULT '',  -- section within the lesson, e.g. "b3s1" ('' = the lesson as a whole)
  heading    TEXT NOT NULL DEFAULT '',  -- that section's heading when the note was taken
  quote      TEXT NOT NULL DEFAULT '',
  body       TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS notes_lesson_idx ON notes (lesson_id, id);

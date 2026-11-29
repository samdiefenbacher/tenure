-- "Ask about this" threads live under a specific section of a lesson.
ALTER TABLE chat_threads ADD COLUMN IF NOT EXISTS anchor  TEXT NOT NULL DEFAULT '';  -- which section, e.g. "b3s1"
ALTER TABLE chat_threads ADD COLUMN IF NOT EXISTS section TEXT NOT NULL DEFAULT '';  -- that section's text, for the tutor
CREATE INDEX IF NOT EXISTS chat_threads_lesson_anchor_idx ON chat_threads (lesson_id, anchor) WHERE anchor <> '';

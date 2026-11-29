-- Where Sam is in each lesson: furthest point read (0-100) and the spot to resume from.
ALTER TABLE lesson_progress ADD COLUMN IF NOT EXISTS read_pct REAL NOT NULL DEFAULT 0;
ALTER TABLE lesson_progress ADD COLUMN IF NOT EXISTS resume JSONB;

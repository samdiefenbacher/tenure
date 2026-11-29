-- Bookmarked spots inside a lesson, anchored to a content block like the reading position.
CREATE TABLE IF NOT EXISTS bookmarks (
  id         BIGSERIAL PRIMARY KEY,
  lesson_id  BIGINT NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
  block      INT NOT NULL DEFAULT 0,
  "offset"   REAL NOT NULL DEFAULT 0,
  label      TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS bookmarks_lesson_idx ON bookmarks (lesson_id, block, "offset");

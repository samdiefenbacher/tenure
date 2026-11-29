-- Compact record of what each written lesson actually taught; later lessons and exams are written from these.
ALTER TABLE lessons ADD COLUMN IF NOT EXISTS digest TEXT NOT NULL DEFAULT '';

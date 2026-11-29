-- The project was renamed from "Sam's LMS" to Tenure; rename the seeded orientation course to match.
UPDATE courses SET title = 'Orientation: How Tenure Works' WHERE title = 'Orientation: How Sam''s LMS Works';

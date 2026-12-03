// Package store owns the Postgres schema and every query the app runs.
package store

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

var ErrNotFound = errors.New("not found")

type Store struct{ db *pgxpool.Pool }

func Open(ctx context.Context, url string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	cfg.MaxConns = 10
	var pool *pgxpool.Pool
	// Railway's Postgres can take a few seconds to accept connections on first boot.
	for i := 0; i < 20; i++ {
		pool, err = pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			if err = pool.Ping(ctx); err == nil {
				break
			}
			pool.Close()
		}
		time.Sleep(time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	s := &Store{db: pool}
	if err := s.migrate(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() { s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	names, err := fs.Glob(migrationFS, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		var exists bool
		if err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name=$1)`, name).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sql, _ := migrationFS.ReadFile(name)
		tx, err := s.db.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("migration %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(name) VALUES ($1)`, name); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// ---------- types ----------

type Course struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Subject     string    `json:"subject"`
	Level       string    `json:"level"`
	Emoji       string    `json:"emoji"`
	Hue         int       `json:"hue"`
	Prompt      string    `json:"prompt"`
	Provider    string    `json:"provider"`
	Status      string    `json:"status"`
	Error       string    `json:"error"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	// Aggregates, filled by ListCourses / GetCourse.
	LessonCount    int          `json:"lessonCount"`
	CompletedCount int          `json:"completedCount"`
	AvgScore       *float64     `json:"avgScore"`
	Modules        []Module     `json:"modules,omitempty"`
	Grade          *CourseGrade `json:"grade,omitempty"`
}

type Module struct {
	ID       int64    `json:"id"`
	CourseID int64    `json:"courseId"`
	Position int      `json:"position"`
	Title    string   `json:"title"`
	Summary  string   `json:"summary"`
	Lessons  []Lesson `json:"lessons"`
}

type Lesson struct {
	ID        int64           `json:"id"`
	ModuleID  int64           `json:"moduleId"`
	CourseID  int64           `json:"courseId"`
	Position  int             `json:"position"`
	Title     string          `json:"title"`
	Kind      string          `json:"kind"`
	Summary   string          `json:"summary"`
	Minutes   int             `json:"minutes"`
	Content   json.RawMessage `json:"content,omitempty"`
	GenStatus string          `json:"genStatus"`
	GenError  string          `json:"genError"`
	Progress  string          `json:"progress"` // "", in_progress, completed
	BestScore *float64        `json:"bestScore"`
	ReadPct   float64         `json:"readPct"`             // furthest point read, 0-100
	Resume    json.RawMessage `json:"resume,omitempty"`    // {block, offset, pct}: where to pick up again
	Verifying bool            `json:"verifying,omitempty"` // its questions are being double-checked right now
}

// OutlineModule / OutlineLesson describe a course skeleton to insert.
type OutlineModule struct {
	Title   string          `json:"title"`
	Summary string          `json:"summary"`
	Lessons []OutlineLesson `json:"lessons"`
}

type OutlineLesson struct {
	Title   string          `json:"title"`
	Kind    string          `json:"kind"`
	Summary string          `json:"summary"`
	Minutes int             `json:"minutes"`
	Content json.RawMessage `json:"content,omitempty"`
}

// ---------- courses ----------

const courseCols = `c.id, c.title, c.description, c.subject, c.level, c.emoji, c.hue, c.prompt, c.provider, c.status, c.error, c.created_at, c.updated_at,
	(SELECT count(*) FROM lessons l WHERE l.course_id=c.id),
	(SELECT count(*) FROM lessons l JOIN lesson_progress p ON p.lesson_id=l.id WHERE l.course_id=c.id AND p.status='completed'),
	(SELECT avg(p.best_score) FROM lessons l JOIN lesson_progress p ON p.lesson_id=l.id WHERE l.course_id=c.id AND l.kind IN ('quiz','exam') AND p.best_score IS NOT NULL)`

func scanCourse(row pgx.Row) (*Course, error) {
	var c Course
	err := row.Scan(&c.ID, &c.Title, &c.Description, &c.Subject, &c.Level, &c.Emoji, &c.Hue, &c.Prompt, &c.Provider, &c.Status, &c.Error, &c.CreatedAt, &c.UpdatedAt,
		&c.LessonCount, &c.CompletedCount, &c.AvgScore)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (s *Store) ListCourses(ctx context.Context) ([]Course, error) {
	rows, err := s.db.Query(ctx, `SELECT `+courseCols+` FROM courses c ORDER BY c.updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Course{}
	for rows.Next() {
		c, err := scanCourse(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (s *Store) GetCourse(ctx context.Context, id int64) (*Course, error) {
	c, err := scanCourse(s.db.QueryRow(ctx, `SELECT `+courseCols+` FROM courses c WHERE c.id=$1`, id))
	if err != nil {
		return nil, err
	}
	mrows, err := s.db.Query(ctx, `SELECT id, course_id, position, title, summary FROM modules WHERE course_id=$1 ORDER BY position`, id)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()
	idx := map[int64]int{}
	c.Modules = []Module{}
	for mrows.Next() {
		var m Module
		if err := mrows.Scan(&m.ID, &m.CourseID, &m.Position, &m.Title, &m.Summary); err != nil {
			return nil, err
		}
		m.Lessons = []Lesson{}
		idx[m.ID] = len(c.Modules)
		c.Modules = append(c.Modules, m)
	}
	mrows.Close()
	lrows, err := s.db.Query(ctx, `SELECT l.id, l.module_id, l.course_id, l.position, l.title, l.kind, l.summary, l.minutes, l.gen_status, l.gen_error,
		COALESCE(p.status,''), p.best_score, COALESCE(p.read_pct,0)
		FROM lessons l LEFT JOIN lesson_progress p ON p.lesson_id=l.id WHERE l.course_id=$1 ORDER BY l.module_id, l.position`, id)
	if err != nil {
		return nil, err
	}
	defer lrows.Close()
	for lrows.Next() {
		var l Lesson
		if err := lrows.Scan(&l.ID, &l.ModuleID, &l.CourseID, &l.Position, &l.Title, &l.Kind, &l.Summary, &l.Minutes, &l.GenStatus, &l.GenError, &l.Progress, &l.BestScore, &l.ReadPct); err != nil {
			return nil, err
		}
		if i, ok := idx[l.ModuleID]; ok {
			c.Modules[i].Lessons = append(c.Modules[i].Lessons, l)
		}
	}
	return c, lrows.Err()
}

func (s *Store) CreateCourse(ctx context.Context, c *Course) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `INSERT INTO courses(title, description, subject, level, emoji, hue, prompt, provider, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		c.Title, c.Description, c.Subject, c.Level, c.Emoji, c.Hue, c.Prompt, c.Provider, c.Status).Scan(&id)
	return id, err
}

func (s *Store) UpdateCourseMeta(ctx context.Context, c *Course) error {
	_, err := s.db.Exec(ctx, `UPDATE courses SET title=$2, description=$3, subject=$4, level=$5, emoji=$6, hue=$7, status=$8, error=$9, updated_at=now() WHERE id=$1`,
		c.ID, c.Title, c.Description, c.Subject, c.Level, c.Emoji, c.Hue, c.Status, c.Error)
	return err
}

func (s *Store) SetCourseStatus(ctx context.Context, id int64, status, errMsg string) error {
	_, err := s.db.Exec(ctx, `UPDATE courses SET status=$2, error=$3, updated_at=now() WHERE id=$1`, id, status, errMsg)
	return err
}

func (s *Store) TouchCourse(ctx context.Context, id int64) {
	s.db.Exec(ctx, `UPDATE courses SET updated_at=now() WHERE id=$1`, id)
}

func (s *Store) DeleteCourse(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, `DELETE FROM courses WHERE id=$1`, id)
	return err
}

func (s *Store) CourseCount(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRow(ctx, `SELECT count(*) FROM courses`).Scan(&n)
	return n, err
}

// AppendOutline inserts modules and lessons after any existing ones.
func (s *Store) AppendOutline(ctx context.Context, courseID int64, mods []OutlineModule) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var start int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(max(position)+1,0) FROM modules WHERE course_id=$1`, courseID).Scan(&start); err != nil {
		return err
	}
	for mi, m := range mods {
		var mid int64
		if err := tx.QueryRow(ctx, `INSERT INTO modules(course_id, position, title, summary) VALUES ($1,$2,$3,$4) RETURNING id`,
			courseID, start+mi, m.Title, m.Summary).Scan(&mid); err != nil {
			return err
		}
		for li, l := range m.Lessons {
			kind := normalizeKind(l.Kind)
			minutes := l.Minutes
			if minutes <= 0 {
				minutes = 20
			}
			var content any
			status := "pending"
			if len(l.Content) > 0 {
				content = []byte(l.Content)
				status = "ready"
			}
			if _, err := tx.Exec(ctx, `INSERT INTO lessons(module_id, course_id, position, title, kind, summary, minutes, content, gen_status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
				mid, courseID, li, l.Title, kind, l.Summary, minutes, content, status); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

func normalizeKind(k string) string {
	switch k {
	case "lesson", "lab", "quiz", "exam", "review":
		return k
	case "coding", "code", "practice":
		return "lab"
	case "test", "final":
		return "exam"
	}
	return "lesson"
}

// ---------- lessons ----------

func (s *Store) GetLesson(ctx context.Context, id int64) (*Lesson, error) {
	var l Lesson
	var content, resume []byte
	err := s.db.QueryRow(ctx, `SELECT l.id, l.module_id, l.course_id, l.position, l.title, l.kind, l.summary, l.minutes, l.content, l.gen_status, l.gen_error,
		COALESCE(p.status,''), p.best_score, COALESCE(p.read_pct,0), p.resume
		FROM lessons l LEFT JOIN lesson_progress p ON p.lesson_id=l.id WHERE l.id=$1`, id).
		Scan(&l.ID, &l.ModuleID, &l.CourseID, &l.Position, &l.Title, &l.Kind, &l.Summary, &l.Minutes, &content, &l.GenStatus, &l.GenError, &l.Progress, &l.BestScore, &l.ReadPct, &resume)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if content != nil {
		l.Content = content
	}
	if resume != nil {
		l.Resume = resume
	}
	return &l, err
}

// SaveReadingPosition records where Sam is in a lesson. read_pct only ever grows unless reset is true
// (Sam scrolled past what he actually read and pulled the marker back); resume is the latest spot.
// It never downgrades a completed lesson.
func (s *Store) SaveReadingPosition(ctx context.Context, lessonID int64, pct float64, resume json.RawMessage, reset bool) error {
	pct = max(0, min(100, pct))
	_, err := s.db.Exec(ctx, `INSERT INTO lesson_progress(lesson_id, status, read_pct, resume) VALUES ($1,'in_progress',$2,$3)
		ON CONFLICT (lesson_id) DO UPDATE SET
			read_pct = CASE WHEN $4 THEN $2 ELSE GREATEST(lesson_progress.read_pct, $2) END, resume = $3, updated_at = now()`,
		lessonID, pct, []byte(resume), reset)
	return err
}

// ClaimLessonGeneration flips a lesson to "generating" unless another request already did.
func (s *Store) ClaimLessonGeneration(ctx context.Context, id int64, force bool) (bool, error) {
	q := `UPDATE lessons SET gen_status='generating', gen_error='' WHERE id=$1 AND gen_status IN ('pending','error')`
	if force {
		q = `UPDATE lessons SET gen_status='generating', gen_error='' WHERE id=$1 AND gen_status <> 'generating'`
	}
	tag, err := s.db.Exec(ctx, q, id)
	return tag.RowsAffected() == 1, err
}

func (s *Store) SetLessonContent(ctx context.Context, id int64, content []byte, digest string) error {
	_, err := s.db.Exec(ctx, `UPDATE lessons SET content=$2, digest=$3, gen_status='ready', gen_error='' WHERE id=$1`, id, content, digest)
	return err
}

// LessonDigests returns the digest of every written lesson in a course, falling back to its keyTakeaways.
func (s *Store) LessonDigests(ctx context.Context, courseID int64) (map[int64]string, error) {
	rows, err := s.db.Query(ctx, `SELECT id, digest, COALESCE(content->'keyTakeaways', '[]'::jsonb) FROM lessons WHERE course_id=$1 AND gen_status='ready'`, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]string{}
	for rows.Next() {
		var id int64
		var digest string
		var takeaways []string
		if err := rows.Scan(&id, &digest, &takeaways); err != nil {
			return nil, err
		}
		if digest == "" && len(takeaways) > 0 {
			digest = "- " + strings.Join(takeaways, "\n- ")
		}
		out[id] = digest
	}
	return out, rows.Err()
}

// CourseAttempt is one graded quiz/exam attempt with the lesson content needed to explain misses.
type CourseAttempt struct {
	LessonID  int64
	Title     string
	Kind      string
	Content   json.RawMessage
	Score     float64
	MaxScore  float64
	Answers   json.RawMessage
	CreatedAt time.Time
}

func (s *Store) CourseAttempts(ctx context.Context, courseID int64, limit int) ([]CourseAttempt, error) {
	rows, err := s.db.Query(ctx, `SELECT l.id, l.title, l.kind, l.content, a.score, a.max_score, a.answers, a.created_at
		FROM attempts a JOIN lessons l ON l.id=a.lesson_id WHERE l.course_id=$1 ORDER BY a.created_at DESC LIMIT $2`, courseID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CourseAttempt
	for rows.Next() {
		var a CourseAttempt
		var content, answers []byte
		if err := rows.Scan(&a.LessonID, &a.Title, &a.Kind, &content, &a.Score, &a.MaxScore, &answers, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.Content, a.Answers = content, answers
		out = append(out, a)
	}
	return out, rows.Err()
}

// InsertLessonAfter adds a pending lesson directly after another one in the same module.
func (s *Store) InsertLessonAfter(ctx context.Context, afterID int64, title, kind, summary string, minutes int) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	var moduleID, courseID int64
	var pos int
	if err := tx.QueryRow(ctx, `SELECT module_id, course_id, position FROM lessons WHERE id=$1`, afterID).Scan(&moduleID, &courseID, &pos); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE lessons SET position=position+1 WHERE module_id=$1 AND position>$2`, moduleID, pos); err != nil {
		return 0, err
	}
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO lessons(module_id, course_id, position, title, kind, summary, minutes) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		moduleID, courseID, pos+1, title, normalizeKind(kind), summary, minutes).Scan(&id); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

func (s *Store) SetLessonGenError(ctx context.Context, id int64, msg string) error {
	_, err := s.db.Exec(ctx, `UPDATE lessons SET gen_status='error', gen_error=$2 WHERE id=$1`, id, msg)
	return err
}

// ResetStuckGenerations recovers lessons/courses left "generating" by a crash or redeploy.
func (s *Store) ResetStuckGenerations(ctx context.Context) {
	s.db.Exec(ctx, `UPDATE lessons SET gen_status='pending' WHERE gen_status='generating'`)
	s.db.Exec(ctx, `UPDATE courses SET status='error', error='Generation was interrupted by a restart — retry it.' WHERE status='generating'`)
}

func (s *Store) PendingLessonIDs(ctx context.Context, courseID int64) ([]int64, error) {
	rows, err := s.db.Query(ctx, `SELECT l.id FROM lessons l JOIN modules m ON m.id=l.module_id WHERE l.course_id=$1 AND l.gen_status IN ('pending','error') ORDER BY m.position, l.position`, courseID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// LessonContext is what the AI needs to write one lesson well.
type LessonContext struct {
	Course   Course
	Module   Module
	Lesson   Lesson
	Siblings []Lesson // every lesson in the course, in order, without content
}

func (s *Store) GetLessonContext(ctx context.Context, id int64) (*LessonContext, error) {
	l, err := s.GetLesson(ctx, id)
	if err != nil {
		return nil, err
	}
	c, err := s.GetCourse(ctx, l.CourseID)
	if err != nil {
		return nil, err
	}
	lc := &LessonContext{Course: *c, Lesson: *l}
	for _, m := range c.Modules {
		if m.ID == l.ModuleID {
			lc.Module = m
		}
		lc.Siblings = append(lc.Siblings, m.Lessons...)
	}
	return lc, nil
}

// ---------- progress ----------

func (s *Store) SetProgress(ctx context.Context, lessonID int64, status string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO lesson_progress(lesson_id, status) VALUES ($1,$2)
		ON CONFLICT (lesson_id) DO UPDATE SET status = CASE WHEN lesson_progress.status='completed' AND $2='in_progress' THEN 'completed' ELSE $2 END, updated_at=now()`,
		lessonID, status)
	return err
}

func (s *Store) ResetProgress(ctx context.Context, lessonID int64) error {
	_, err := s.db.Exec(ctx, `DELETE FROM lesson_progress WHERE lesson_id=$1`, lessonID)
	return err
}

type Attempt struct {
	ID        int64           `json:"id"`
	LessonID  int64           `json:"lessonId"`
	Score     float64         `json:"score"`
	MaxScore  float64         `json:"maxScore"`
	Answers   json.RawMessage `json:"answers"`
	CreatedAt time.Time       `json:"createdAt"`
}

func (s *Store) RecordAttempt(ctx context.Context, a *Attempt, passPct float64) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := tx.QueryRow(ctx, `INSERT INTO attempts(lesson_id, score, max_score, answers) VALUES ($1,$2,$3,$4) RETURNING id, created_at`,
		a.LessonID, a.Score, a.MaxScore, []byte(a.Answers)).Scan(&a.ID, &a.CreatedAt); err != nil {
		return err
	}
	pct := 0.0
	if a.MaxScore > 0 {
		pct = a.Score / a.MaxScore * 100
	}
	status := "in_progress"
	if pct >= passPct {
		status = "completed"
	}
	if _, err := tx.Exec(ctx, `INSERT INTO lesson_progress(lesson_id, status, best_score) VALUES ($1,$2,$3)
		ON CONFLICT (lesson_id) DO UPDATE SET
			status = CASE WHEN lesson_progress.status='completed' THEN 'completed' ELSE $2 END,
			best_score = GREATEST(COALESCE(lesson_progress.best_score, 0), $3),
			updated_at = now()`, a.LessonID, status, pct); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) ListAttempts(ctx context.Context, lessonID int64) ([]Attempt, error) {
	rows, err := s.db.Query(ctx, `SELECT id, lesson_id, score, max_score, answers, created_at FROM attempts WHERE lesson_id=$1 ORDER BY created_at DESC LIMIT 20`, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Attempt{}
	for rows.Next() {
		var a Attempt
		var ans []byte
		if err := rows.Scan(&a.ID, &a.LessonID, &a.Score, &a.MaxScore, &ans, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.Answers = ans
		out = append(out, a)
	}
	return out, rows.Err()
}

// ---------- activity / dashboard ----------

func (s *Store) LogActivity(ctx context.Context, kind string, ref int64, label string) {
	s.db.Exec(ctx, `INSERT INTO activity(kind, ref_id, label) VALUES ($1,$2,$3)`, kind, ref, label)
}

type Activity struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"`
	RefID     *int64    `json:"refId"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"createdAt"`
}

type Dashboard struct {
	Courses          int        `json:"courses"`
	LessonsTotal     int        `json:"lessonsTotal"`
	LessonsCompleted int        `json:"lessonsCompleted"`
	AvgScore         *float64   `json:"avgScore"`
	GPA              *float64   `json:"gpa"`
	CurrentGPA       *float64   `json:"currentGpa"`
	Credits          int        `json:"credits"`
	StreakDays       int        `json:"streakDays"`
	PracticeSolved   int        `json:"practiceSolved"`
	Heatmap          []DayCount `json:"heatmap"`
	Recent           []Activity `json:"recent"`
}

type DayCount struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

func (s *Store) Dashboard(ctx context.Context, tz string) (*Dashboard, error) {
	d := &Dashboard{Heatmap: []DayCount{}, Recent: []Activity{}}
	err := s.db.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM courses),
		(SELECT count(*) FROM lessons),
		(SELECT count(*) FROM lesson_progress WHERE status='completed'),
		(SELECT avg(best_score) FROM lesson_progress p JOIN lessons l ON l.id=p.lesson_id WHERE l.kind IN ('quiz','exam') AND best_score IS NOT NULL),
		(SELECT count(*) FROM practice_items WHERE solved)`).
		Scan(&d.Courses, &d.LessonsTotal, &d.LessonsCompleted, &d.AvgScore, &d.PracticeSolved)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT to_char((created_at AT TIME ZONE $1)::date, 'YYYY-MM-DD'), count(*) FROM activity
		WHERE created_at > now() - interval '120 days' GROUP BY 1 ORDER BY 1`, tz)
	if err != nil {
		return nil, err
	}
	days := map[string]int{}
	for rows.Next() {
		var dc DayCount
		if err := rows.Scan(&dc.Day, &dc.Count); err != nil {
			rows.Close()
			return nil, err
		}
		days[dc.Day] = dc.Count
		d.Heatmap = append(d.Heatmap, dc)
	}
	rows.Close()
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	day := time.Now().In(loc)
	if days[day.Format("2006-01-02")] == 0 { // today not started yet doesn't break the streak
		day = day.AddDate(0, 0, -1)
	}
	for days[day.Format("2006-01-02")] > 0 {
		d.StreakDays++
		day = day.AddDate(0, 0, -1)
	}
	arows, err := s.db.Query(ctx, `SELECT id, kind, ref_id, label, created_at FROM activity ORDER BY created_at DESC LIMIT 12`)
	if err != nil {
		return nil, err
	}
	defer arows.Close()
	for arows.Next() {
		var a Activity
		if err := arows.Scan(&a.ID, &a.Kind, &a.RefID, &a.Label, &a.CreatedAt); err != nil {
			return nil, err
		}
		d.Recent = append(d.Recent, a)
	}
	return d, arows.Err()
}

// ---------- chat ----------

type Thread struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Provider  string    `json:"provider"`
	CourseID  *int64    `json:"courseId"`
	LessonID  *int64    `json:"lessonId"`
	Anchor    string    `json:"anchor,omitempty"`  // section of the lesson an "Ask about this" thread hangs under
	Section   string    `json:"section,omitempty"` // that section's text (and any quoted passage) for the tutor
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Message struct {
	ID        int64     `json:"id"`
	ThreadID  int64     `json:"threadId"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) ListThreads(ctx context.Context) ([]Thread, error) {
	rows, err := s.db.Query(ctx, `SELECT id, title, provider, course_id, lesson_id, created_at, updated_at FROM chat_threads WHERE anchor = '' ORDER BY updated_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Thread{}
	for rows.Next() {
		var t Thread
		if err := rows.Scan(&t.ID, &t.Title, &t.Provider, &t.CourseID, &t.LessonID, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetThread(ctx context.Context, id int64) (*Thread, []Message, error) {
	var t Thread
	err := s.db.QueryRow(ctx, `SELECT id, title, provider, course_id, lesson_id, anchor, section, created_at, updated_at FROM chat_threads WHERE id=$1`, id).
		Scan(&t.ID, &t.Title, &t.Provider, &t.CourseID, &t.LessonID, &t.Anchor, &t.Section, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT id, thread_id, role, content, created_at FROM chat_messages WHERE thread_id=$1 ORDER BY id`, id)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	msgs := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ThreadID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return nil, nil, err
		}
		msgs = append(msgs, m)
	}
	return &t, msgs, rows.Err()
}

func (s *Store) CreateThread(ctx context.Context, t *Thread) error {
	return s.db.QueryRow(ctx, `INSERT INTO chat_threads(title, provider, course_id, lesson_id, anchor, section) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, created_at, updated_at`,
		t.Title, t.Provider, t.CourseID, t.LessonID, t.Anchor, t.Section).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
}

// SectionThread is an "Ask about this" thread with its messages.
type SectionThread struct {
	Thread
	Messages []Message `json:"messages"`
}

// LessonSectionThreads returns every section thread of a lesson, oldest first, with messages.
func (s *Store) LessonSectionThreads(ctx context.Context, lessonID int64) ([]SectionThread, error) {
	rows, err := s.db.Query(ctx, `SELECT id, title, provider, course_id, lesson_id, anchor, section, created_at, updated_at
		FROM chat_threads WHERE lesson_id=$1 AND anchor <> '' ORDER BY id`, lessonID)
	if err != nil {
		return nil, err
	}
	out := []SectionThread{}
	idx := map[int64]int{}
	for rows.Next() {
		var t SectionThread
		if err := rows.Scan(&t.ID, &t.Title, &t.Provider, &t.CourseID, &t.LessonID, &t.Anchor, &t.Section, &t.CreatedAt, &t.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		t.Messages = []Message{}
		idx[t.ID] = len(out)
		out = append(out, t)
	}
	rows.Close()
	if len(out) == 0 {
		return out, rows.Err()
	}
	mrows, err := s.db.Query(ctx, `SELECT m.id, m.thread_id, m.role, m.content, m.created_at FROM chat_messages m
		JOIN chat_threads t ON t.id = m.thread_id WHERE t.lesson_id=$1 AND t.anchor <> '' ORDER BY m.id`, lessonID)
	if err != nil {
		return nil, err
	}
	defer mrows.Close()
	for mrows.Next() {
		var m Message
		if err := mrows.Scan(&m.ID, &m.ThreadID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		if i, ok := idx[m.ThreadID]; ok {
			out[i].Messages = append(out[i].Messages, m)
		}
	}
	return out, mrows.Err()
}

func (s *Store) UpdateThread(ctx context.Context, id int64, title, provider string) error {
	_, err := s.db.Exec(ctx, `UPDATE chat_threads SET title=$2, provider=$3, updated_at=now() WHERE id=$1`, id, title, provider)
	return err
}

func (s *Store) DeleteThread(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, `DELETE FROM chat_threads WHERE id=$1`, id)
	return err
}

func (s *Store) AddMessage(ctx context.Context, threadID int64, role, content string) (*Message, error) {
	m := Message{ThreadID: threadID, Role: role, Content: content}
	err := s.db.QueryRow(ctx, `INSERT INTO chat_messages(thread_id, role, content) VALUES ($1,$2,$3) RETURNING id, created_at`, threadID, role, content).Scan(&m.ID, &m.CreatedAt)
	if err == nil {
		s.db.Exec(ctx, `UPDATE chat_threads SET updated_at=now() WHERE id=$1`, threadID)
	}
	return &m, err
}

// ---------- practice ----------

type PracticeItem struct {
	ID         int64           `json:"id"`
	Kind       string          `json:"kind"`
	Topic      string          `json:"topic"`
	Difficulty string          `json:"difficulty"`
	Title      string          `json:"title"`
	Content    json.RawMessage `json:"content,omitempty"`
	Solved     bool            `json:"solved"`
	CreatedAt  time.Time       `json:"createdAt"`
}

func (s *Store) CreatePractice(ctx context.Context, p *PracticeItem) error {
	return s.db.QueryRow(ctx, `INSERT INTO practice_items(kind, topic, difficulty, title, content) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
		p.Kind, p.Topic, p.Difficulty, p.Title, []byte(p.Content)).Scan(&p.ID, &p.CreatedAt)
}

func (s *Store) ListPractice(ctx context.Context, kind string) ([]PracticeItem, error) {
	rows, err := s.db.Query(ctx, `SELECT id, kind, topic, difficulty, title, solved, created_at FROM practice_items WHERE kind=$1 ORDER BY created_at DESC LIMIT 200`, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PracticeItem{}
	for rows.Next() {
		var p PracticeItem
		if err := rows.Scan(&p.ID, &p.Kind, &p.Topic, &p.Difficulty, &p.Title, &p.Solved, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetPractice(ctx context.Context, id int64) (*PracticeItem, error) {
	var p PracticeItem
	var content []byte
	err := s.db.QueryRow(ctx, `SELECT id, kind, topic, difficulty, title, content, solved, created_at FROM practice_items WHERE id=$1`, id).
		Scan(&p.ID, &p.Kind, &p.Topic, &p.Difficulty, &p.Title, &content, &p.Solved, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	p.Content = content
	return &p, err
}

func (s *Store) SetPracticeSolved(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, `UPDATE practice_items SET solved=true WHERE id=$1`, id)
	return err
}

func (s *Store) DeletePractice(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, `DELETE FROM practice_items WHERE id=$1`, id)
	return err
}

// ---------- settings ----------

func (s *Store) GetSettings(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.Query(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	if value == "" {
		_, err := s.db.Exec(ctx, `DELETE FROM settings WHERE key=$1`, key)
		return err
	}
	_, err := s.db.Exec(ctx, `INSERT INTO settings(key, value) VALUES ($1,$2) ON CONFLICT (key) DO UPDATE SET value=$2`, key, value)
	return err
}

// ---------- error log ----------

type ErrorEntry struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Source    string    `json:"source"`
	Ref       string    `json:"ref"`
	Provider  string    `json:"provider"`
	Model     string    `json:"model"`
	Message   string    `json:"message"`
	Detail    string    `json:"detail,omitempty"`
	DetailLen int       `json:"detailLen"`
}

// LogError records an error and keeps only the newest 1000 rows.
func (s *Store) LogError(ctx context.Context, e *ErrorEntry) error {
	if _, err := s.db.Exec(ctx, `INSERT INTO error_log (source, ref, provider, model, message, detail) VALUES ($1,$2,$3,$4,$5,$6)`,
		e.Source, e.Ref, e.Provider, e.Model, e.Message, e.Detail); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx, `DELETE FROM error_log WHERE id <= (SELECT id FROM error_log ORDER BY id DESC OFFSET 1000 LIMIT 1)`)
	return err
}

// ListErrors returns the newest entries without their (possibly huge) detail.
func (s *Store) ListErrors(ctx context.Context, limit int) ([]ErrorEntry, error) {
	rows, err := s.db.Query(ctx, `SELECT id, created_at, source, ref, provider, model, message, length(detail)
		FROM error_log ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ErrorEntry{}
	for rows.Next() {
		var e ErrorEntry
		if err := rows.Scan(&e.ID, &e.CreatedAt, &e.Source, &e.Ref, &e.Provider, &e.Model, &e.Message, &e.DetailLen); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) GetError(ctx context.Context, id int64) (*ErrorEntry, error) {
	var e ErrorEntry
	err := s.db.QueryRow(ctx, `SELECT id, created_at, source, ref, provider, model, message, detail, length(detail) FROM error_log WHERE id=$1`, id).
		Scan(&e.ID, &e.CreatedAt, &e.Source, &e.Ref, &e.Provider, &e.Model, &e.Message, &e.Detail, &e.DetailLen)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &e, err
}

func (s *Store) ClearErrors(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `DELETE FROM error_log`)
	return err
}

// ReplaceLessonContent swaps a lesson's content only if it is still exactly old (it wasn't regenerated meanwhile).
func (s *Store) ReplaceLessonContent(ctx context.Context, id int64, old, content []byte) error {
	_, err := s.db.Exec(ctx, `UPDATE lessons SET content=$3 WHERE id=$1 AND gen_status='ready' AND content=$2::jsonb`, id, old, content)
	return err
}

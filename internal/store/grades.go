package store

// Grading: every course is graded from its quizzes and exams like a university course, and the finished
// courses roll up into a credit-weighted GPA.
//
//   - Each quiz or exam takes one submission (the server rejects a second), and that is the graded score.
//     Older data may hold retakes from before that rule; only the first attempt ever counts.
//   - Weights: quizzes 40%, midterm 25%, final 35%. A category a course doesn't have is dropped and the
//     remaining weights are rescaled. The last exam in course order is the final; any other exam is a midterm.
//   - While graded items are still unattempted, the course shows a current grade over what has been taken.
//     Once every quiz and exam has an attempt, the grade is final and counts toward the GPA.
//   - Credits scale with course length: one credit per ~8 hours of material, 1 to 5.

import (
	"context"
	"math"
	"sort"
)

type GradeCategory struct {
	Key    string   `json:"key"` // quiz | midterm | final
	Label  string   `json:"label"`
	Weight float64  `json:"weight"`          // effective weight in %, after rescaling for missing categories
	Score  *float64 `json:"score,omitempty"` // average of attempted items, %
	Taken  int      `json:"taken"`
	Total  int      `json:"total"`
}

type GradedItem struct {
	LessonID int64    `json:"lessonId"`
	Title    string   `json:"title"`
	Category string   `json:"category"`
	Score    *float64 `json:"score"` // first attempt, %
	Best     *float64 `json:"best"`  // best attempt, %
}

type CourseGrade struct {
	CourseID   int64           `json:"courseId"`
	Percent    *float64        `json:"percent"` // nil until something graded has been taken
	Letter     string          `json:"letter"`
	Points     *float64        `json:"points"` // 4.0 scale
	Final      bool            `json:"final"`  // every graded item attempted
	Credits    int             `json:"credits"`
	ForCredit  bool            `json:"forCredit"` // false for the built-in orientation course
	Taken      int             `json:"taken"`
	Total      int             `json:"total"`
	Categories []GradeCategory `json:"categories"`
	Items      []GradedItem    `json:"items"`
}

type Transcript struct {
	GPA        *float64        `json:"gpa"`        // finished courses only
	CurrentGPA *float64        `json:"currentGpa"` // finished + in-progress current grades
	Credits    int             `json:"credits"`    // earned (finished courses)
	Courses    []TranscriptRow `json:"courses"`
}

type TranscriptRow struct {
	ID      int64       `json:"id"`
	Title   string      `json:"title"`
	Emoji   string      `json:"emoji"`
	Subject string      `json:"subject"`
	Level   string      `json:"level"`
	Grade   CourseGrade `json:"grade"`
}

var categoryWeights = []struct {
	key, label string
	weight     float64
}{{"quiz", "Quizzes", 40}, {"midterm", "Midterm", 25}, {"final", "Final exam", 35}}

// Letter converts a percentage to a letter grade and 4.0-scale points.
func Letter(pct float64) (string, float64) {
	scale := []struct {
		min    float64
		letter string
		pts    float64
	}{{93, "A", 4.0}, {90, "A-", 3.7}, {87, "B+", 3.3}, {83, "B", 3.0}, {80, "B-", 2.7}, {77, "C+", 2.3},
		{73, "C", 2.0}, {70, "C-", 1.7}, {67, "D+", 1.3}, {63, "D", 1.0}, {60, "D-", 0.7}}
	for _, s := range scale {
		if pct >= s.min-1e-9 {
			return s.letter, s.pts
		}
	}
	return "F", 0
}

type gradedRow struct {
	courseID, lessonID int64
	title, kind        string
	first, best        *float64
}

// Grades computes the grade of every course (or one, when courseID > 0).
func (s *Store) Grades(ctx context.Context, courseID int64) (map[int64]*CourseGrade, error) {
	rows, err := s.db.Query(ctx, `SELECT l.course_id, l.id, l.title, l.kind,
		(SELECT CASE WHEN a.max_score > 0 THEN a.score / a.max_score * 100 ELSE 0 END
			FROM attempts a WHERE a.lesson_id = l.id ORDER BY a.created_at, a.id LIMIT 1),
		p.best_score
		FROM lessons l JOIN modules m ON m.id = l.module_id LEFT JOIN lesson_progress p ON p.lesson_id = l.id
		WHERE l.kind IN ('quiz','exam') AND ($1 = 0 OR l.course_id = $1)
		ORDER BY l.course_id, m.position, l.position`, courseID)
	if err != nil {
		return nil, err
	}
	byCourse := map[int64][]gradedRow{}
	for rows.Next() {
		var g gradedRow
		if err := rows.Scan(&g.courseID, &g.lessonID, &g.title, &g.kind, &g.first, &g.best); err != nil {
			rows.Close()
			return nil, err
		}
		byCourse[g.courseID] = append(byCourse[g.courseID], g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Only generated courses (which have a prompt) are for credit; the seeded orientation course isn't.
	minutes := map[int64]int{}
	forCredit := map[int64]bool{}
	mrows, err := s.db.Query(ctx, `SELECT c.id, c.prompt <> '', COALESCE(sum(l.minutes) FILTER (WHERE l.kind <> 'review'), 0)
		FROM courses c LEFT JOIN lessons l ON l.course_id = c.id WHERE $1 = 0 OR c.id = $1 GROUP BY c.id`, courseID)
	if err != nil {
		return nil, err
	}
	for mrows.Next() {
		var id int64
		var m int
		var fc bool
		if err := mrows.Scan(&id, &fc, &m); err != nil {
			mrows.Close()
			return nil, err
		}
		minutes[id] = m
		forCredit[id] = fc
	}
	mrows.Close()

	out := map[int64]*CourseGrade{}
	for id, m := range minutes {
		g := gradeCourse(id, byCourse[id], m)
		g.ForCredit = forCredit[id]
		out[id] = g
	}
	return out, nil
}

func gradeCourse(courseID int64, items []gradedRow, minutes int) *CourseGrade {
	g := &CourseGrade{CourseID: courseID, Credits: creditsFor(minutes), Items: []GradedItem{}, Categories: []GradeCategory{}}
	lastExam := -1
	for i, it := range items {
		if it.kind == "exam" {
			lastExam = i
		}
	}
	sums := map[string]float64{}
	taken := map[string]int{}
	total := map[string]int{}
	for i, it := range items {
		cat := "quiz"
		if it.kind == "exam" {
			cat = "midterm"
			if i == lastExam {
				cat = "final"
			}
		}
		g.Items = append(g.Items, GradedItem{LessonID: it.lessonID, Title: it.title, Category: cat, Score: it.first, Best: it.best})
		total[cat]++
		g.Total++
		if it.first != nil {
			sums[cat] += *it.first
			taken[cat]++
			g.Taken++
		}
	}

	// Effective weights: drop categories the course doesn't have, rescale the rest to 100.
	present := 0.0
	for _, c := range categoryWeights {
		if total[c.key] > 0 {
			present += c.weight
		}
	}
	weighted, attemptedWeight := 0.0, 0.0
	for _, c := range categoryWeights {
		if total[c.key] == 0 {
			continue
		}
		gc := GradeCategory{Key: c.key, Label: c.label, Weight: round1(c.weight / present * 100), Taken: taken[c.key], Total: total[c.key]}
		if taken[c.key] > 0 {
			avg := sums[c.key] / float64(taken[c.key])
			gc.Score = ptr(round1(avg))
			weighted += avg * c.weight
			attemptedWeight += c.weight
		}
		g.Categories = append(g.Categories, gc)
	}
	if attemptedWeight > 0 {
		pct := round1(weighted / attemptedWeight)
		letter, pts := Letter(pct)
		g.Percent, g.Letter, g.Points = &pct, letter, &pts
	}
	g.Final = g.Total > 0 && g.Taken == g.Total
	return g
}

// Transcript lists every course with its grade and the GPA over finished courses.
func (s *Store) Transcript(ctx context.Context) (*Transcript, error) {
	courses, err := s.ListCourses(ctx)
	if err != nil {
		return nil, err
	}
	grades, err := s.Grades(ctx, 0)
	if err != nil {
		return nil, err
	}
	t := &Transcript{Courses: []TranscriptRow{}}
	var finPts, finCr, curPts, curCr float64
	for _, c := range courses {
		g := grades[c.ID]
		if g == nil || c.Status != "ready" {
			continue
		}
		t.Courses = append(t.Courses, TranscriptRow{ID: c.ID, Title: c.Title, Emoji: c.Emoji, Subject: c.Subject, Level: c.Level, Grade: *g})
		if g.Points == nil || !g.ForCredit {
			continue
		}
		cr := float64(g.Credits)
		curPts += *g.Points * cr
		curCr += cr
		if g.Final {
			finPts += *g.Points * cr
			finCr += cr
			t.Credits += g.Credits
		}
	}
	if finCr > 0 {
		t.GPA = ptr(math.Round(finPts/finCr*100) / 100)
	}
	if curCr > 0 {
		t.CurrentGPA = ptr(math.Round(curPts/curCr*100) / 100)
	}
	// Finished courses first, then in progress, then not started.
	rank := func(g CourseGrade) int {
		switch {
		case g.Final:
			return 0
		case g.Percent != nil:
			return 1
		}
		return 2
	}
	sort.SliceStable(t.Courses, func(i, j int) bool { return rank(t.Courses[i].Grade) < rank(t.Courses[j].Grade) })
	return t, nil
}

func creditsFor(minutes int) int {
	return max(1, min(5, int(math.Round(float64(minutes)/60/8))))
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }
func ptr[T any](v T) *T        { return &v }

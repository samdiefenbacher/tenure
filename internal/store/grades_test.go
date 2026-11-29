package store

import "testing"

func f(v float64) *float64 { return &v }

func TestGradeCourse(t *testing.T) {
	items := []gradedRow{
		{lessonID: 1, kind: "quiz", first: f(80), best: f(100)},
		{lessonID: 2, kind: "quiz", first: f(100)},
		{lessonID: 3, kind: "exam", first: f(70)}, // midterm
		{lessonID: 4, kind: "quiz"},               // not taken yet
		{lessonID: 5, kind: "exam"},               // final, not taken yet
	}
	g := gradeCourse(1, items, 24*60)
	if g.Final || g.Taken != 3 || g.Total != 5 || g.Credits != 3 {
		t.Fatalf("bad state: %+v", g)
	}
	// Current grade over attempted categories only: quizzes 90 (w40) and midterm 70 (w25) → 82.3
	if g.Percent == nil || *g.Percent != 82.3 || g.Letter != "B-" {
		t.Fatalf("current grade = %v %s", *g.Percent, g.Letter)
	}
	if g.Items[4].Category != "final" || g.Items[2].Category != "midterm" {
		t.Fatalf("categories wrong: %+v", g.Items)
	}

	items[3].first, items[4].first = f(100), f(95)
	g = gradeCourse(1, items, 24*60)
	// quizzes (80+100+100)/3=93.33*.40 + 70*.25 + 95*.35 = 37.33+17.5+33.25 = 88.1 → B+
	if !g.Final || *g.Percent != 88.1 || g.Letter != "B+" || *g.Points != 3.3 {
		t.Fatalf("final grade = %v %s", *g.Percent, g.Letter)
	}

	// No exams at all: quizzes carry 100% of the weight.
	g = gradeCourse(2, []gradedRow{{kind: "quiz", first: f(91)}}, 60)
	if g.Categories[0].Weight != 100 || g.Letter != "A-" || g.Credits != 1 {
		t.Fatalf("quiz-only course: %+v", g)
	}
}

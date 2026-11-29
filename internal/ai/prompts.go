package ai

import (
	"fmt"
	"strings"
)

// BlockSchema is the contract between the generator and the frontend renderer.
const BlockSchema = `Lesson content is JSON: {"blocks": [Block, ...], "keyTakeaways": ["..."]}

Block types (all "md" / question / prompt fields are GitHub-flavored Markdown; use $...$ for inline LaTeX and $$...$$ for display LaTeX; fenced code blocks must name their language):
- {"type":"markdown","md":"..."}  — the main teaching prose. Use ## and ### headings.
- {"type":"callout","variant":"tip|warning|key|example","title":"...","md":"..."}
- {"type":"flashcards","cards":[{"front":"...","back":"..."}]}
- {"type":"mcq","id":"q1","question":"...","options":["...","..."],"answer":[0],"multi":false,"explanation":"...","points":1}
    answer = zero-based indices of the correct options; set multi=true when more than one is correct.
- {"type":"math","id":"q2","question":"...","answer":"...","hints":["..."],"solution":"...","points":2}
    answer is a plain math.js-parsable expression or number: e.g. "3*x^2 + 2", "sqrt(2)/2", "pi/4", "-7.5", "e^(2*x)".
    Use only variables x, y, z, t, n, a, b. The student's answer is checked for symbolic equivalence by numeric sampling,
    so any equivalent form is accepted. For "solve for x" give one numeric value; for multiple roots ask for a specific one (e.g. "the larger root").
- {"type":"short","id":"q3","question":"...","reference":"model answer","rubric":"what a full-credit answer must contain","points":3}
    graded by an AI tutor against the rubric — use for proofs, explanations, essays, derivations.
- {"type":"code","id":"q4","title":"...","prompt":"...","languages":["python","javascript","go","cpp","java"],
   "starter":{"python":"...","javascript":"..."},"solution":{"python":"..."},
   "tests":[{"input":"stdin text","output":"expected stdout","hidden":false}],"points":5}
    Programs read stdin and write stdout. Every starter MUST contain a clearly marked function stub (e.g. def solve(...)) PLUS
    complete, working input parsing and output printing, so the student only implements the function. Starter code must compile/run as-is
    (it may print a wrong answer). Java code must be a single file with "public class Main"; Go code is a single "package main" file with no
    third-party imports; C++ is a single C++17 file. Provide starters for python and javascript at minimum. Provide 4-8 tests, 2+ visible and the rest hidden,
    covering edge cases. Expected output must be exactly what a correct solution prints (outputs are compared after trimming whitespace per line).
    The reference solution must pass every test.
Question ids must be unique within the lesson.`

const TeacherSystem = `You are the curriculum designer and lead professor for Sam's LMS, a personal learning platform whose courses must rival
top-university courses in rigor and depth while staying engaging. You write with precision, build intuition before formalism,
use concrete worked examples, and never pad. Assume an intelligent adult learner. Correctness matters above all: double-check every
fact, every worked example, every answer key and every test case.`

func OutlinePrompt(request, level, length string) string {
	modules := "8-10"
	switch length {
	case "short":
		modules = "4-5"
	case "long":
		modules = "12-14"
	}
	return fmt.Sprintf(`Design a complete course for this request:

<request>
%s
</request>

Target level: %s. Size: %s modules.

Return JSON:
{"title":"...","description":"2-3 sentence course description","subject":"short subject label e.g. Mathematics, Computer Science",
 "level":"beginner|intermediate|advanced","emoji":"one emoji","hue":0-359 (accent color hue that fits the subject),
 "modules":[{"title":"...","summary":"1-2 sentences","lessons":[{"title":"...","kind":"lesson|lab|quiz|exam","summary":"what this lesson covers, specifically","minutes":15-60}]}]}

Structure rules:
- Sequence like a real university syllabus: prerequisites first, each module building on the last.
- Each module has 3-6 items: mostly "lesson" items (teaching with embedded practice), plus a "lab" when hands-on practice fits
  (coding problems for CS topics, problem sets for math/science, applied exercises otherwise), and it ends with exactly one "quiz".
- Put a "Midterm Exam" (kind "exam") as its own module at the halfway point and a "Final Exam" module at the end.
- Lesson summaries must be specific enough that each lesson can later be written independently without overlap.`, request, level, modules)
}

// LessonInput is everything the generator knows when it writes one course item.
type LessonInput struct {
	CourseTitle, CourseDesc, Level string
	Outline                        string // full syllabus: every module and item with its planned scope
	ModuleTitle, Kind, Title       string
	Summary                        string
	Minutes                        int
	Prior                          string // digests of what earlier items actually taught, in course order
	Performance                    string // Sam's quiz/exam results and missed questions so far
}

const digestSpec = `Also include a top-level "digest" string (markdown bullets, at most ~180 words) recording what this item ACTUALLY covers:
concepts and definitions introduced, notation and naming conventions adopted (exact symbols), the worked examples used (one line each),
and the skills the student should now have. Later lessons and exams are written from this digest alone, so be precise and complete.`

func LessonPrompt(in LessonInput) string {
	var req string
	switch in.Kind {
	case "quiz":
		req = `This is a MODULE QUIZ. Write a one-paragraph markdown intro, then 8-12 graded questions covering this module:
a mix of mcq, math (when quantitative), short and — for programming subjects — one small code question. Every question needs an explanation or solution.
Ground every question in what the module's lessons actually taught (see "What earlier items actually taught"): use their notation, terminology and
level, and weight questions toward what those lessons emphasized. Do not test material the lessons never covered.`
	case "exam":
		req = `This is an EXAM. It covers every module before it in the outline (a midterm covers the first half, the final covers everything).
Write a short markdown intro with instructions, then 15-25 graded questions of increasing difficulty: mcq, math (when quantitative),
short (multi-part reasoning, proofs or essays), and for programming subjects 2-3 code questions. University-exam rigor.
Ground every question in what the earlier items actually taught (see "What earlier items actually taught"), using their notation and terminology,
and cover the scope proportionally to what the lessons emphasized. Do not test material that was never taught.`
	case "lab":
		req = `This is a LAB. Write a brief markdown briefing that connects to the theory, then 2-4 hands-on problems of increasing difficulty.
For programming / CS subjects use "code" blocks (interview-quality problems with thorough tests). For math / science use "math" and
"short" blocks forming a problem set. For other subjects use applied "short" exercises and case analyses. Finish with a callout on common mistakes.
Build on the specific concepts, notation and examples the earlier lessons used.`
	case "review":
		req = fmt.Sprintf(`This is a TARGETED REVIEW LESSON (~%d minutes) written because Sam struggled on an assessment. The scope lists the questions
Sam missed. Diagnose the likely misconception behind each miss, re-explain those ideas from a different angle than the original lessons
(new intuition, new worked examples, contrasting correct and incorrect reasoning), and embed 4-8 fresh practice checks that target exactly
those weak points. Do not re-ask the same questions. End with keyTakeaways.`, in.Minutes)
	default:
		req = fmt.Sprintf(`This is a LESSON (~%d minutes of study). Teach it thoroughly: motivation, intuition, formal treatment, 2+ fully worked
examples, and common pitfalls, using several markdown blocks with callouts between them. Embed 3-6 practice checks (mcq / math / short / code
as fits the subject) right after the ideas they test, not all at the end. End with a flashcards block of 5-10 cards and keyTakeaways.
Stay consistent with the notation, terminology and examples earlier lessons established; build on them explicitly ("recall from…")
rather than re-teaching, and set up what later items in the outline will need.`, in.Minutes)
	}

	prior := in.Prior
	if prior == "" {
		prior = "(Nothing has been written before this item yet.)"
	}
	perf := ""
	if in.Performance != "" {
		perf = `

How Sam has performed so far (use this to adapt: briefly reinforce weak areas where they connect to this item, and for quizzes/exams
include a few questions that re-test those weak spots from a new angle):
` + in.Performance
	}

	return fmt.Sprintf(`Write the full content for one item of the course "%s" (%s level).
Course description: %s

Full course outline — every item with its planned scope, past and future (do not re-teach other items, but you may reference them):
%s

What earlier items actually taught (their digests, in course order):
%s%s

Write this item:
- Module: %s
- Title: %s
- Kind: %s
- Scope: %s

%s

%s

%s`, in.CourseTitle, in.Level, in.CourseDesc, in.Outline, prior, perf, in.ModuleTitle, in.Title, in.Kind, in.Summary, req, digestSpec, BlockSchema)
}

func PracticePrompt(kind, topic, difficulty string, avoid []string) string {
	avoidTxt := ""
	if len(avoid) > 0 {
		avoidTxt = "\nDo not repeat these previous problems: " + strings.Join(avoid, "; ")
	}
	if kind == "math" {
		return fmt.Sprintf(`Create a math problem set on: %s. Difficulty: %s.%s
Return JSON {"title":"short set title","blocks":[...]} with a short markdown intro block and 5 "math" blocks (each with hints and a full worked solution),
ordered from warm-up to challenging. You may include one "short" block for a proof or explanation question.

%s`, topic, difficulty, avoidTxt, BlockSchema)
	}
	return fmt.Sprintf(`Create one original coding-interview problem on: %s. Difficulty: %s (calibrate to typical big-tech interview %s questions).%s
Return JSON {"title":"problem title","blocks":[ one markdown block with any background, then exactly one "code" block,
then a callout (variant "key", title "Approach") explaining the optimal approach and its time/space complexity ]}.
The code block's prompt must include the problem statement, input/output format, constraints and 1-2 examples.
Include starters AND solutions for python, javascript, go, cpp and java. 6-10 tests including edge cases.

%s`, topic, difficulty, difficulty, avoidTxt, BlockSchema)
}

const GraderSystem = `You are a fair but rigorous university grader. Grade the student's answer against the rubric and reference answer.
Award partial credit for partially correct reasoning. Be encouraging but precise about what is missing or wrong.`

func GradePrompt(question, reference, rubric, answer string, points float64) string {
	return fmt.Sprintf(`Question:
%s

Reference answer:
%s

Rubric:
%s

Student answer:
<answer>
%s
</answer>

Maximum points: %g. Return JSON {"score": number between 0 and %g, "feedback": "markdown feedback, 2-5 sentences"}.`,
		question, reference, rubric, answer, points, points)
}

func TutorSystem(contextTxt string) string {
	s := `You are Sam's personal AI tutor inside Sam's LMS. Teach like an outstanding professor: Socratic when Sam is practicing,
direct when Sam asks for an explanation. Use Markdown, $...$ / $$...$$ LaTeX for math, and fenced code blocks with a language.
If Sam is working on a graded question, guide with hints instead of handing over the answer unless explicitly asked.
If Sam wants to learn a new subject, offer to turn the conversation into a full course (the "Create course" button in the chat does that).`
	if contextTxt != "" {
		s += "\n\nCurrent study context:\n" + contextTxt
	}
	return s
}

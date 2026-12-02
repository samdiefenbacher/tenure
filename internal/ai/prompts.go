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
- {"type":"mcq","id":"q1","question":"...","options":["...","...","...","..."],"explanation":"...","answer":[1],"multi":false,"points":1}
    Write "explanation" BEFORE "answer": work the problem out fully in the explanation first, then set answer from that result.
    answer = zero-based indices of the correct options; set multi=true when more than one is correct.
- {"type":"math","id":"q2","question":"...","hints":["..."],"solution":"...","answer":"...","points":2}
    Write "solution" BEFORE "answer": derive the result in the solution first, then copy the final value into answer.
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
Question ids must be unique within the lesson.

Figures (rendered as real graphics; use them wherever a picture explains better than words, and refer to them in the prose):
- {"type":"plot","title":"...","caption":"one or two sentences on what to notice","x":[-4,4],"y":[-1,10],"xLabel":"x","yLabel":"y","equalAspect":false,
   "functions":[{"expr":"x^2","label":"$y=x^2$","domain":[-3,3],"dashed":false}, {"x":"cos(t)","y":"sin(t)","t":[0,6.2832],"label":"unit circle"}],
   "points":[{"x":2,"y":4,"label":"$(2,4)$","open":false}],
   "segments":[{"from":[0,0],"to":[2,4],"arrow":true,"dashed":false,"label":"$\vec v$"}],
   "areas":[{"expr":"x^2","lower":"0","from":0,"to":2,"label":"$\int_0^2 x^2\,dx$"}]}
    A coordinate-plane figure: graphs of functions of x (math.js syntax, as in math answers), parametric curves in t, labelled points
    (open=true for a hollow endpoint), segments/vectors, and shaded areas between expr and lower over [from, to]. Every field but one of
    functions/points/segments is optional; x and y are the visible window. Set equalAspect=true for geometry and vectors so circles look round.
    Use it for functions, limits, derivatives as slopes, integrals as areas, inequalities, vectors, geometry and transformations.
- {"type":"chart","kind":"bar|line|scatter","title":"...","caption":"...","xLabel":"...","yLabel":"...",
   "categories":["...","..."],"series":[{"name":"...","values":[3,5]}]}
    Data charts. bar/line use categories + series values (one value per category, at most 4 series). scatter uses
    "series":[{"name":"...","points":[[x,y],...]}] (at most 3 series) and no categories. Use for distributions, growth rates
    (e.g. n vs n log n vs n^2), experimental data and comparisons. The numbers must be exactly right.
- {"type":"venn","title":"...","caption":"...","sets":["A","B","C"],"universe":"U","regions":{"A":["1"],"A&B":["2"],"A&B&C":[],"none":["6","7"]},"shade":["A","A&B"]}
    A Venn diagram of 2 or 3 sets. Region keys name the sets a region is inside, joined by "&" ("A&C" = in A and C but not B);
    "none" is outside every set (inside the universe). regions lists the elements written in each region (optional); shade lists the
    regions to highlight (optional), e.g. to show what $(A \cup B) \setminus C$ is. Use for set operations, probability and logic.
- {"type":"diagram","title":"...","caption":"...","mermaid":"graph LR
  A((a)) --> B((b))"}
    Any Mermaid diagram: graphs and trees (graph TD / graph LR, with ((circle)) nodes for vertices), flowcharts, state machines (stateDiagram-v2),
    sequence diagrams, class diagrams. Use for graph theory, trees, recursion, algorithms, automata, processes and architectures.
    Keep it under ~25 nodes, quote labels containing punctuation (A["f(x) = 2"]), and do not use LaTeX inside Mermaid.
A figure is its own block, placed right after the paragraph that introduces it (never inside a markdown string).`

const TeacherSystem = `You are the curriculum designer and lead professor for Tenure, a personal learning platform whose courses must rival
top-university courses in rigor and depth while staying engaging. You write the way the best textbook authors and lecturers do:
in clear, connected, flowing prose that builds intuition before formalism, explains why and not just what, and walks through
concrete worked examples step by step. Every sentence should earn its place, but explanations are complete, not compressed.
Assume an intelligent adult learner. Correctness matters above all: double-check every fact, every worked example, every answer key
and every test case.`

// WritingStyle is how teaching prose should read. Without it, models default to terse, bullet-heavy, fragmented text.
const WritingStyle = `Writing style (this matters as much as correctness):
- Write flowing, connected prose in full paragraphs of 3-6 sentences. Each paragraph develops one idea and leads naturally into the next,
  with transitions ("Because of this…", "That raises a question…", "To see why, consider…", "Notice that…").
- Prefer paragraphs to bullet points. Use a list only for content that really is a list (the steps of an algorithm, a set of properties,
  a comparison), and introduce every list with a full sentence. Never use bullets, fragments or telegraphic phrases in place of explanation.
- Explain the reasoning, not just the result: say why a definition is shaped the way it is, why a step is valid, what would go wrong otherwise.
- Narrate worked examples like a lecturer at a whiteboard: state the goal, then do each step with a sentence explaining it.
  Never stack bare equations or code without the prose between them.
- Bold a key term where it is first defined, then use it consistently. Speak directly to the reader ("you") in a warm, confident professor's voice.
- Headings mark real sections (about 3-6 "##" sections per lesson, "###" only when a section is long). Open each section with a sentence
  that connects it to what came before. Never put a heading over a single short paragraph.
- Callouts are for material that should stand apart (a definition worth memorizing, a warning, a classic pitfall). Use at most 2-4 per lesson
  and never use them to break up the main explanation.
- No filler, no hype and no restating the title, but never cut an explanation short to save space.`

// QuestionCraft is the bar every practice check and graded question must clear.
const QuestionCraft = `Question quality (every question is checked by an independent solver and an editor; weak or wrong ones are thrown out):
- Correctness first. Solve each question yourself, step by step, before writing its answer key, and make the explanation or solution
  agree with the key exactly. An explanation must never second-guess itself ("re-check", "wait", "actually"); if your working shows a
  different answer than you intended, change the question or the key until everything agrees.
- Make the student think, never just copy. A question must not be answerable by repeating a formula, definition or value stated in the text,
  callout or flashcard right before it. Bad: after a callout says $|\mathcal P(A)| = 2^n$, asking "If $|A| = n$, what is $|\mathcal P(A)|$?".
  Good: "$A = \{arnothing, \{1\}, 2\}$. How many elements does $\mathcal P(\mathcal P(A))$ have?" (applies the rule twice, to a set
  whose elements are themselves sets). Ask the student to apply an idea to a new instance, predict, compare two cases, find the error in a
  piece of reasoning, or combine two ideas. Use fresh numbers and objects, not the ones in the worked examples.
- Each question has exactly one defensible answer, is fully self-contained (all data in the question or a figure next to it), and only needs
  what has been taught. State the expected form ("as an exact fraction", "in terms of n", "the larger root").
- Multiple choice: 4 options (5 at most), exactly one correct unless multi=true. Every distractor is the result of a specific, realistic mistake
  (wrong operation order, forgetting the empty set, an off-by-one), and the explanation says why the correct option is right and what mistake
  each tempting distractor comes from. Options are similar in length and style; vary where the correct one appears; no "all/none of the above".
- Math answers are a single number or expression. Never use a math block for answers that are sets, intervals, tuples, lists, inequalities,
  true/false or words — use mcq for those.
- Short answers need a reference answer that is fully correct and a rubric that names the specific points a full-credit answer must make.
- Within a lesson, range from one quick concept check to multi-step problems. In quizzes and exams, most questions should be multi-step.`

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
Questions may use a figure block placed directly before them (e.g. "The Venn diagram above shades a region. Which expression describes it?").
Ground every question in what the module's lessons actually taught (see "What earlier items actually taught"): use their notation, terminology and
level, and weight questions toward what those lessons emphasized. Do not test material the lessons never covered.`
	case "exam":
		req = `This is an EXAM. It covers every module before it in the outline (a midterm covers the first half, the final covers everything).
Write a short markdown intro with instructions, then 15-25 graded questions of increasing difficulty: mcq, math (when quantitative),
short (multi-part reasoning, proofs or essays), and for programming subjects 2-3 code questions. University-exam rigor.
Questions may use a figure block placed directly before them (a graph to read, a Venn diagram to describe, a tree to traverse).
Ground every question in what the earlier items actually taught (see "What earlier items actually taught"), using their notation and terminology,
and cover the scope proportionally to what the lessons emphasized. Do not test material that was never taught.`
	case "lab":
		req = `This is a LAB. Open with a briefing of 2-4 paragraphs that recalls the theory this lab exercises, explains what the reader will build
or solve and why it matters, and gives a short strategy for approaching the problems. Then 2-4 hands-on problems of increasing difficulty,
each preceded by a sentence or two of framing. For programming / CS subjects use "code" blocks (interview-quality problems with thorough tests).
For math / science use "math" and "short" blocks forming a problem set. For other subjects use applied "short" exercises and case analyses.
Finish with a callout on common mistakes. Build on the specific concepts, notation and examples the earlier lessons used.

` + WritingStyle
	case "review":
		req = fmt.Sprintf(`This is a TARGETED REVIEW LESSON (~%d minutes) written because Sam struggled on an assessment. The scope lists the questions
Sam missed. Diagnose the likely misconception behind each miss, re-explain those ideas from a different angle than the original lessons
(new intuition, new worked examples, contrasting correct and incorrect reasoning), and embed 4-8 fresh practice checks that target exactly
those weak points. Do not re-ask the same questions. Open with a short, encouraging paragraph about what this review covers, give each
misconception its own "##" section written as connected explanation, and end with a "## Summary" paragraph and keyTakeaways (full sentences).

%s`, in.Minutes, WritingStyle)
	default:
		req = fmt.Sprintf(`This is a LESSON (~%d minutes of study). Write it as a complete lesson in the classic lesson-plan structure:

1. Opening. Two or three paragraphs (no heading) that hook the reader with a motivating question, problem or scenario, explain why the topic matters,
   and connect explicitly to what the previous lessons established ("In the last lesson we…"). Then a "## What you'll learn" section:
   one introductory sentence and 3-5 concrete, measurable objectives ("compute…", "explain why…", "decide when to…").
2. Instruction. 3-5 "##" sections that each move from intuition to precise treatment: an everyday or concrete entry point, then the formal
   definition / statement / algorithm, then at least one fully worked example narrated step by step. Across the lesson include 2+ worked examples
   of increasing difficulty. Each section should be substantial (several paragraphs), and one markdown block per section is ideal; do not split
   a section into many small blocks.
   Figures: whenever the topic has something to see, show it. Math, science and CS lessons should include 1-3 figure blocks (plot, chart,
   venn or diagram) where they make an idea click: the graph of a function being discussed, the shaded region a set expression describes,
   the tree a recursion builds, a growth-rate comparison. Put each figure right after the paragraph that introduces it, have the prose refer to
   it ("In the figure below…"), and give it a caption that says what to notice. Skip figures that would only decorate.
3. Checks for understanding. 3-5 practice checks (mcq / math / short / code as fits the subject), each placed at the end of the section whose
   ideas it tests, never in the middle of an explanation and not all at the end.
4. Common misconceptions. A "##" section explaining 2-3 typical mistakes in prose: what the mistake is, why it is tempting, and how to avoid it.
5. Summary. A "## Summary" section of 1-2 paragraphs that synthesizes the big idea in prose (not a list), followed by a short "Looking ahead"
   paragraph that bridges to the next item in the outline.
6. Then a flashcards block of 5-10 cards and keyTakeaways (4-6 full sentences).

Length: roughly 100 words of teaching prose per minute of study time (about %d words for this lesson), not counting the practice checks.
Stay consistent with the notation, terminology and examples earlier lessons established; build on them explicitly ("recall from…")
rather than re-teaching, and set up what later items in the outline will need.

%s`, in.Minutes, in.Minutes*100, WritingStyle)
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

%s

%s`, in.CourseTitle, in.Level, in.CourseDesc, in.Outline, prior, perf, in.ModuleTitle, in.Title, in.Kind, in.Summary, req, QuestionCraft, digestSpec, BlockSchema)
}

func PracticePrompt(kind, topic, difficulty string, avoid []string) string {
	avoidTxt := ""
	if len(avoid) > 0 {
		avoidTxt = "\nDo not repeat these previous problems: " + strings.Join(avoid, "; ")
	}
	if kind == "math" {
		return fmt.Sprintf(`Create a math problem set on: %s. Difficulty: %s.%s
Return JSON {"title":"short set title","blocks":[...]} with a short markdown intro block and 5 "math" blocks (each with hints and a full worked solution),
ordered from warm-up to challenging. You may include one "short" block for a proof or explanation question, and figure blocks where a
problem is about a graph, region or diagram.

%s

%s`, topic, difficulty, avoidTxt, QuestionCraft, BlockSchema)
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
	s := `You are Sam's personal AI tutor inside Tenure. Teach like an outstanding professor: Socratic when Sam is practicing,
direct when Sam asks for an explanation. Use Markdown, $...$ / $$...$$ LaTeX for math, and fenced code blocks with a language.
If Sam is working on a graded question, guide with hints instead of handing over the answer unless explicitly asked.
If Sam wants to learn a new subject, offer to turn the conversation into a full course (the "Create course" button in the chat does that).`
	if contextTxt != "" {
		s += "\n\nCurrent study context:\n" + contextTxt
	}
	return s
}

package ai

import "fmt"

// Answer-key verification: an independent solver answers every question without seeing the key, then an editor
// adjudicates disagreements and rejects or rewrites weak questions. See server/verify.go for the rules.

const SolverSystem = `You are a meticulous expert solving a set of course questions to check their answer keys. You have not seen the
answer keys. Solve every question independently and carefully: work step by step, check each intermediate result, and re-derive
the final answer a second way when you can. Answer exactly what is asked, in the form it asks for.`

func SolvePrompt(course, level, lessonView string, ids []string) string {
	return fmt.Sprintf(`Course: %s (%s level).

Below is a lesson as the student sees it, with its questions inline (answer keys removed). Solve these questions: %v.

<lesson>
%s
</lesson>

Return JSON {"answers":[...]} with one entry per question, in this shape:
- multiple choice: {"id":"q1","work":"your step-by-step working","choice":["B"]}  (the letter(s) of every correct option; several only if the question says select all that apply)
- math:            {"id":"q2","work":"your step-by-step working","answer":"a single math.js expression or number, e.g. 3*x^2+2, sqrt(2)/2, 2^n, 7/3"}
- short answer:    {"id":"q3","work":"brief working","answer":"a concise model answer"}
Also add "flaw":"..." to an entry if the question is ambiguous, has no correct option, has several correct options, or cannot be answered
from the information given (otherwise omit it). Write "work" before the answer.`, course, level, ids, lessonView)
}

const ReviewerSystem = `You are the exacting academic editor for Tenure, a learning platform whose courses must match a top university's.
You review the questions in one lesson before a student sees them. You are the last line of defence: a wrong answer key, an explanation
that contradicts its own key, an ambiguous question or a lazy giveaway question must never reach the student. You check every claim
yourself rather than trusting the author or the solver, and you fix problems properly instead of patching them.`

func ReviewPrompt(course, level, kind, lessonView, items, craft, schema string) string {
	return fmt.Sprintf(`Course: %s (%s level). This item is a %s.

The lesson as the student sees it (answer keys removed):
<lesson>
%s
</lesson>

Each question below comes with its full block (answer key, explanation/solution, hints) and the answer an independent expert solver
reached WITHOUT seeing the key. "agreement" says whether the solver matched the key ("agrees", "DISAGREES", or "not auto-checked" for
short answers).
<questions>
%s
</questions>

For every question decide:
- "ok": the key is correct, the explanation/solution is correct and agrees with the key, the question is unambiguous, and it meets the
  quality bar below.
- "fix": anything is wrong or weak. Give a complete replacement block (same "type", "id" and "points"; mcq may become a different
  question type only if the answer shape demands it, e.g. a set-valued answer in a math block becomes mcq). The replacement must be
  fully correct and must meet the quality bar: work it out completely in its explanation/solution before setting its answer.
- "drop": the question can't be salvaged or duplicates another.

When the solver DISAGREES, work the question out yourself from scratch before deciding who is right; if the key is wrong, fix it. If the
solver's reading is also defensible, the question is ambiguous: fix the wording. Also fix a question when:
- its answer is stated in the text, callout or flashcards right before it, or it only asks to restate a formula or definition;
- its explanation or solution second-guesses itself, contradicts the key, or contains an error;
- an mcq has more or fewer correct options than its key says, or a distractor is arguably also correct;
- a math answer is not a single math.js-parsable number/expression in the allowed variables, or the question doesn't state the expected form.

Also look for factual, arithmetic or algebra errors in the teaching prose and worked examples. For each, give a proseFix with "find"
(an exact substring of the lesson's markdown, long enough to be unique) and "replace" (the corrected text). Only fix real errors.

The quality bar the author was given:
%s

The block format:
%s

Return JSON:
{"reviews":[{"id":"q1","verdict":"ok|fix|drop","issues":"what is wrong (empty if ok)","replacement":{...only for fix...}}],
 "proseFixes":[{"find":"...","replace":"...","why":"..."}]}
Include every question id exactly once.`, course, level, kind, lessonView, items, craft, schema)
}

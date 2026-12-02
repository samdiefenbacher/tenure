<div align="center">

# Tenure

**A self-hosted learning platform that writes its own college-grade courses.**

[![CI](https://img.shields.io/github/actions/workflow/status/samdiefenbacher/tenure/ci.yml?branch=main&style=for-the-badge&logo=githubactions&logoColor=white&label=CI)](https://github.com/samdiefenbacher/tenure/actions/workflows/ci.yml)
[![Railway ready](https://img.shields.io/badge/Railway-ready-0B0D0E?style=for-the-badge&logo=railway&logoColor=white)](#deploy-to-railway)
[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-FF3E00?style=for-the-badge&logo=svelte&logoColor=white)](https://svelte.dev)
[![Postgres](https://img.shields.io/badge/Postgres-17-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org)

[![Claude](https://img.shields.io/badge/Claude-Opus_5.5-D97757?style=flat-square&logo=anthropic&logoColor=white)](https://www.anthropic.com/claude)
[![OpenAI](https://img.shields.io/badge/OpenAI-GPT--5_%2F_Codex-412991?style=flat-square)](https://platform.openai.com)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-v4-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![Docker](https://img.shields.io/badge/Docker-multi--stage-2496ED?style=flat-square&logo=docker&logoColor=white)](Dockerfile)
[![Code runner](https://img.shields.io/badge/runs-Python_·_JS_·_Go_·_C%2B%2B_·_Java-555?style=flat-square)](#code-runner-security)
[![Last commit](https://img.shields.io/github/last-commit/samdiefenbacher/tenure?style=flat-square)](https://github.com/samdiefenbacher/tenure/commits/main)

</div>

Describe anything you want to learn, from discrete math to system design interviews. Claude (or OpenAI's GPT/Codex models)
designs a university-style syllabus and writes every lesson, lab, quiz and exam. Tenure grades your work and keeps a transcript with a GPA.

It's a single Go binary with the Svelte frontend embedded, backed by Postgres.

> **🚄 Railway-ready.** The repo ships with a production `Dockerfile` and a `railway.json` that sets up the build, health check and restart policy.
> Migrations run on boot, and the image bundles every code-runner toolchain. Add a Postgres database, set two variables and it's live.
> See [Deploy to Railway](#deploy-to-railway).

---

## Features

### Courses from a prompt
- **Syllabus first.** The AI produces modules of lessons and labs, with a quiz ending each module, a midterm halfway through and a final exam at the end. Choose a level (beginner to advanced) and a length (short, semester or deep dive).
- **Lessons written on demand.** Each item is written the first time you open it, or you can write the whole course in the background.
- **Extend any course.** Ask for more modules ("three modules on advanced topics and a capstone") and they're appended without repeating what's there.
- **Turn a chat into a course.** Any tutor conversation can become a course.

### Courses that build on themselves
Lessons aren't written in isolation:
- **Digests.** Every lesson records what it actually taught: definitions, notation, worked examples and skills. Later items are written from those digests plus the full syllabus, so they reuse your notation and build on earlier examples instead of re-teaching them.
- **Assessments test what was taught.** Before a quiz is written, the lessons it covers are written first, and an exam first writes everything before it. Questions are then grounded in what those lessons actually covered.
- **Adaptive.** Your scores and the exact questions you missed (with your wrong answers) feed into later lessons and assessments, which reinforce and re-test weak spots.
- **Review lessons.** After a quiz or exam, **Review what I missed** inserts a targeted review lesson that diagnoses each mistake and adds fresh practice.

### Real practice, really checked
- **Every answer key is independently verified.** After an item is written, a separate solver works every multiple-choice, math and
  short-answer question without seeing the key. An editor pass then reviews each question with its key and the blind answer: it fixes
  wrong keys, explanations that contradict themselves, ambiguous wording and "giveaway" questions whose answer was just stated above them,
  and corrects errors in the worked examples. Anything it changes, or any disagreement it waves through, has to survive a second blind solve
  (math answers are compared for numeric equivalence on the server), or the question is removed. Lessons written before this existed are checked
  the first time they're opened.
- **Question types:** multiple choice, math, short answer, coding problems and flashcards, mixed into the lessons.
- **Figures:** lessons include real graphics where they help: function plots (with shaded areas, points and vectors), bar/line/scatter charts,
  Venn diagrams with shaded regions, and Mermaid diagrams for graphs, trees, flowcharts and state machines.
- **Math answers are checked for equivalence,** not string matching: `2x+2`, `2(x+1)` and `x*2 + 2` are all accepted. Input uses a proper math editor (MathLive).
- **Short answers are graded by the AI** against a rubric, with partial credit and feedback.
- **Code runs for real.** A server-side runner handles Python, JavaScript, Go, C++ and Java, with visible and hidden test cases. Generated tests are checked against a reference solution before you see them, and hidden tests never reach the browser.
- **Code Lab and Math Lab** generate standalone problem sets on any topic and difficulty, and keep a history of what you've solved.

### Grades, transcript and GPA
- Each course is graded from its **quizzes (40%)**, **midterm (25%)** and **final exam (35%)**. If a course has no midterm, the other weights are scaled up.
- **One submission per quiz and exam.** Once it's graded, it's closed: your answers and feedback stay visible, but there's no retake and no regenerating it.
- **Letter grades** use the standard scale (A at 93%+, A- at 90%, B+ at 87%, and so on).
- **The grade becomes final** once every quiz and exam has been taken.
- **GPA:** finished courses roll up into a credit-weighted 4.0 GPA. Credits scale with course length. The **Transcript** page lists every course with its grade.

### Built for actually studying
- **Lesson navigator.** A minimap scrollbar on the right of every lesson shows:
  - each section and question;
  - which questions you've answered and how you did;
  - where you are, and how far you've read.

  Drag it to jump around, use the section index next to it, or press `[` / `]` to move between sections.
- **Bookmarks.** Press `B`, or the bookmark button in the index, to bookmark your spot. Bookmarks show as markers on the scrollbar and in a list, and you can jump to or remove them.
- **Reset reading progress.** If you scrolled further than you actually read, the reset button next to "% read" pulls the furthest-read mark back to where you are. Scroll to the top first to reset it to zero.
- **Picks up where you left off.** Your reading position is saved as you go, so reopening a lesson takes you back to the same spot.
- **Progress tracking:**
  - a progress bar at the top of every course;
  - per-module progress, plus "% read" on lessons you've started;
  - day streaks and an activity heatmap.
- **Ask about this & notes.** Every section of a lesson has *Ask about this* and *Note* buttons. Both open one panel that slides out right under that section, with two tabs:
  - **Ask:** a tutor thread that sees the section and the rest of the lesson.
  - **Notes:** your own notes, with Markdown and math.

  Select text first to quote it. Sections show "2 replies" / "1 note" when you come back. Asking isn't offered on graded quizzes and exams, but notes are.
- **Notes page.** Every note in one place, grouped by course and lesson, with search, inline editing and one-click **Markdown export**.
- **Tutor chat.** Streaming chat with Claude or GPT. It knows which course and lesson you're on.
- **⌘K / Ctrl+K** jumps to any page, course or lesson.

### Operable
- **Error log.** Failed generations, chat errors, server errors and panics go to stderr and to an `error_log` table, with the model's full raw output attached. Browse it in **Settings → Error log**.
- **Settings.** API keys and model names can be changed at runtime, without a redeploy.

---

## Stack

| Layer | Tech |
| --- | --- |
| Server | Go 1.25, [chi](https://github.com/go-chi/chi), [pgx](https://github.com/jackc/pgx). One binary with the built frontend embedded via `go:embed` |
| Database | Postgres. Migrations are embedded and run automatically on boot |
| Frontend | Svelte 5, Vite, Tailwind CSS v4, CodeMirror 6, MathLive, KaTeX, math.js, Phosphor icons |
| AI | [Anthropic Go SDK](https://github.com/anthropics/anthropic-sdk-go) (`claude-opus-5-5` by default) and the OpenAI Responses API (`gpt-5` by default) |
| Code runner | Python 3, Node.js, Go, g++ and OpenJDK 17, all installed in the runtime image |
| Deploy | Railway: Dockerfile build, Railway Postgres, health check on `/api/health` |

---

## Getting started

### Run locally

You need Go 1.25+, Node 22+ and Docker (for Postgres).

```bash
git clone https://github.com/samdiefenbacher/tenure.git
cd tenure

docker compose up -d                              # Postgres on :5432 (user/password/db: lms)
cd web && npm install && npm run build && cd ..   # build the frontend into web/dist
go run .                                          # http://localhost:8080
```

Open the app, go to **Settings** and paste an Anthropic and/or OpenAI API key. An orientation course is seeded on first boot.

For frontend hot reload, run `npm run dev` in `web/`. It serves on port 5173 and proxies `/api` to the Go server on `:8080`.

Locally, code submissions run with whatever toolchains are on your `PATH`, and **Settings** shows which ones were found. The sandboxing described below only applies on Linux.

### Deploy to Railway

Tenure is Railway-ready out of the box. There's no build configuration to write:
- `railway.json` selects the Dockerfile builder, sets the `/api/health` health check and restarts on failure.
- The `Dockerfile` builds the frontend, compiles the Go binary and produces a runtime image with Python, Node.js, Go, g++ and Java for the code runner.
- Database migrations run automatically on every boot.

Steps:

1. Create a Railway project and add a **Postgres** database.
2. Add a service from this repo. `railway.json` tells Railway to build with the `Dockerfile` and use `/api/health` as the health check.
3. Set the service's variables:
   - `DATABASE_URL` = `${{Postgres.DATABASE_URL}}`
   - `APP_PASSWORD` = a long, random password
   - optionally `ANTHROPIC_API_KEY` and/or `OPENAI_API_KEY` (you can also paste keys in Settings later)
4. Generate a domain and log in.

If `APP_PASSWORD` is missing on Railway, the app **locks itself** and refuses all requests rather than running open to the internet.

---

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `DATABASE_URL` | `postgres://lms:lms@localhost:5432/lms?sslmode=disable` | Postgres connection string |
| `APP_PASSWORD` | *(none)* | Login password. Required in production |
| `SESSION_SECRET` | derived from the password | HMAC key for the session cookie |
| `ANTHROPIC_API_KEY` | *(none)* | Claude API key |
| `OPENAI_API_KEY` | *(none)* | OpenAI API key, used for GPT/Codex |
| `CLAUDE_MODEL` | `claude-opus-5-5` | Claude model id |
| `OPENAI_MODEL` | `gpt-5` | OpenAI model id (any model your key can use, including Codex models) |
| `PORT` | `8080` | HTTP port |

Keys and models saved in **Settings** are stored in Postgres and take precedence over environment variables. If only one provider has a key, everything uses that provider.

---

## How it works

```
prompt ──► outline (modules, lessons, labs, quizzes, midterm, final)
               │
               ▼  each item, in course order
        writeLesson(item)
          ├─ quiz/exam? first write every lesson it covers
          ├─ prompt = syllabus + digests of earlier items + your results and misses
          ├─ model returns JSON content blocks + a "digest"
          ├─ code blocks: run the reference solution to verify and fill in test outputs
          └─ store content + digest (hidden tests stripped before reaching the browser)
```

- **Lesson content** is a list of typed JSON blocks (`markdown`, `callout`, `flashcards`, `mcq`, `math`, `short`, `code`). The schema the model must follow is in `internal/ai/prompts.go`.
- **Structured output:** the server asks for JSON and gives it one retry with the parse error if the reply is malformed. Every failure is logged with the raw output.
- **Grading:**
  - MCQ and math answers are checked in the browser; math uses numeric sampling with math.js.
  - Short answers are graded by the model.
  - Code is graded by the server-side runner against all tests, hidden ones included.
- **Course grades** are computed on demand from first attempts (`internal/store/grades.go`), so changing the grading policy needs no data migration.

---

## Code runner security

In the container the server runs as root and runs every submission as the unprivileged `nobody` user. Each submission gets:
- a scrubbed environment, with no API keys and no `DATABASE_URL`;
- its own process group;
- CPU, process-count and file-size limits;
- a wall-clock timeout;
- a throwaway working directory.

That's appropriate for a single-user, password-protected app. It is **not** a hardened multi-tenant sandbox, and submissions have network access. Don't expose the runner to untrusted users.

---

## Tests

CI runs on every push and pull request (`.github/workflows/ci.yml`) in three jobs:

| Job | What it checks |
| --- | --- |
| **Go** | `gofmt`, `go vet`, then `go test -race` against a real Postgres. Code runner tests run Python, JavaScript, Go, C++ and Java programs, plus compile errors, runtime errors, timeouts and a scrubbed environment. Auth tests cover sessions, forged/expired cookies and production lock. API tests drive the HTTP server end to end: login, hidden-test stripping, reading position, grading and transcript. There are also unit tests for JSON extraction, prompts and the grading math. |
| **Web** | Unit tests for the math equivalence checker (`npm test`, Node's built-in test runner), then a production build. |
| **Docker** | Builds the production image and runs `scripts/smoke.sh` against it. The smoke test checks health, auth, the seeded course, the SPA, every toolchain, that submissions run as `nobody`, that secrets stay out of their environment and `/proc/1/environ`, and that infinite loops are killed. It also checks that a production container without a password stays locked. |

Run them locally:

```bash
docker compose up -d
LMS_TEST_DATABASE_URL=postgres://lms:lms@localhost:5432/lms?sslmode=disable go test ./...   # DB tests skip without this variable
cd web && npm test
```

---

## Project layout

```
main.go                     entrypoint and config
Dockerfile, railway.json    production image (app + toolchains) and Railway config
internal/
  ai/                       Claude + OpenAI providers, JSON extraction, prompts and the content block schema
  auth/                     single-user password auth (HMAC-signed session cookie)
  runner/                   compile/run/test for Python, JavaScript, Go, C++ and Java; Linux sandboxing
  server/                   HTTP API, course/lesson generation, curriculum context, chat (SSE), labs, error log, seed course
  store/                    Postgres queries, embedded migrations, grading and transcript
web/
  src/pages/                Dashboard, Course, Lesson, Transcript, Chat, Code/Math Lab, Settings
  src/components/           sidebar, command palette, progress tracker, lesson rail, grade card, question blocks
  src/lib/                  API client, router, markdown + KaTeX rendering, math equivalence checker
```

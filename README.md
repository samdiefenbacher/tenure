# Sam's LMS

A personal learning platform that rivals college courses: tell it what you want to learn and Claude or Codex/GPT designs a full
syllabus (lessons, labs, quizzes, a midterm and a final) and writes every lesson on demand.

- **Courses from a prompt.** Outline first, then each lesson is written the first time you open it, or all at once in the background.
- **Real practice.** Inline checks in every lesson, math answers checked for *symbolic equivalence*, free-response answers graded by AI against a rubric.
- **Coding interview prep.** A server-side runner for Python, JavaScript, Go, C++ and Java with visible and hidden tests. Generated tests are verified against a reference solution before you see them.
- **Code Lab and Math Lab.** Generate problems on any topic and difficulty, and keep a solved history.
- **Tutor chat.** Streaming chat with Claude or GPT. Inside a lesson it already knows what you're studying. Any conversation can be turned into a course.
- **Courses that build on themselves.** Each lesson records a *digest* of what it actually taught (concepts, notation, examples). Later lessons are written from those digests plus the full syllabus, so they reuse your notation and build on specific examples. Quizzes and exams first write any lessons they cover and then test what was actually taught. Your quiz and exam misses feed into later items, and a failed assessment can spawn a targeted **review lesson**. "Write all" goes strictly in order.
- **Error log.** Every failed generation, chat or server error is written to Railway's logs and to an `error_log` table with the model's raw output attached. Browse it in **Settings → Error log**.
- **Lesson navigator.** A minimap scrollbar on the right shows every section and question, where you are, and how far you've read; drag it to scrub, or press `[` / `]` to jump between sections. Your reading position is saved, and reopening a lesson picks up where you left off.
- **Grades and GPA.** Courses are graded from quizzes (40%), the midterm (25%) and the final (35%) using first attempts, and finished courses roll up into a credit-weighted GPA on the Transcript page.
- **Progress tracking.** Course progress ring, per-module bars, quiz averages, streaks and an activity heatmap.

## Stack

| Layer | Tech |
| --- | --- |
| Server | Go 1.25, chi, pgx, single binary with the frontend embedded |
| Database | Postgres (migrations run automatically on boot) |
| Frontend | Svelte 5 + Vite + Tailwind v4, WebGL aurora background, CodeMirror 6, MathLive, KaTeX, math.js |
| AI | Anthropic Go SDK (`claude-opus-5-5` by default) and the OpenAI Responses API (`gpt-5` by default) |
| Deploy | Railway: Dockerfile build + Railway Postgres |

## Run locally

```bash
docker compose up -d              # Postgres on :5432
cd web && npm install && npm run build && cd ..
go run .                          # http://localhost:8080
```

For frontend hot reload, run `npm run dev` in `web/` (port 5173, proxies `/api` to :8080).

## Configuration

| Variable | Purpose |
| --- | --- |
| `DATABASE_URL` | Postgres connection string (Railway sets this through a reference variable) |
| `APP_PASSWORD` | Password for the login screen. **Set this in production.** |
| `SESSION_SECRET` | Optional HMAC secret for session cookies (derived from the password if unset) |
| `ANTHROPIC_API_KEY` | Claude API key (or paste it in Settings) |
| `OPENAI_API_KEY` | OpenAI key for Codex/GPT (or paste it in Settings) |
| `CLAUDE_MODEL` / `OPENAI_MODEL` | Model overrides (also editable in Settings) |

Keys saved in **Settings** are stored in Postgres and take precedence over the environment variables.

## Tests

`LMS_TEST_DATABASE_URL=postgres://lms:lms@localhost:5432/lms?sslmode=disable go test ./...` runs an integration test of the curriculum context (digests, performance, review insertion) against a real Postgres.

## Code runner security

In the container the server runs as root and runs every submission as `nobody`. Each submission gets a scrubbed environment (no API keys, no
`DATABASE_URL`), CPU/process/file-size rlimits, a wall-clock timeout and a throwaway directory. That's appropriate for a single-user,
password-protected app. It is **not** a hardened multi-tenant sandbox, and submissions still have network access.

## Layout

```
main.go                  entrypoint and config
internal/store           Postgres schema and queries
internal/ai              Claude + OpenAI providers, prompts and the content block schema
internal/runner          compile/run/test for 5 languages
internal/server          HTTP API, course/lesson generation, chat SSE, seed course
web/                     Svelte app (embedded into the binary from web/dist)
```

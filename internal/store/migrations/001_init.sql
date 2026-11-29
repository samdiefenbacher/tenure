CREATE TABLE IF NOT EXISTS courses (
    id          BIGSERIAL PRIMARY KEY,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    subject     TEXT NOT NULL DEFAULT '',
    level       TEXT NOT NULL DEFAULT 'intermediate',
    emoji       TEXT NOT NULL DEFAULT '📘',
    hue         INT  NOT NULL DEFAULT 260,
    prompt      TEXT NOT NULL DEFAULT '',
    provider    TEXT NOT NULL DEFAULT 'claude',
    status      TEXT NOT NULL DEFAULT 'ready', -- generating | ready | error
    error       TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS modules (
    id        BIGSERIAL PRIMARY KEY,
    course_id BIGINT NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    position  INT NOT NULL,
    title     TEXT NOT NULL,
    summary   TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS modules_course_idx ON modules(course_id, position);

CREATE TABLE IF NOT EXISTS lessons (
    id         BIGSERIAL PRIMARY KEY,
    module_id  BIGINT NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    course_id  BIGINT NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    position   INT NOT NULL,
    title      TEXT NOT NULL,
    kind       TEXT NOT NULL DEFAULT 'lesson', -- lesson | lab | quiz | exam
    summary    TEXT NOT NULL DEFAULT '',
    minutes    INT NOT NULL DEFAULT 20,
    content    JSONB,
    gen_status TEXT NOT NULL DEFAULT 'pending', -- pending | generating | ready | error
    gen_error  TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS lessons_module_idx ON lessons(module_id, position);
CREATE INDEX IF NOT EXISTS lessons_course_idx ON lessons(course_id);

CREATE TABLE IF NOT EXISTS lesson_progress (
    lesson_id  BIGINT PRIMARY KEY REFERENCES lessons(id) ON DELETE CASCADE,
    status     TEXT NOT NULL DEFAULT 'in_progress', -- in_progress | completed
    best_score REAL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS attempts (
    id         BIGSERIAL PRIMARY KEY,
    lesson_id  BIGINT NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    score      REAL NOT NULL,
    max_score  REAL NOT NULL,
    answers    JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS attempts_lesson_idx ON attempts(lesson_id, created_at DESC);

CREATE TABLE IF NOT EXISTS activity (
    id         BIGSERIAL PRIMARY KEY,
    kind       TEXT NOT NULL,
    ref_id     BIGINT,
    label      TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS activity_time_idx ON activity(created_at DESC);

CREATE TABLE IF NOT EXISTS chat_threads (
    id         BIGSERIAL PRIMARY KEY,
    title      TEXT NOT NULL DEFAULT 'New chat',
    provider   TEXT NOT NULL DEFAULT 'claude',
    course_id  BIGINT REFERENCES courses(id) ON DELETE SET NULL,
    lesson_id  BIGINT REFERENCES lessons(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS chat_messages (
    id         BIGSERIAL PRIMARY KEY,
    thread_id  BIGINT NOT NULL REFERENCES chat_threads(id) ON DELETE CASCADE,
    role       TEXT NOT NULL, -- user | assistant
    content    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS chat_messages_thread_idx ON chat_messages(thread_id, id);

CREATE TABLE IF NOT EXISTS practice_items (
    id         BIGSERIAL PRIMARY KEY,
    kind       TEXT NOT NULL, -- code | math
    topic      TEXT NOT NULL,
    difficulty TEXT NOT NULL DEFAULT 'medium',
    title      TEXT NOT NULL DEFAULT '',
    content    JSONB NOT NULL,
    solved     BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

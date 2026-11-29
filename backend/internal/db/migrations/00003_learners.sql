-- Contas de aprendiz: todo dado do aprendiz passa a ter dono. Não há dados de
-- aprendiz em produção (o progresso do autor entra pela importação do SQLite),
-- então as tabelas sem dono são recriadas em vez de migradas.

-- +goose Up
CREATE TABLE learner (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE CHECK (email = lower(btrim(email)) AND email <> ''),
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'learner' CHECK (role IN ('learner', 'admin')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    email_verified_at TIMESTAMPTZ
);

CREATE TABLE session (
    token_hash BYTEA PRIMARY KEY,
    learner_id UUID NOT NULL REFERENCES learner (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    user_agent TEXT NOT NULL DEFAULT ''
);

CREATE INDEX session_learner ON session (learner_id);

DROP TABLE xp_event;
DROP TABLE favorite;
DROP TABLE quiz_attempt_answer;
DROP TABLE quiz_attempt;
DROP TABLE last_activity;
DROP TABLE lesson_completion;

CREATE TABLE lesson_completion (
    learner_id UUID NOT NULL REFERENCES learner (id) ON DELETE CASCADE,
    lesson_id TEXT NOT NULL,
    completed_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (learner_id, lesson_id)
);

CREATE TABLE last_activity (
    learner_id UUID PRIMARY KEY REFERENCES learner (id) ON DELETE CASCADE,
    trail_id TEXT NOT NULL,
    course_id TEXT NOT NULL,
    module_id TEXT NOT NULL,
    lesson_id TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE quiz_attempt (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    learner_id UUID NOT NULL REFERENCES learner (id) ON DELETE CASCADE,
    quiz_id TEXT NOT NULL,
    lesson_id TEXT NOT NULL,
    correct BIGINT NOT NULL,
    total BIGINT NOT NULL,
    pass BIGINT NOT NULL,
    passed BOOLEAN NOT NULL,
    submitted_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX quiz_attempt_quiz ON quiz_attempt (learner_id, quiz_id, id);

CREATE TABLE quiz_attempt_answer (
    attempt_id BIGINT NOT NULL REFERENCES quiz_attempt (id) ON DELETE CASCADE,
    question_id TEXT NOT NULL,
    chosen_option_id TEXT NOT NULL,
    correct_option_id TEXT NOT NULL,
    is_correct BOOLEAN NOT NULL,
    PRIMARY KEY (attempt_id, question_id)
);

CREATE TABLE favorite (
    learner_id UUID NOT NULL REFERENCES learner (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('lesson', 'library', 'glossary', 'timeline')),
    item_id TEXT NOT NULL,
    added_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (learner_id, kind, item_id)
);

CREATE TABLE xp_event (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    learner_id UUID NOT NULL REFERENCES learner (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('lesson', 'quiz')),
    source_id TEXT NOT NULL,
    attempt_id BIGINT REFERENCES quiz_attempt (id) ON DELETE CASCADE,
    xp BIGINT NOT NULL CHECK (xp > 0),
    created_at TIMESTAMPTZ NOT NULL,
    CHECK ((kind = 'lesson') = (attempt_id IS NULL))
);

CREATE UNIQUE INDEX xp_event_lesson ON xp_event (learner_id, source_id) WHERE kind = 'lesson';
CREATE UNIQUE INDEX xp_event_attempt ON xp_event (attempt_id) WHERE attempt_id IS NOT NULL;
CREATE INDEX xp_event_quiz ON xp_event (learner_id, source_id) WHERE kind = 'quiz';

-- +goose Down
DROP TABLE xp_event;
DROP TABLE favorite;
DROP TABLE quiz_attempt_answer;
DROP TABLE quiz_attempt;
DROP TABLE last_activity;
DROP TABLE lesson_completion;
DROP TABLE session;
DROP TABLE learner;

CREATE TABLE lesson_completion (
    lesson_id TEXT PRIMARY KEY,
    completed_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE last_activity (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    trail_id TEXT NOT NULL,
    course_id TEXT NOT NULL,
    module_id TEXT NOT NULL,
    lesson_id TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE quiz_attempt (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    quiz_id TEXT NOT NULL,
    lesson_id TEXT NOT NULL,
    correct BIGINT NOT NULL,
    total BIGINT NOT NULL,
    pass BIGINT NOT NULL,
    passed BOOLEAN NOT NULL,
    submitted_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX quiz_attempt_quiz ON quiz_attempt (quiz_id, id);

CREATE TABLE quiz_attempt_answer (
    attempt_id BIGINT NOT NULL REFERENCES quiz_attempt (id) ON DELETE CASCADE,
    question_id TEXT NOT NULL,
    chosen_option_id TEXT NOT NULL,
    correct_option_id TEXT NOT NULL,
    is_correct BOOLEAN NOT NULL,
    PRIMARY KEY (attempt_id, question_id)
);

CREATE TABLE favorite (
    kind TEXT NOT NULL CHECK (kind IN ('lesson', 'library', 'glossary', 'timeline')),
    item_id TEXT NOT NULL,
    added_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (kind, item_id)
);

CREATE TABLE xp_event (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('lesson', 'quiz')),
    source_id TEXT NOT NULL,
    attempt_id BIGINT REFERENCES quiz_attempt (id),
    xp BIGINT NOT NULL CHECK (xp > 0),
    created_at TIMESTAMPTZ NOT NULL,
    CHECK ((kind = 'lesson') = (attempt_id IS NULL))
);

CREATE UNIQUE INDEX xp_event_lesson ON xp_event (source_id) WHERE kind = 'lesson';
CREATE UNIQUE INDEX xp_event_attempt ON xp_event (attempt_id) WHERE attempt_id IS NOT NULL;
CREATE INDEX xp_event_quiz ON xp_event (source_id) WHERE kind = 'quiz';

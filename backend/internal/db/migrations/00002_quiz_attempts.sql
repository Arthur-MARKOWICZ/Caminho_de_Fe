-- +goose Up
CREATE TABLE quiz_attempt (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    quiz_id TEXT NOT NULL,
    lesson_id TEXT NOT NULL,
    correct INTEGER NOT NULL,
    total INTEGER NOT NULL,
    pass INTEGER NOT NULL,
    passed INTEGER NOT NULL CHECK (passed IN (0, 1)),
    submitted_at TEXT NOT NULL
);

CREATE INDEX quiz_attempt_quiz ON quiz_attempt (quiz_id, id);

CREATE TABLE quiz_attempt_answer (
    attempt_id INTEGER NOT NULL REFERENCES quiz_attempt (id) ON DELETE CASCADE,
    question_id TEXT NOT NULL,
    chosen_option_id TEXT NOT NULL,
    correct_option_id TEXT NOT NULL,
    is_correct INTEGER NOT NULL CHECK (is_correct IN (0, 1)),
    PRIMARY KEY (attempt_id, question_id)
);

-- +goose Down
DROP TABLE quiz_attempt_answer;
DROP INDEX quiz_attempt_quiz;
DROP TABLE quiz_attempt;

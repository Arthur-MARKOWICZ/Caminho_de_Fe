-- +goose Up
CREATE TABLE lesson_completion (
    lesson_id TEXT PRIMARY KEY,
    completed_at TEXT NOT NULL
);

CREATE TABLE last_activity (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    trail_id TEXT NOT NULL,
    course_id TEXT NOT NULL,
    module_id TEXT NOT NULL,
    lesson_id TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- +goose Down
DROP TABLE last_activity;
DROP TABLE lesson_completion;

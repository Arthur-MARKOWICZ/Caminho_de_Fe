-- +goose Up
CREATE TABLE favorite (
    kind TEXT NOT NULL CHECK (kind IN ('lesson', 'library', 'glossary', 'timeline')),
    item_id TEXT NOT NULL,
    added_at TEXT NOT NULL,
    PRIMARY KEY (kind, item_id)
);

CREATE TABLE xp_event (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    kind TEXT NOT NULL CHECK (kind IN ('lesson', 'quiz')),
    source_id TEXT NOT NULL,
    attempt_id INTEGER REFERENCES quiz_attempt (id),
    xp INTEGER NOT NULL CHECK (xp > 0),
    created_at TEXT NOT NULL,
    CHECK ((kind = 'lesson') = (attempt_id IS NULL))
);

CREATE UNIQUE INDEX xp_event_lesson ON xp_event (source_id) WHERE kind = 'lesson';
CREATE UNIQUE INDEX xp_event_attempt ON xp_event (attempt_id) WHERE attempt_id IS NOT NULL;
CREATE INDEX xp_event_quiz ON xp_event (source_id) WHERE kind = 'quiz';

-- Backfill: credit progress recorded before XP existed, with the same rules.
INSERT INTO xp_event (kind, source_id, attempt_id, xp, created_at)
SELECT 'lesson', lesson_id, NULL, 30, completed_at
FROM lesson_completion;

INSERT INTO xp_event (kind, source_id, attempt_id, xp, created_at)
SELECT 'quiz', quiz_id, id, pct - prev, submitted_at
FROM (
    SELECT id, quiz_id, submitted_at, pct,
        COALESCE(MAX(pct) OVER (
            PARTITION BY quiz_id ORDER BY id
            ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING
        ), 0) AS prev
    FROM (
        SELECT id, quiz_id, submitted_at, (200 * correct + total) / (2 * total) AS pct
        FROM quiz_attempt
    )
)
WHERE pct > prev;

-- +goose Down
DROP INDEX xp_event_quiz;
DROP INDEX xp_event_attempt;
DROP INDEX xp_event_lesson;
DROP TABLE xp_event;
DROP TABLE favorite;

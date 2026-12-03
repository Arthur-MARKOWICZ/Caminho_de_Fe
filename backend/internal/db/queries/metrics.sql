-- Agregados de uso para `server metrics`. Nenhuma query devolve id de conta:
-- learner_id só aparece dentro de COUNT(...) ou de uma subconsulta.

-- name: ActiveLearnersPerDay :many
SELECT day::date AS day, COUNT(DISTINCT learner_id)::bigint AS learners
FROM (
    SELECT learner_id, (completed_at AT TIME ZONE 'UTC')::date AS day
    FROM lesson_completion WHERE completed_at >= $1
    UNION ALL
    SELECT learner_id, (submitted_at AT TIME ZONE 'UTC')::date AS day
    FROM quiz_attempt WHERE submitted_at >= $1
) events
GROUP BY day
ORDER BY day DESC;

-- name: LessonCompletionCounts :many
SELECT lesson_id, COUNT(*)::bigint AS learners
FROM lesson_completion
GROUP BY lesson_id;

-- $1 é um JSON [{"lesson":"id","trail":"id"}, ...] com a trilha de cada lição
-- do catálogo; devolve, por trilha, quantos aprendizes concluíram exatamente
-- `done` lições dela (lições fora do mapa são ignoradas).
-- name: TrailCompletionHistogram :many
WITH lesson_trail AS (
    SELECT e->>'lesson' AS lesson_id, e->>'trail' AS trail_id
    FROM jsonb_array_elements($1::text::jsonb) AS e
), per_learner AS (
    SELECT lt.trail_id, lc.learner_id, COUNT(*) AS done
    FROM lesson_completion lc
    JOIN lesson_trail lt ON lt.lesson_id = lc.lesson_id
    GROUP BY lt.trail_id, lc.learner_id
)
SELECT trail_id::text AS trail_id, done::bigint AS done, COUNT(*)::bigint AS learners
FROM per_learner
GROUP BY trail_id, done
ORDER BY trail_id, done;

-- name: QuizQuestionErrors :many
SELECT a.question_id, q.quiz_id,
       COUNT(*)::bigint AS answers,
       COUNT(*) FILTER (WHERE NOT a.is_correct)::bigint AS wrong
FROM quiz_attempt_answer a
JOIN quiz_attempt q ON q.id = a.attempt_id
GROUP BY a.question_id, q.quiz_id;

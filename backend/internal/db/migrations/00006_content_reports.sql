-- Reportes de erro em conteúdo publicado. O alvo (kind, item_id) não tem chave
-- estrangeira: o conteúdo mora no pacote. learner_id é nulo para visitantes e
-- quando a conta é apagada: o reporte editorial continua útil.

-- +goose Up
CREATE TABLE content_report (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('lesson', 'library', 'glossary', 'timeline', 'quiz')),
    item_id TEXT NOT NULL CHECK (item_id <> ''),
    problem TEXT NOT NULL CHECK (problem IN ('doctrinal', 'historical', 'typo', 'other')),
    body TEXT NOT NULL CHECK (btrim(body) <> '' AND char_length(body) <= 2000),
    contact_email TEXT CHECK (contact_email IS NULL OR (contact_email <> '' AND char_length(contact_email) <= 254)),
    learner_id UUID REFERENCES learner (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX content_report_recent ON content_report (id DESC);

-- +goose Down
DROP TABLE content_report;

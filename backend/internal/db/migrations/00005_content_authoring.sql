-- Autoria de conteúdo (02f): a versão ganha estado editorial, autor, canal,
-- versão-base e nota. O item continua sendo o documento; o rascunho é uma
-- versão. "Despublicado" é do item (published_version_id nulo).

-- +goose Up
ALTER TABLE content_version
    ADD COLUMN state TEXT,
    ADD COLUMN author_id UUID REFERENCES learner (id) ON DELETE SET NULL,
    ADD COLUMN channel TEXT,
    ADD COLUMN base_version_id BIGINT REFERENCES content_version (id) ON DELETE SET NULL,
    ADD COLUMN note TEXT NOT NULL DEFAULT '';

-- A versão apontada pelo item é a publicada; as demais ficam substituídas.
UPDATE content_version v SET state = CASE
    WHEN EXISTS (SELECT 1 FROM content_item i WHERE i.published_version_id = v.id)
        THEN 'published' ELSE 'superseded' END;

ALTER TABLE content_version
    ALTER COLUMN state SET NOT NULL,
    ALTER COLUMN state SET DEFAULT 'superseded',
    ADD CONSTRAINT content_version_state_check
        CHECK (state IN ('draft', 'in_review', 'published', 'superseded')),
    ADD CONSTRAINT content_version_channel_check
        CHECK (channel IS NULL OR channel IN ('session'));

-- 'api' é a escrita pela API admin; seed e replace seguem valendo.
ALTER TABLE content_version DROP CONSTRAINT content_version_origin_check;
ALTER TABLE content_version
    ADD CONSTRAINT content_version_origin_check
        CHECK (origin IN ('seed', 'replace', 'api'));

-- No máximo um rascunho/em revisão e uma publicada por item.
CREATE UNIQUE INDEX content_version_one_open
    ON content_version (path) WHERE state IN ('draft', 'in_review');
CREATE UNIQUE INDEX content_version_one_published
    ON content_version (path) WHERE state = 'published';

-- +goose Down
DROP INDEX content_version_one_published;
DROP INDEX content_version_one_open;

-- Sem o estado, rascunhos e itens em revisão seriam lidos como versões
-- reais: saem. O texto que veio pela API vira 'replace'.
UPDATE content_item i SET published_version_id = NULL
    WHERE published_version_id IN (SELECT id FROM content_version WHERE state IN ('draft', 'in_review'));
DELETE FROM content_version WHERE state IN ('draft', 'in_review');
DELETE FROM content_item i WHERE NOT EXISTS (SELECT 1 FROM content_version v WHERE v.path = i.path);
UPDATE content_version SET origin = 'replace' WHERE origin = 'api';

ALTER TABLE content_version DROP CONSTRAINT content_version_origin_check;
ALTER TABLE content_version
    ADD CONSTRAINT content_version_origin_check CHECK (origin IN ('seed', 'replace'));

ALTER TABLE content_version
    DROP CONSTRAINT content_version_channel_check,
    DROP CONSTRAINT content_version_state_check,
    DROP COLUMN note,
    DROP COLUMN base_version_id,
    DROP COLUMN channel,
    DROP COLUMN author_id,
    DROP COLUMN state;

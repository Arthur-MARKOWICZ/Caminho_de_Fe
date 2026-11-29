-- Conteúdo educacional no PostgreSQL (issue 02e). Cada documento do pacote é
-- um item identificado pelo caminho no pacote (lessons/a-biblia.md,
-- catalog.yaml, ...). Cada versão guarda o texto exato do arquivo; o item
-- aponta para a versão publicada, que é a que o público vê.

-- +goose Up
CREATE TABLE content_item (
    path TEXT PRIMARY KEY,
    published_version_id BIGINT,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE content_version (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    path TEXT NOT NULL REFERENCES content_item (path) ON DELETE CASCADE,
    body TEXT NOT NULL,
    -- Ampliado pela API de escrita (02f) numa migração própria.
    origin TEXT NOT NULL CHECK (origin IN ('seed', 'replace')),
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (path, id)
);

CREATE INDEX content_version_path ON content_version (path, id);

-- A versão publicada tem de ser do próprio item. Com published_version_id
-- NULL (item despublicado) a FK não se aplica.
ALTER TABLE content_item
    ADD CONSTRAINT content_item_published_version
    FOREIGN KEY (path, published_version_id) REFERENCES content_version (path, id);

-- +goose Down
ALTER TABLE content_item DROP CONSTRAINT content_item_published_version;
DROP TABLE content_version;
DROP TABLE content_item;

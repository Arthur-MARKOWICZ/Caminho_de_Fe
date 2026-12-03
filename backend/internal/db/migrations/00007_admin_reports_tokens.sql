-- Triagem de reportes (estado e nota) e tokens de agente (hash SHA-256, escopo,
-- validade, revogação). Os canais de auditoria e de versão passam a admitir
-- `token <uuid>`, além de `session`.

-- +goose Up
ALTER TABLE content_report
    ADD COLUMN state TEXT NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'resolved', 'dismissed')),
    ADD COLUMN note TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 1000),
    ADD COLUMN state_changed_at TIMESTAMPTZ,
    ADD COLUMN state_changed_by UUID REFERENCES learner (id) ON DELETE SET NULL;

CREATE INDEX content_report_state ON content_report (state, id DESC);

CREATE TABLE agent_token (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES learner (id) ON DELETE CASCADE,
    name TEXT NOT NULL CHECK (btrim(name) <> '' AND char_length(name) <= 80),
    token_hash BYTEA NOT NULL UNIQUE,
    -- Início do token (cdf_ + 4 caracteres), só para reconhecê-lo na lista.
    token_prefix TEXT NOT NULL,
    scope TEXT NOT NULL CHECK (scope IN ('content_draft')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    last_used_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ
);

CREATE INDEX agent_token_owner ON agent_token (owner_id, created_at DESC);

ALTER TABLE admin_audit DROP CONSTRAINT admin_audit_channel_check;
ALTER TABLE admin_audit ADD CONSTRAINT admin_audit_channel_check
    CHECK (channel = 'session' OR channel ~ '^token [0-9a-f-]{36}$');

ALTER TABLE content_version DROP CONSTRAINT content_version_channel_check;
ALTER TABLE content_version ADD CONSTRAINT content_version_channel_check
    CHECK (channel IS NULL OR channel = 'session' OR channel ~ '^token [0-9a-f-]{36}$');

-- +goose Down
ALTER TABLE content_version DROP CONSTRAINT content_version_channel_check;
UPDATE content_version SET channel = 'session' WHERE channel LIKE 'token %';
ALTER TABLE content_version ADD CONSTRAINT content_version_channel_check
    CHECK (channel IS NULL OR channel IN ('session'));

ALTER TABLE admin_audit DROP CONSTRAINT admin_audit_channel_check;
UPDATE admin_audit SET channel = 'session' WHERE channel LIKE 'token %';
ALTER TABLE admin_audit ADD CONSTRAINT admin_audit_channel_check
    CHECK (channel IN ('session'));

DROP TABLE agent_token;

DROP INDEX content_report_state;
ALTER TABLE content_report
    DROP COLUMN state_changed_by,
    DROP COLUMN state_changed_at,
    DROP COLUMN note,
    DROP COLUMN state;

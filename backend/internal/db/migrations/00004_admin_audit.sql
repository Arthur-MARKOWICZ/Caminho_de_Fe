-- Auditoria administrativa: um registro por ação, gravado na transação da ação.
-- actor_id não tem chave estrangeira de propósito: o registro sobrevive à
-- exclusão da conta autora (ou do alvo).

-- +goose Up
CREATE TABLE admin_audit (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_id UUID NOT NULL,
    channel TEXT NOT NULL CHECK (channel IN ('session')),
    action TEXT NOT NULL CHECK (action <> ''),
    target_type TEXT NOT NULL,
    target_id TEXT NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX admin_audit_recent ON admin_audit (id DESC);
CREATE INDEX admin_audit_action ON admin_audit (action, id DESC);
CREATE INDEX admin_audit_actor ON admin_audit (actor_id, id DESC);

-- +goose Down
DROP TABLE admin_audit;

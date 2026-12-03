// Package audit registra as ações administrativas. O registro é gravado pela
// própria ação, dentro da transação dela (não por middleware depois da
// resposta), de modo que ação e registro persistem juntos ou não persistem.
package audit

import (
	"context"
	"errors"
	"fmt"

	"caminho-de-fe/backend/internal/db"

	"github.com/google/uuid"
)

// Channel é por onde a ação chegou: a sessão humana ("session") ou um token de
// agente ("token <id>"). Os dois formatos valem na CHECK de admin_audit.
type Channel string

const ChannelSession Channel = "session"

// ChannelToken é o canal de uma escrita feita pelo token de agente id.
func ChannelToken(id uuid.UUID) Channel { return Channel("token " + id.String()) }

// Actor é quem executa a ação: a conta e o canal. O handler do grupo admin o
// põe no context com WithActor; Record o lê com ActorFrom.
type Actor struct {
	Account uuid.UUID
	Channel Channel
}

type actorKey struct{}

// WithActor devolve um context que carrega o autor da ação.
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, a)
}

// ActorFrom lê o autor do context.
func ActorFrom(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorKey{}).(Actor)
	return a, ok && a.Account != uuid.Nil && a.Channel != ""
}

// ErrNoActor indica que o context não carrega o autor da ação.
var ErrNoActor = errors.New("auditoria: context sem autor")

// Entry descreve a ação. Summary é um texto curto, sem dado sensível.
type Entry struct {
	Action     string // ex.: "account.promote"
	TargetType string // ex.: "account"
	TargetID   string
	Summary    string
}

// Record grava um registro de auditoria usando tx, a transação da própria
// ação (*sql.Tx), de modo que ação e registro são atômicos. O autor (conta e
// canal) vem do context; sem autor, ou sem Action, devolve erro e a ação deve
// ser desfeita pelo chamador.
//
// Uso (grupo 3, contas):
//
//	tx, _ := sqlDB.BeginTx(ctx, nil)
//	defer tx.Rollback()
//	// ... altera o estado usando tx ...
//	err = audit.Record(ctx, tx, audit.Entry{Action: "account.promote", TargetType: "account", TargetID: id.String()})
//	// ... tx.Commit()
func Record(ctx context.Context, tx db.DBTX, e Entry) error {
	actor, ok := ActorFrom(ctx)
	if !ok {
		return ErrNoActor
	}
	if e.Action == "" {
		return errors.New("auditoria: ação vazia")
	}
	err := db.New(tx).InsertAdminAudit(ctx, db.InsertAdminAuditParams{
		ActorID:    actor.Account,
		Channel:    string(actor.Channel),
		Action:     e.Action,
		TargetType: e.TargetType,
		TargetID:   e.TargetID,
		Summary:    e.Summary,
	})
	if err != nil {
		return fmt.Errorf("auditoria: gravar %s: %w", e.Action, err)
	}
	return nil
}

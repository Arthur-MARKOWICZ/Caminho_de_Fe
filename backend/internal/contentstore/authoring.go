package contentstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"caminho-de-fe/backend/internal/audit"
	"caminho-de-fe/backend/internal/db"

	"github.com/google/uuid"
)

// Erros tipados da autoria. A camada HTTP (grupo 5) os traduz: ErrConflict
// vira 409, ErrNotFound 404, ErrInvalidTransition `invalid_transition`.
var (
	ErrNotFound     = errors.New("content item or version not found")
	ErrConflict     = errors.New("content was changed by someone else")
	ErrInvalidPath  = errors.New("path is not a content package document")
	ErrNoteRequired = errors.New("a note is required to return an item")
	ErrNoActor      = errors.New("author is required")
)

// ConflictError diz em que versão o item está de fato: Base é a que o
// cliente informou (0 = item novo) e Current a mais recente (0 = item sem
// versões). Casa com ErrConflict.
type ConflictError struct {
	Path          string
	Base, Current int64
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("%s: base version %d, current %d", ErrConflict, e.Base, e.Current)
}

func (e *ConflictError) Is(target error) bool { return target == ErrConflict }

// Version é uma versão do texto de um item.
type Version struct {
	ID            int64
	Path          string
	Body          string
	Origin        string
	State         State // draft, in_review, published ou superseded
	AuthorID      *uuid.UUID
	Channel       string
	BaseVersionID *int64
	Note          string
	CreatedAt     time.Time
}

func versionFrom(id int64, path, body, origin, state string, author uuid.NullUUID, channel sql.NullString, base sql.NullInt64, note string, at time.Time) Version {
	v := Version{ID: id, Path: path, Body: body, Origin: origin, State: State(state), Channel: channel.String, Note: note, CreatedAt: at}
	if author.Valid {
		a := author.UUID
		v.AuthorID = &a
	}
	if base.Valid {
		b := base.Int64
		v.BaseVersionID = &b
	}
	return v
}

// Tx é uma transação de autoria. As operações travam o item (SELECT ... FOR
// UPDATE), checam a transição na máquina de estados e só então escrevem. O
// chamador (grupo 5) usa SQL() para gravar a auditoria na mesma transação.
type Tx struct {
	tx *sql.Tx
	q  *db.Queries
}

// SQL é a transação de banco, para audit.Record(ctx, tx.SQL(), ...).
func (t *Tx) SQL() *sql.Tx { return t.tx }

// WithTx roda fn numa transação; erro de fn desfaz tudo.
func (s *Store) WithTx(ctx context.Context, fn func(tx *Tx) error) error {
	sqlTx, err := s.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin content authoring: %w", err)
	}
	defer func() { _ = sqlTx.Rollback() }()
	if err := fn(&Tx{tx: sqlTx, q: s.q.WithTx(sqlTx)}); err != nil {
		return err
	}
	if err := sqlTx.Commit(); err != nil {
		return fmt.Errorf("commit content authoring: %w", err)
	}
	return nil
}

// SaveDraft cria o item (base == nil, o item não pode existir) ou salva uma
// edição (base = id da versão mais recente que o editor viu). Edição de item
// publicado ou despublicado abre um rascunho novo, sem tocar no que o público
// vê; edição de rascunho o substitui por outro (o antigo fica no histórico
// como superseded). Item em revisão recusa com invalid_transition. Base que
// não é a mais recente devolve *ConflictError e nada é gravado.
func (t *Tx) SaveDraft(ctx context.Context, actor audit.Actor, path, body string, base *int64) (Version, error) {
	return t.saveDraft(ctx, actor, path, body, base, "")
}

// Restore cria um rascunho com o texto de uma versão antiga do item. Nunca
// publica. base tem o mesmo papel que em SaveDraft.
func (t *Tx) Restore(ctx context.Context, actor audit.Actor, path string, versionID, base int64) (Version, error) {
	src, err := t.q.GetContentVersion(ctx, db.GetContentVersionParams{Path: path, ID: versionID})
	if errors.Is(err, sql.ErrNoRows) {
		return Version{}, ErrNotFound
	}
	if err != nil {
		return Version{}, fmt.Errorf("get version %d of %s: %w", versionID, path, err)
	}
	note := fmt.Sprintf("restaurada da versão %d", versionID)
	return t.saveDraft(ctx, actor, path, src.Body, &base, note)
}

func (t *Tx) saveDraft(ctx context.Context, actor audit.Actor, path, body string, base *int64, note string) (Version, error) {
	if actor.Account == uuid.Nil || actor.Channel == "" {
		return Version{}, ErrNoActor
	}
	if !IsPackagePath(path) {
		return Version{}, fmt.Errorf("%w: %s", ErrInvalidPath, path)
	}
	at := now()
	if _, err := t.q.InsertContentItemIfAbsent(ctx, db.InsertContentItemIfAbsentParams{Path: path, CreatedAt: at}); err != nil {
		return Version{}, fmt.Errorf("create item %s: %w", path, err)
	}
	item, err := t.q.LockContentItem(ctx, path)
	if err != nil {
		return Version{}, fmt.Errorf("lock item %s: %w", path, err)
	}

	var current int64
	latest, err := t.q.GetLatestContentVersion(ctx, path)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return Version{}, fmt.Errorf("latest version of %s: %w", path, err)
	default:
		current = latest.ID
	}
	var given int64
	if base != nil {
		given = *base
	}
	if given != current {
		return Version{}, &ConflictError{Path: path, Base: given, Current: current}
	}

	from, err := t.workingState(ctx, path, item.PublishedVersionID.Valid, current != 0)
	if err != nil {
		return Version{}, err
	}
	if _, err := Transition(from, ActionEdit); err != nil {
		return Version{}, err
	}
	if err := t.q.SupersedeOpenVersion(ctx, path); err != nil {
		return Version{}, fmt.Errorf("supersede draft of %s: %w", path, err)
	}
	var baseVersion sql.NullInt64
	if current != 0 {
		baseVersion = sql.NullInt64{Int64: current, Valid: true}
	}
	id, err := t.q.InsertAuthoredVersion(ctx, db.InsertAuthoredVersionParams{
		Path:          path,
		Body:          body,
		AuthorID:      uuid.NullUUID{UUID: actor.Account, Valid: true},
		Channel:       sql.NullString{String: string(actor.Channel), Valid: true},
		BaseVersionID: baseVersion,
		Note:          note,
		CreatedAt:     at,
	})
	if err != nil {
		return Version{}, fmt.Errorf("insert draft of %s: %w", path, err)
	}
	return t.version(ctx, path, id)
}

// Submit envia o rascunho do item para revisão (draft -> in_review).
func (t *Tx) Submit(ctx context.Context, path string) (Version, error) {
	open, err := t.lockedOpen(ctx, path, ActionSubmit)
	if err != nil {
		return Version{}, err
	}
	if err := t.q.SetContentVersionState(ctx, db.SetContentVersionStateParams{ID: open.ID, State: string(StateInReview)}); err != nil {
		return Version{}, fmt.Errorf("submit %s: %w", path, err)
	}
	return t.version(ctx, path, open.ID)
}

// Return devolve o item em revisão ao rascunho com uma nota, que fica no
// histórico (in_review -> draft).
func (t *Tx) Return(ctx context.Context, path, note string) (Version, error) {
	note = strings.TrimSpace(note)
	if note == "" {
		return Version{}, ErrNoteRequired
	}
	open, err := t.lockedOpen(ctx, path, ActionReturn)
	if err != nil {
		return Version{}, err
	}
	if err := t.q.ReturnContentVersion(ctx, db.ReturnContentVersionParams{ID: open.ID, Note: note}); err != nil {
		return Version{}, fmt.Errorf("return %s: %w", path, err)
	}
	return t.version(ctx, path, open.ID)
}

// Publish torna a versão em revisão a publicada (in_review -> published), e a
// anterior vira superseded. Só a transição: a validação do pacote (grupo 5)
// roda antes, na mesma transação.
func (t *Tx) Publish(ctx context.Context, path string) (Version, error) {
	open, err := t.lockedOpen(ctx, path, ActionPublish)
	if err != nil {
		return Version{}, err
	}
	if err := publish(ctx, t.q, path, open.ID); err != nil {
		return Version{}, err
	}
	return t.version(ctx, path, open.ID)
}

// Unpublish tira o item do público (published -> unpublished). Um rascunho em
// andamento não impede. A versão fica no histórico.
func (t *Tx) Unpublish(ctx context.Context, path string) error {
	item, err := t.lockItem(ctx, path)
	if err != nil {
		return err
	}
	from := StateUnpublished
	if item.PublishedVersionID.Valid {
		from = StatePublished
	}
	if _, err := Transition(from, ActionUnpublish); err != nil {
		return err
	}
	return unpublish(ctx, t.q, path)
}

func (t *Tx) lockItem(ctx context.Context, path string) (db.ContentItem, error) {
	item, err := t.q.LockContentItem(ctx, path)
	if errors.Is(err, sql.ErrNoRows) {
		return item, ErrNotFound
	}
	if err != nil {
		return item, fmt.Errorf("lock item %s: %w", path, err)
	}
	return item, nil
}

// lockedOpen trava o item, confere a transição da ação a partir do estado de
// trabalho e devolve a versão em andamento.
func (t *Tx) lockedOpen(ctx context.Context, path string, action Action) (db.GetOpenContentVersionRow, error) {
	item, err := t.lockItem(ctx, path)
	if err != nil {
		return db.GetOpenContentVersionRow{}, err
	}
	from, err := t.workingState(ctx, path, item.PublishedVersionID.Valid, true)
	if err != nil {
		return db.GetOpenContentVersionRow{}, err
	}
	if _, err := Transition(from, action); err != nil {
		return db.GetOpenContentVersionRow{}, err
	}
	open, err := t.q.GetOpenContentVersion(ctx, path)
	if err != nil {
		return open, fmt.Errorf("open version of %s: %w", path, err)
	}
	return open, nil
}

// workingState é o estado de trabalho do item: o da versão em andamento, ou,
// sem ela, publicado/despublicado (ou nenhum, para item sem versões).
func (t *Tx) workingState(ctx context.Context, path string, hasPublished, hasVersions bool) (State, error) {
	open, err := t.q.GetOpenContentVersion(ctx, path)
	switch {
	case err == nil:
		return State(open.State), nil
	case !errors.Is(err, sql.ErrNoRows):
		return StateNone, fmt.Errorf("open version of %s: %w", path, err)
	case hasPublished:
		return StatePublished, nil
	case hasVersions:
		return StateUnpublished, nil
	}
	return StateNone, nil
}

func (t *Tx) version(ctx context.Context, path string, id int64) (Version, error) {
	return getVersion(ctx, t.q, path, id)
}

func getVersion(ctx context.Context, q *db.Queries, path string, id int64) (Version, error) {
	r, err := q.GetContentVersion(ctx, db.GetContentVersionParams{Path: path, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Version{}, ErrNotFound
	}
	if err != nil {
		return Version{}, fmt.Errorf("get version %d of %s: %w", id, path, err)
	}
	return versionFrom(r.ID, r.Path, r.Body, r.Origin, r.State, r.AuthorID, r.Channel, r.BaseVersionID, r.Note, r.CreatedAt), nil
}

// ItemSummary é uma linha das listas do CMS: o estado do item e, se houver,
// a versão em andamento.
type ItemSummary struct {
	Path               string
	State              State // draft, in_review, published ou unpublished
	PublishedVersionID *int64
	OpenVersionID      *int64
	AuthorID           *uuid.UUID
	Channel            string
	UpdatedAt          time.Time // da versão em andamento, ou criação do item
}

// ListItems devolve todos os itens por caminho. A fila "em revisão" é este
// resultado filtrado por State == StateInReview e ordenado por UpdatedAt.
func (s *Store) ListItems(ctx context.Context) ([]ItemSummary, error) {
	rows, err := s.q.ListContentItemSummaries(ctx)
	if err != nil {
		return nil, fmt.Errorf("list content items: %w", err)
	}
	out := make([]ItemSummary, 0, len(rows))
	for _, r := range rows {
		it := ItemSummary{Path: r.Path, State: StateUnpublished, Channel: r.OpenChannel.String, UpdatedAt: r.CreatedAt}
		if r.PublishedVersionID.Valid {
			v := r.PublishedVersionID.Int64
			it.PublishedVersionID = &v
			it.State = StatePublished
		}
		if r.OpenVersionID.Valid {
			v := r.OpenVersionID.Int64
			it.OpenVersionID = &v
			it.State = State(r.OpenState.String)
			it.UpdatedAt = r.OpenCreatedAt.Time
			if r.OpenAuthorID.Valid {
				a := r.OpenAuthorID.UUID
				it.AuthorID = &a
			}
		}
		out = append(out, it)
	}
	return out, nil
}

// History devolve as versões do item, da mais nova para a mais antiga, com
// autor, canal, nota e data.
func (s *Store) History(ctx context.Context, path string) ([]Version, error) {
	if _, err := s.q.GetContentItem(ctx, path); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get item %s: %w", path, err)
	}
	rows, err := s.q.ListContentVersionHistory(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("history of %s: %w", path, err)
	}
	out := make([]Version, 0, len(rows))
	for _, r := range rows {
		out = append(out, versionFrom(r.ID, r.Path, r.Body, r.Origin, r.State, r.AuthorID, r.Channel, r.BaseVersionID, r.Note, r.CreatedAt))
	}
	return out, nil
}

// GetVersion devolve uma versão do item.
func (s *Store) GetVersion(ctx context.Context, path string, id int64) (Version, error) {
	return getVersion(ctx, s.q, path, id)
}

// Compare devolve as duas versões do item e o diff de linhas de from para to.
func (s *Store) Compare(ctx context.Context, path string, fromID, toID int64) (Comparison, error) {
	from, err := s.GetVersion(ctx, path, fromID)
	if err != nil {
		return Comparison{}, err
	}
	to, err := s.GetVersion(ctx, path, toID)
	if err != nil {
		return Comparison{}, err
	}
	return Comparison{From: from, To: to, Lines: diffLines(from.Body, to.Body)}, nil
}

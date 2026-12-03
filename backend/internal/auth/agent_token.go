package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"caminho-de-fe/backend/internal/db"

	"github.com/google/uuid"
)

const (
	// TokenPrefix marca um token de agente e o distingue do token de sessão sem
	// consultar o banco (também ajuda scanners de segredos).
	TokenPrefix = "cdf_"
	// ScopeContentDraft é o único escopo: ler o conteúdo admin e escrever só rascunho.
	ScopeContentDraft = "content_draft"

	DefaultTokenDays = 90
	MaxTokenDays     = 365
	MaxTokenName     = 80
)

// ErrNoToken indica token desconhecido, vencido, revogado ou de dono que não é
// (mais) admin.
var ErrNoToken = errors.New("sem token válido")

// ErrInvalidToken indica nome ou validade fora dos limites.
var ErrInvalidToken = errors.New("token inválido")

// CredentialKind diz com o que a requisição se autenticou.
type CredentialKind int

const (
	CredentialSession CredentialKind = iota
	CredentialToken
)

// Credential é a credencial que Identify aceitou. Sem ela no context, a
// autenticação foi por sessão.
type Credential struct {
	Kind    CredentialKind
	TokenID uuid.UUID
	Scope   string
}

type credentialKey struct{}

// WithCredential devolve um context que carrega a credencial usada.
func WithCredential(ctx context.Context, c Credential) context.Context {
	return context.WithValue(ctx, credentialKey{}, c)
}

// CredentialFrom lê a credencial do context; sem ela, é uma sessão.
func CredentialFrom(ctx context.Context) Credential {
	c, _ := ctx.Value(credentialKey{}).(Credential)
	return c
}

// TokenAuthenticator é a fronteira da autenticação por token de agente.
type TokenAuthenticator interface {
	// AuthenticateToken devolve o dono e a credencial do token, ou ErrNoToken.
	AuthenticateToken(ctx context.Context, token string) (uuid.UUID, Credential, error)
}

// DBTokens autentica tokens guardados em agent_token (só o SHA-256 do texto).
type DBTokens struct {
	q   *db.Queries
	now func() time.Time
}

// NewDBTokens cria o TokenAuthenticator sobre o Postgres.
func NewDBTokens(q *db.Queries, opts ...func(*DBTokens)) *DBTokens {
	t := &DBTokens{q: q, now: time.Now}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// WithTokenClock troca o relógio de DBTokens (usado nos testes).
func WithTokenClock(now func() time.Time) func(*DBTokens) {
	return func(t *DBTokens) { t.now = now }
}

// AuthenticateToken valida o token e relê o papel do dono: quem deixou de ser
// admin, ou foi excluído, não autentica.
func (t *DBTokens) AuthenticateToken(ctx context.Context, token string) (uuid.UUID, Credential, error) {
	if !strings.HasPrefix(token, TokenPrefix) {
		return uuid.Nil, Credential{}, ErrNoToken
	}
	now := t.now().UTC().Truncate(time.Microsecond)
	row, err := t.q.AuthenticateAgentToken(ctx, db.AuthenticateAgentTokenParams{TokenHash: hashToken(token), Now: now})
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, Credential{}, ErrNoToken
	}
	if err != nil {
		return uuid.Nil, Credential{}, fmt.Errorf("ler token: %w", err)
	}
	owner, err := t.q.GetLearnerByID(ctx, row.OwnerID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, Credential{}, ErrNoToken
	}
	if err != nil {
		return uuid.Nil, Credential{}, fmt.Errorf("ler dono do token: %w", err)
	}
	if owner.Role != RoleAdmin {
		return uuid.Nil, Credential{}, ErrNoToken
	}
	return row.OwnerID, Credential{Kind: CredentialToken, TokenID: row.ID, Scope: row.Scope}, nil
}

// NewToken cria um token de agente para o dono e devolve o texto puro, que só
// existe aqui: o banco guarda o hash. days vazio (0) usa o padrão; fora de
// 1..MaxTokenDays, ou nome vazio ou longo, dá ErrInvalidToken. q pode ser
// db.New(tx), para gravar a auditoria na mesma transação.
func NewToken(ctx context.Context, q *db.Queries, owner uuid.UUID, name string, days int, now time.Time) (string, db.AgentToken, error) {
	name = strings.TrimSpace(name)
	if days == 0 {
		days = DefaultTokenDays
	}
	if name == "" || len([]rune(name)) > MaxTokenName || days < 1 || days > MaxTokenDays {
		return "", db.AgentToken{}, ErrInvalidToken
	}
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", db.AgentToken{}, fmt.Errorf("gerar token: %w", err)
	}
	plain := TokenPrefix + base64.RawURLEncoding.EncodeToString(raw)
	now = now.UTC().Truncate(time.Microsecond)
	row, err := q.InsertAgentToken(ctx, db.InsertAgentTokenParams{
		OwnerID: owner, Name: name, TokenHash: hashToken(plain), TokenPrefix: plain[:len(TokenPrefix)+4],
		Scope: ScopeContentDraft, CreatedAt: now, ExpiresAt: now.AddDate(0, 0, days),
	})
	if err != nil {
		return "", db.AgentToken{}, fmt.Errorf("gravar token: %w", err)
	}
	return plain, row, nil
}

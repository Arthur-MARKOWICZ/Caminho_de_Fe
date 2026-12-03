package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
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
	// SessionLifetime é a validade da sessão a partir da última renovação.
	SessionLifetime = 30 * 24 * time.Hour
	// RenewAfter é o tempo sem uso a partir do qual o uso renova a sessão.
	RenewAfter = 24 * time.Hour
	tokenBytes = 32
)

// ErrNoSession indica token ausente, desconhecido, expirado ou revogado.
var ErrNoSession = errors.New("sem sessão válida")

// SessionManager é a fronteira do mecanismo de sessão: trocar por JWT, por
// exemplo, só mexe numa implementação desta interface.
type SessionManager interface {
	// Issue cria uma sessão nova (token novo a cada chamada) e devolve o token.
	Issue(ctx context.Context, learner uuid.UUID, userAgent string) (token string, expiresAt time.Time, err error)
	// Authenticate devolve a conta dona do token, ou ErrNoSession.
	Authenticate(ctx context.Context, token string) (uuid.UUID, error)
	// Revoke encerra a sessão do token (idempotente).
	Revoke(ctx context.Context, token string) error
	// RevokeAll encerra todas as sessões da conta.
	RevokeAll(ctx context.Context, learner uuid.UUID) error
}

// DBSessions guarda sessões opacas na tabela session, só com o SHA-256 do token.
type DBSessions struct {
	q   *db.Queries
	now func() time.Time
}

// SessionOption ajusta DBSessions.
type SessionOption func(*DBSessions)

// WithClock troca o relógio (usado nos testes).
func WithClock(now func() time.Time) SessionOption {
	return func(s *DBSessions) { s.now = now }
}

// NewDBSessions cria o SessionManager sobre o Postgres.
func NewDBSessions(q *db.Queries, opts ...SessionOption) *DBSessions {
	s := &DBSessions{q: q, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s *DBSessions) Issue(ctx context.Context, learner uuid.UUID, userAgent string) (string, time.Time, error) {
	var token string
	// Sessão nunca começa com cdf_: esse prefixo é só dos tokens de agente.
	for token == "" || strings.HasPrefix(token, TokenPrefix) {
		raw := make([]byte, tokenBytes)
		if _, err := rand.Read(raw); err != nil {
			return "", time.Time{}, fmt.Errorf("gerar token: %w", err)
		}
		token = base64.RawURLEncoding.EncodeToString(raw)
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	expires := now.Add(SessionLifetime)
	if err := s.q.InsertSession(ctx, db.InsertSessionParams{
		TokenHash: hashToken(token),
		LearnerID: learner,
		CreatedAt: now,
		ExpiresAt: expires,
		UserAgent: truncate(userAgent, 255),
	}); err != nil {
		return "", time.Time{}, fmt.Errorf("gravar sessão: %w", err)
	}
	return token, expires, nil
}

func (s *DBSessions) Authenticate(ctx context.Context, token string) (uuid.UUID, error) {
	if token == "" {
		return uuid.Nil, ErrNoSession
	}
	hash := hashToken(token)
	row, err := s.q.GetSession(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrNoSession
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("ler sessão: %w", err)
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	if !row.ExpiresAt.After(now) {
		return uuid.Nil, ErrNoSession
	}
	if now.Sub(row.LastSeenAt) > RenewAfter {
		if err := s.q.RenewSession(ctx, db.RenewSessionParams{
			TokenHash:  hash,
			LastSeenAt: now,
			ExpiresAt:  now.Add(SessionLifetime),
		}); err != nil {
			return uuid.Nil, fmt.Errorf("renovar sessão: %w", err)
		}
	}
	return row.LearnerID, nil
}

func (s *DBSessions) Revoke(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	if err := s.q.DeleteSession(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("revogar sessão: %w", err)
	}
	return nil
}

func (s *DBSessions) RevokeAll(ctx context.Context, learner uuid.UUID) error {
	return RevokeAllTx(ctx, s.q, learner)
}

// RevokeAllTx é RevokeAll sobre as queries dadas (db.New(tx)), para a API admin
// revogar e auditar na mesma transação.
func RevokeAllTx(ctx context.Context, q *db.Queries, learner uuid.UUID) error {
	if err := q.DeleteLearnerSessions(ctx, learner); err != nil {
		return fmt.Errorf("revogar sessões: %w", err)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

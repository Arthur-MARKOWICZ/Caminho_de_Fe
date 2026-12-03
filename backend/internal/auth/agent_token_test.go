package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"caminho-de-fe/backend/internal/db"

	"github.com/google/uuid"
)

// newAdminToken promove a conta de testStore e emite um token pelo relógio clock.
func newAdminToken(t *testing.T, days int) (*DBTokens, *fakeClock, string, db.AgentToken, uuid.UUID) {
	t.Helper()
	q, sqlDB, owner := testStore(t)
	testSQL = sqlDB
	if _, err := sqlDB.Exec(`UPDATE learner SET role = 'admin' WHERE id = $1`, owner); err != nil {
		t.Fatal(err)
	}
	clock := &fakeClock{now: time.Now().UTC().Truncate(time.Microsecond)}
	plain, row, err := NewToken(ctx, q, owner, "agente", days, clock.now)
	if err != nil {
		t.Fatal(err)
	}
	return NewDBTokens(q, WithTokenClock(clock.Now)), clock, plain, row, owner
}

func TestNewTokenFormatAndStorage(t *testing.T) {
	_, _, plain, row, owner := newAdminToken(t, 0)
	if !strings.HasPrefix(plain, TokenPrefix) || len(plain) != len(TokenPrefix)+43 { // 32 bytes em base64url
		t.Errorf("token = %q", plain)
	}
	if row.OwnerID != owner || row.Scope != ScopeContentDraft || row.TokenPrefix != plain[:8] || row.ExpiresAt.Sub(row.CreatedAt) != DefaultTokenDays*24*time.Hour {
		t.Errorf("linha = %+v", row)
	}
	var n int
	if err := testSQL.QueryRow(`SELECT count(*) FROM agent_token t WHERE t::text LIKE '%' || $1 || '%'`, plain).Scan(&n); err != nil || n != 0 {
		t.Errorf("texto puro no banco: %d, %v", n, err)
	}
	if row.TokenHash == nil || string(row.TokenHash) != string(hashToken(plain)) {
		t.Error("o banco deve guardar o SHA-256 do token")
	}
}

func TestNewTokenValidation(t *testing.T) {
	q, _, owner := testStore(t)
	for name, c := range map[string]struct {
		name string
		days int
	}{"empty": {" ", 1}, "long": {strings.Repeat("a", 81), 1}, "days>365": {"x", 366}, "days<0": {"x", -1}} {
		if _, _, err := NewToken(ctx, q, owner, c.name, c.days, time.Now()); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: err = %v; want ErrInvalidToken", name, err)
		}
	}
	if _, _, err := NewToken(ctx, q, owner, strings.Repeat("é", 80), MaxTokenDays, time.Now()); err != nil {
		t.Errorf("limites válidos: %v", err)
	}
}

func TestAuthenticateTokenStates(t *testing.T) {
	tokens, clock, plain, row, owner := newAdminToken(t, 10)

	id, cred, err := tokens.AuthenticateToken(ctx, plain)
	if err != nil || id != owner || cred.Kind != CredentialToken || cred.TokenID != row.ID || cred.Scope != ScopeContentDraft {
		t.Fatalf("válido = %v, %+v, %v", id, cred, err)
	}
	for _, bad := range []string{"", "cdf_", plain + "x", "sem-prefixo", TokenPrefix + strings.Repeat("A", 43)} {
		if _, _, err := tokens.AuthenticateToken(ctx, bad); !errors.Is(err, ErrNoToken) {
			t.Errorf("%q: err = %v; want ErrNoToken", bad, err)
		}
	}

	// Último uso: grava no primeiro uso e no máximo uma vez por minuto.
	lastUsed := func() time.Time {
		var at time.Time
		if err := testSQL.QueryRow(`SELECT last_used_at FROM agent_token WHERE id = $1`, row.ID).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	first := lastUsed()
	if !first.Equal(clock.now) {
		t.Errorf("último uso = %v; want %v", first, clock.now)
	}
	clock.now = clock.now.Add(30 * time.Second)
	tokens.AuthenticateToken(ctx, plain)
	if got := lastUsed(); !got.Equal(first) {
		t.Errorf("uso a 30s regravou o último uso: %v", got)
	}
	clock.now = clock.now.Add(2 * time.Minute)
	tokens.AuthenticateToken(ctx, plain)
	if got := lastUsed(); !got.Equal(clock.now) {
		t.Errorf("uso depois de 2min = %v; want %v", got, clock.now)
	}

	// Dono rebaixado.
	if _, err := testSQL.Exec(`UPDATE learner SET role = 'learner' WHERE id = $1`, owner); err != nil {
		t.Fatal(err)
	}
	if _, _, err := tokens.AuthenticateToken(ctx, plain); !errors.Is(err, ErrNoToken) {
		t.Errorf("dono rebaixado: %v", err)
	}
	if _, err := testSQL.Exec(`UPDATE learner SET role = 'admin' WHERE id = $1`, owner); err != nil {
		t.Fatal(err)
	}

	// Vencido (o relógio passa da validade) e revogado.
	clock.now = clock.now.Add(11 * 24 * time.Hour)
	if _, _, err := tokens.AuthenticateToken(ctx, plain); !errors.Is(err, ErrNoToken) {
		t.Errorf("vencido: %v", err)
	}
	clock.now = clock.now.Add(-11 * 24 * time.Hour)
	if _, _, err := tokens.AuthenticateToken(ctx, plain); err != nil {
		t.Fatalf("de volta à validade: %v", err)
	}
	if _, err := testSQL.Exec(`UPDATE agent_token SET revoked_at = now() WHERE id = $1`, row.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := tokens.AuthenticateToken(ctx, plain); !errors.Is(err, ErrNoToken) {
		t.Errorf("revogado: %v", err)
	}

	// Dono excluído: o token some por cascata.
	if _, err := testSQL.Exec(`DELETE FROM learner WHERE id = $1`, owner); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := testSQL.QueryRow(`SELECT count(*) FROM agent_token`).Scan(&n); err != nil || n != 0 {
		t.Errorf("tokens depois de excluir o dono = %d, %v", n, err)
	}
	if _, _, err := tokens.AuthenticateToken(ctx, plain); !errors.Is(err, ErrNoToken) {
		t.Errorf("dono excluído: %v", err)
	}
}

func TestIdentifyRoutesTokensByPrefixAndHeaderOnly(t *testing.T) {
	q, sqlDB, owner := testStore(t)
	testSQL = sqlDB
	if _, err := sqlDB.Exec(`UPDATE learner SET role = 'admin' WHERE id = $1`, owner); err != nil {
		t.Fatal(err)
	}
	a := New(NewService(q), NewDBSessions(q), Config{})
	plain, row, err := NewToken(ctx, q, owner, "agente", 5, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	session, _, err := a.Sessions.Issue(ctx, owner, "")
	if err != nil {
		t.Fatal(err)
	}
	var seen Credential
	h := a.Identify(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = CredentialFrom(r.Context())
		if id, ok := LearnerFrom(r.Context()); ok {
			_, _ = w.Write([]byte(id.String()))
		}
	}))
	do := func(set func(*http.Request)) (string, Credential) {
		seen = Credential{}
		req := httptest.NewRequest("GET", "/", nil)
		set(req)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Body.String(), seen
	}

	if who, cred := do(func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+plain) }); who != owner.String() || cred.Kind != CredentialToken || cred.TokenID != row.ID {
		t.Errorf("token por Bearer: %q, %+v", who, cred)
	}
	if who, _ := do(func(r *http.Request) { r.AddCookie(&http.Cookie{Name: CookieName, Value: plain}) }); who != "" {
		t.Errorf("token em cookie autenticou como %q", who)
	}
	for name, set := range map[string]func(*http.Request){
		"session bearer": func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+session) },
		"session cookie": func(r *http.Request) { r.AddCookie(&http.Cookie{Name: CookieName, Value: session}) },
	} {
		if who, cred := do(set); who != owner.String() || cred.Kind != CredentialSession {
			t.Errorf("%s: %q, %+v", name, who, cred)
		}
	}
	if who, _ := do(func(r *http.Request) { r.Header.Set("Authorization", "Bearer cdf_errado") }); who != "" {
		t.Errorf("token desconhecido autenticou como %q", who)
	}
}

func TestIssuedSessionNeverLooksLikeAgentToken(t *testing.T) {
	s, _, _, id := newSessions(t)
	for i := 0; i < 50; i++ {
		tok, _, err := s.Issue(ctx, id, "")
		if err != nil || strings.HasPrefix(tok, TokenPrefix) {
			t.Fatalf("sessão %q, %v", tok, err)
		}
	}
}

func TestIdentifyWithoutTokensFailsClosed(t *testing.T) {
	a := &Auth{}
	h := a.Identify(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := LearnerFrom(r.Context()); ok {
			t.Error("cdf_ sem Tokens autenticou")
		}
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer cdf_qualquer")
	h.ServeHTTP(httptest.NewRecorder(), req)
}

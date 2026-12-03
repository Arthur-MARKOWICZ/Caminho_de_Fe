package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

// CookieName é o cookie da sessão (o contrato OpenAPI o chama de cookieAuth).
const CookieName = "session"

type ctxKey struct{}

// WithLearner devolve um context que carrega a conta autenticada.
func WithLearner(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// LearnerFrom lê do context a conta autenticada pelo middleware Identify.
func LearnerFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(ctxKey{}).(uuid.UUID)
	return id, ok && id != uuid.Nil
}

// Config reúne o que o pacote precisa saber do ambiente.
type Config struct {
	// InsecureCookie tira o atributo Secure (só desenvolvimento local, por flag explícita).
	InsecureCookie bool
	// AllowedOrigins são as Origin aceitas em métodos que alteram estado. Vazio:
	// aceita só a Origin cujo host é o do próprio pedido.
	AllowedOrigins []string
	// TrustedProxies são os peers cujo X-Forwarded-For vale. Vazio: nenhum.
	TrustedProxies []netip.Prefix
}

// Auth junta o que os handlers e o roteador usam.
type Auth struct {
	Service  *Service
	Sessions SessionManager
	Tokens   TokenAuthenticator
	Limits   Limits
	Config   Config
}

// New monta um Auth com limites padrão e loopback como proxy confiável.
func New(service *Service, sessions SessionManager, cfg Config) *Auth {
	return &Auth{Service: service, Sessions: sessions, Tokens: NewDBTokens(service.q), Limits: DefaultLimits(), Config: cfg}
}

// Token lê o token do cabeçalho Authorization: Bearer ou do cookie.
func Token(r *http.Request) string {
	tok, _ := tokenSource(r)
	return tok
}

// tokenSource é Token mais a origem: fromHeader é verdadeiro para o Bearer.
func tokenSource(r *http.Request) (tok string, fromHeader bool) {
	if h := r.Header.Get("Authorization"); h != "" {
		if scheme, tok, ok := strings.Cut(h, " "); ok && strings.EqualFold(scheme, "Bearer") {
			return strings.TrimSpace(tok), true
		}
		return "", true
	}
	if c, err := r.Cookie(CookieName); err == nil {
		return c.Value, false
	}
	return "", false
}

// SetSessionCookie grava o cookie HttpOnly, Secure e SameSite=Lax.
func (a *Auth) SetSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, Secure: !a.Config.InsecureCookie, SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie manda o navegador apagar o cookie.
func (a *Auth) ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: "", Path: "/", MaxAge: -1, Expires: time.Unix(0, 0),
		HttpOnly: true, Secure: !a.Config.InsecureCookie, SameSite: http.SameSiteLaxMode,
	})
}

// ClientIP é o endereço do cliente respeitando os proxies confiáveis.
func (a *Auth) ClientIP(r *http.Request) string { return ClientIP(r, a.Config.TrustedProxies) }

// Identify autentica o token, se houver, e põe a conta no context. Não recusa
// ninguém: rotas públicas continuam públicas. Falha de banco vira 500. Um
// Bearer com o prefixo cdf_ é um token de agente (a conta é a do dono e o
// Credential vai no context); token de agente nunca vale em cookie.
func (a *Auth) Identify(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok, fromHeader := tokenSource(r)
		switch {
		case tok == "":
		case strings.HasPrefix(tok, TokenPrefix):
			if !fromHeader || a.Tokens == nil {
				break
			}
			id, cred, err := a.Tokens.AuthenticateToken(r.Context(), tok)
			switch err {
			case nil:
				r = r.WithContext(WithCredential(WithLearner(r.Context(), id), cred))
			case ErrNoToken:
			default:
				WriteError(w, http.StatusInternalServerError, "internal_error")
				return
			}
		default:
			id, err := a.Sessions.Authenticate(r.Context(), tok)
			switch err {
			case nil:
				r = r.WithContext(WithLearner(r.Context(), id))
			case ErrNoSession:
			default:
				WriteError(w, http.StatusInternalServerError, "internal_error")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Require responde 401 auth_required quando Identify não achou conta.
func (a *Auth) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := LearnerFrom(r.Context()); !ok {
			WriteError(w, http.StatusUnauthorized, "auth_required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// CheckOrigin recusa (403 forbidden) pedidos que alteram estado com uma Origin
// que não é a da aplicação. Sem Origin (curl, Bearer) o pedido passa.
func (a *Auth) CheckOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if origin := r.Header.Get("Origin"); origin != "" && !a.originAllowed(origin, r) {
				WriteError(w, http.StatusForbidden, "forbidden")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (a *Auth) originAllowed(origin string, r *http.Request) bool {
	if len(a.Config.AllowedOrigins) > 0 {
		for _, o := range a.Config.AllowedOrigins {
			if strings.EqualFold(strings.TrimRight(o, "/"), origin) {
				return true
			}
		}
		return false
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
}

// WriteError escreve o corpo de erro padrão da API.
func WriteError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}

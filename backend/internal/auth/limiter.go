package auth

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// Limiter decide se mais uma tentativa de uma chave (IP, e-mail) é permitida.
// A implementação em memória vale para um processo só; outra pode substituí-la.
type Limiter interface {
	Allow(key string) bool
}

// MemoryLimiter é um token bucket em memória: cada chave tem até Limit
// tentativas, reabastecidas por igual ao longo de Window.
type MemoryLimiter struct {
	limit  float64
	window time.Duration
	now    func() time.Time

	mu        sync.Mutex
	buckets   map[string]*bucket
	lastSweep time.Time
}

type bucket struct {
	tokens float64
	at     time.Time
}

// NewMemoryLimiter cria um limitador de limit tentativas por window.
func NewMemoryLimiter(limit int, window time.Duration) *MemoryLimiter {
	return NewMemoryLimiterWithClock(limit, window, time.Now)
}

// NewMemoryLimiterWithClock é NewMemoryLimiter com relógio injetável (testes).
func NewMemoryLimiterWithClock(limit int, window time.Duration, now func() time.Time) *MemoryLimiter {
	return &MemoryLimiter{limit: float64(limit), window: window, now: now, buckets: make(map[string]*bucket), lastSweep: now()}
}

// Allow consome uma tentativa de key e informa se ainda havia saldo.
func (l *MemoryLimiter) Allow(key string) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweep(now)
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.limit, at: now}
		l.buckets[key] = b
	}
	b.tokens = min(l.limit, b.tokens+float64(now.Sub(b.at))/float64(l.window)*l.limit)
	b.at = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// sweep descarta chaves ociosas (já reabastecidas por inteiro), no máximo uma
// vez por janela, para a tabela não crescer sem limite.
func (l *MemoryLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < l.window {
		return
	}
	l.lastSweep = now
	for k, b := range l.buckets {
		if now.Sub(b.at) >= l.window {
			delete(l.buckets, k)
		}
	}
}

// Limits reúne os limitadores de cada ponto sensível. Um campo nil não limita.
type Limits struct {
	LoginIP, LoginEmail       Limiter
	RegisterIP, RegisterEmail Limiter
	QuizIP                    Limiter
	ReportIP                  Limiter
	// MutateIP limita POST/PUT/DELETE sob /api/v1 (inclui admin), por IP.
	MutateIP Limiter
}

// DefaultLimits são os limites iniciais (ajustáveis sem mudar as specs).
func DefaultLimits() Limits {
	return Limits{
		LoginIP:       NewMemoryLimiter(20, 15*time.Minute),
		LoginEmail:    NewMemoryLimiter(10, 15*time.Minute),
		RegisterIP:    NewMemoryLimiter(10, time.Hour),
		RegisterEmail: NewMemoryLimiter(5, time.Hour),
		QuizIP:        NewMemoryLimiter(60, time.Minute),
		ReportIP:      NewMemoryLimiter(5, time.Hour),
		MutateIP:      NewMemoryLimiter(120, time.Minute),
	}
}

// LoopbackProxies é a lista padrão de proxies confiáveis (o Caddy local).
func LoopbackProxies() []netip.Prefix {
	return []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("::1/128")}
}

// ClientIP devolve o endereço do cliente. X-Forwarded-For só é lido quando o
// peer direto está em trusted; nesse caso vale o último endereço que não é de
// um proxy confiável, lido da direita para a esquerda.
func ClientIP(r *http.Request, trusted []netip.Prefix) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	peer = peer.Unmap()
	if !inPrefixes(peer, trusted) {
		return peer.String()
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			break
		}
		addr = addr.Unmap()
		if !inPrefixes(addr, trusted) {
			return addr.String()
		}
	}
	return peer.String()
}

func inPrefixes(a netip.Addr, prefixes []netip.Prefix) bool {
	for _, p := range prefixes {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

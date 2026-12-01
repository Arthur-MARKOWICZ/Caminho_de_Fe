## Why

O processo Go ainda sobe com `http.ListenAndServe` sem timeouts, sem limite de corpo nas rotas do aprendiz, sem cabeçalhos de segurança, sem `Cache-Control` nos estáticos, sem health check, sem shutdown gracioso e sem log de acesso. Antes do deploy na VPS (issue 04), o servidor precisa ficar seguro e operável na internet. Cobre a issue 21 (03 — Endurecer o servidor HTTP).

## What Changes

- `http.Server` com `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` e `IdleTimeout`; escuta configurável por `-addr` e `$ADDR`.
- Shutdown gracioso em `SIGTERM`/`SIGINT` (`server.Shutdown` + fechar o runtime); `SIGHUP` de reload de conteúdo permanece.
- `http.MaxBytesReader` em todo endpoint com corpo (auth, atividade, tentativas, favoritos e admin) → 413 com erro JSON.
- Middleware de cabeçalhos: CSP (sem `unsafe-eval`), `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Permissions-Policy`, `X-Frame-Options: DENY` (HSTS fica no Caddy).
- Script de tema de `web/index.html` extraído para arquivo estático (`theme-boot.js`) para a CSP não precisar de script inline.
- `Cache-Control`: `public, max-age=31536000, immutable` em `/assets/*` com hash; `no-cache` em `index.html`; `no-store` nas rotas `/api/*` do aprendiz e admin.
- `GET /healthz` (processo vivo + `SELECT 1` no PostgreSQL).
- Log de acesso estruturado (`log/slog`): método, rota, status, duração; sem IP completo, cookie, token, senha ou e-mail (LGPD).
- `middleware.Recoverer` (ou equivalente) para panics virarem 500 JSON.
- Rate limit por IP em memória, reusando `auth.MemoryLimiter`/`ClientIP`, em todos os `POST`/`PUT`/`DELETE` sob `/api/v1` (incluindo `/admin/*`), além dos limites já existentes de login/cadastro/quiz.
- Testes `httptest` para cabeçalhos, 413, `/healthz` e cache de assets.

Fora do escopo: Caddy/HSTS/deploy (issue 04), backup (05), reportes (02c), indicadores (02d), tokens de agente (02g), CDN e múltiplas réplicas.

## Capabilities

### New Capabilities
- `http-hardening`: timeouts e shutdown do processo HTTP, limites de corpo, cabeçalhos de segurança e CSP, cache de estáticos e API, health check, access log compatível com LGPD, recuperação de panic e rate limit genérico por IP nas mutações.

### Modified Capabilities
- (nenhuma — o comportamento das specs de conteúdo, progresso, contas e admin não muda; só a superfície operacional do servidor.)

## Impact

- **Backend:** `backend/cmd/server/main.go` (server, sinais, `ADDR`); `backend/internal/httpapi` (middlewares, `spaHandler`, `MaxBytesReader`, `/healthz`); possível extensão de `auth.Limits` / `ClientIP`.
- **Web:** `web/index.html` e novo `theme-boot.js` (ou equivalente em `public/`) para o boot de tema.
- **Operação:** `/healthz` vira smoke do deploy (issue 04); atrás do Caddy o IP do rate limit e do log depende dos proxies já confiáveis (`LoopbackProxies`).
- **Dependências:** `github.com/go-chi/chi/v5/middleware` (já no módulo chi); sem `golang.org/x/time/rate`.
- **Contrato OpenAPI:** provavelmente sem mudança de schemas de domínio; `/healthz` pode ficar fora do OpenAPI de conteúdo ou documentado como rota operacional.

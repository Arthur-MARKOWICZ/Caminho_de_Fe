# 03: Endurecer o servidor HTTP

**What to build:** O processo Go fica seguro e operável na internet: não trava com conexões lentas, rejeita corpos enormes, envia cabeçalhos de segurança, serve assets com cache correto, expõe health check, encerra sem perder escrita e registra os acessos.

**Blocked by:** None (can start immediately).

**Status:** concluída (change `endurecer-servidor-http`, issue GitHub #21)

Situação atual: `http.Server` com timeouts; `spaHandler` com `Cache-Control`; tema em `theme-boot.js`.

- [x] `http.Server` com `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` e `IdleTimeout`
- [x] Shutdown gracioso em `SIGTERM`/`SIGINT` (`server.Shutdown` + fechar o runtime)
- [x] `http.MaxBytesReader` em todos os endpoints com corpo (atividade, tentativas, favoritos e autenticação) → 413 com erro JSON
- [x] Middleware de cabeçalhos: `Content-Security-Policy` (sem `unsafe-eval`; tema em `theme-boot.js`), `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Permissions-Policy`, `X-Frame-Options: DENY` (HSTS fica no Caddy)
- [x] `Cache-Control: public, max-age=31536000, immutable` para `/assets/*` com hash; `no-cache` para `index.html`; `no-store` para `/api/*` do aprendiz
- [x] `GET /healthz` (processo vivo + `SELECT 1` no PostgreSQL)
- [x] Log de acesso estruturado (`log/slog`): método, rota, status, duração; sem IP completo, cookie, token, senha ou e-mail (LGPD)
- [x] Recover para panics virarem 500 JSON
- [x] Rate limit simples por IP nos `POST/PUT/DELETE` (em memória; `auth.MemoryLimiter`)
- [x] Configuração também por variável de ambiente (`ADDR`, além de `CONTENT_DIR`, `DATABASE_URL`, `WEB_DIR`)
- [x] Testes `httptest` para cabeçalhos, 413, `/healthz` e cache de assets

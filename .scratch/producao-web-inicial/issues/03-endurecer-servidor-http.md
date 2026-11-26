# 03: Endurecer o servidor HTTP

**What to build:** O processo Go fica seguro e operável na internet: não trava com conexões lentas, rejeita corpos enormes, envia cabeçalhos de segurança, serve assets com cache correto, expõe health check, encerra sem perder escrita e registra os acessos.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

Situação atual: `main.go` usa `http.ListenAndServe` direto; o `spaHandler` usa `http.FileServer` sem `Cache-Control`.

- [ ] `http.Server` com `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` e `IdleTimeout`
- [ ] Shutdown gracioso em `SIGTERM`/`SIGINT` (`server.Shutdown` + fechar o runtime)
- [ ] `http.MaxBytesReader` em todos os endpoints com corpo (atividade, tentativas, favoritos e autenticação) → 413 com erro JSON
- [ ] Middleware de cabeçalhos: `Content-Security-Policy` (sem `unsafe-eval`; o script inline de tema em `web/index.html` precisa de hash ou de virar arquivo), `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Permissions-Policy`, `X-Frame-Options: DENY` (HSTS fica no Caddy)
- [ ] `Cache-Control: public, max-age=31536000, immutable` para `/assets/*` com hash; `no-cache` para `index.html`; `no-store` para `/api/*` do aprendiz
- [ ] `GET /healthz` (processo vivo + `SELECT 1` no PostgreSQL)
- [ ] Log de acesso estruturado (`log/slog`): método, rota, status, duração; sem IP completo, cookie, token, senha ou e-mail (LGPD)
- [ ] `middleware.Recoverer` para panics virarem 500 JSON
- [ ] Rate limit simples por IP nos `POST/PUT/DELETE` (em memória; ex.: `golang.org/x/time/rate`)
- [ ] Configuração também por variável de ambiente (`ADDR`, além de `CONTENT_DIR`, `DATABASE_URL`, `WEB_DIR`)
- [ ] Testes `httptest` para cabeçalhos, 413, `/healthz` e cache de assets

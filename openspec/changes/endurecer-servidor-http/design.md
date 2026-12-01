# Design

## Context

Motivação e escopo em `proposal.md`. Estado atual que define a abordagem:

- `backend/cmd/server/main.go` chama `http.ListenAndServe(*addr, …)` após montar o runtime; já trata `SIGHUP` para `rt.Reload`, mas não `SIGTERM`/`SIGINT` com `Shutdown`.
- `-addr` existe (padrão `127.0.0.1:8080`); `WEB_DIR` e `DATABASE_URL` já leem env via `defaultPath` / `dbFlags`. Não há `$ADDR`.
- `httpapi.NewRouter` usa chi sem middlewares globais; `spaHandler` é `FileServer` + fallback para `index.html` sem `Cache-Control`.
- `MaxBytesReader` só existe nas escritas de conteúdo admin (`maxContentBody = 1 MiB`). Auth, atividade e quiz decodificam o corpo sem limite.
- Rate limit já existe: `auth.MemoryLimiter` + `ClientIP` + `TrustedProxies` (`LoopbackProxies`) em login, cadastro e quiz. A issue citava `golang.org/x/time/rate`; a decisão é reusar o limitador atual.
- `web/index.html` tem script inline de tema (`localStorage` / `prefers-color-scheme`); a CSP precisa que isso vire arquivo.

## Goals / Non-Goals

**Goals:**
- Endurecer o processo único Go + SPA para ficar atrás do Caddy na issue 04.
- Manter o padrão operacional já adotado (flags + env, chi, `auth.ClientIP`, erros JSON).
- Cobrir os requisitos de `specs/http-hardening/spec.md` com testes `httptest`.

**Non-Goals:**
- Configurar Caddy, HSTS, systemd ou DNS (issue 04).
- Redis ou rate limit distribuído (um processo só; alinhado às regras do projeto).
- Mudar contratos de domínio OpenAPI além do necessário para `/healthz` ou códigos 413/429 já usados.
- Trocar o limitador existente de login/cadastro/quiz.

## Decisions

### 1. `http.Server` explícito + shutdown no `runServer`

Substituir `ListenAndServe` por `http.Server` com timeouts fixos iniciais (ajustáveis sem mudar specs), por exemplo:

| Campo | Ordem de grandeza sugerida |
|---|---|
| `ReadHeaderTimeout` | 5s |
| `ReadTimeout` | 15s |
| `WriteTimeout` | 30s |
| `IdleTimeout` | 60s |
| prazo de `Shutdown` | 10s |

Sinais: notificar `SIGINT`/`SIGTERM` → `server.Shutdown(ctx)` → `rt.Close()`. Manter o canal de `SIGHUP` separado.

- **Por quê:** é o caminho idiomático em Go e desbloqueia o smoke/`healthz` do deploy.
- **Alternativa:** só timeouts via middleware — não corta slowloris no handshake/headers.

### 2. `ADDR` no mesmo padrão de `WEB_DIR`

`-addr` com padrão `defaultPath("ADDR", "127.0.0.1:8080")` (ou equivalente: env se a flag não foi setada). Flag vence env, como `-database-url`.

### 3. Middlewares no chi, na raiz do router

Ordem sugerida (de fora para dentro):

1. Recoverer → 500 JSON (`internal_error`), sem stack no cliente
2. Security headers (CSP + demais)
3. Access log (`slog`)
4. Rate limit genérico só em `POST`/`PUT`/`DELETE`
5. Rotas (`/healthz`, `/api/v1`, SPA)

`/healthz` fica **fora** de `/api/v1` (não passa por `CheckOrigin`/`Identify`), mas ainda recebe headers, recover e log. Pode pular o rate limit (é GET).

`Cache-Control: no-store` nas respostas `/api/` pode ir no middleware de API ou no writer JSON; assets/`index` no `spaHandler`.

### 4. CSP e tema em arquivo

Extrair o script de `web/index.html` para `web/public/theme-boot.js` (Vite copia `public/` para a raiz do `dist`) e referenciar com `<script src="/theme-boot.js">`.

CSP inicial (ajustável na implementação se o build exigir hashes de Vite):

- `default-src 'self'`
- `script-src 'self'`
- `style-src 'self' 'unsafe-inline'` (Tailwind/estilos em runtime — revisar se o CSS for 100% arquivo)
- `img-src 'self' data:`
- `connect-src 'self'`
- `frame-ancestors 'none'` (alinha a `X-Frame-Options: DENY`)
- sem `unsafe-eval`

- **Por quê:** decisão explorada — arquivo é mais estável que hash SHA do inline.
- **Alternativa rejeitada:** hash `sha256-…` no inline.

### 5. Rate limit genérico reusa `MemoryLimiter`

Novo campo em `auth.Limits` (ex.: `MutateIP`) com valor inicial generoso (ex.: 120/min por IP), aplicado por middleware que chama `a.ClientIP(r)`. Login/register/quiz mantêm seus limitadores; uma mutação pode consumir o genérico **e** o específico.

- **Por quê:** mesma semântica, testes e `ClientIP` atrás do Caddy; evita dependência nova.
- **Alternativa rejeitada:** `golang.org/x/time/rate` como pediu o texto bruto da issue.

Admin (`/api/v1/admin/*`) entra no mesmo middleware — confirmado no explore.

### 6. `MaxBytesReader` centralizado nos decoders

Introduzir um helper único de decode JSON com limite (ex.: 64 KiB para auth/atividade/quiz; manter 1 MiB no CMS). Mapear `MaxBytesError` → 413 JSON (código estável, ex. `body_too_large`). Favoritos PUT/DELETE sem corpo relevante ainda se beneficiam se o middleware ou o helper for aplicado onde houver body.

### 7. Access log sem PII

Wrapper de `ResponseWriter` para capturar status; `slog` com `method`, `path` (ou padrão de rota chi se disponível), `status`, `duration_ms`. **Não** logar `RemoteAddr` completo; se precisar de abuso forense depois, a issue 04/ops pode acrescentar truncamento — nesta change o requisito é omitir IP completo. Cookies, Authorization, senha e e-mail nunca vão ao log.

### 8. `/healthz`

Handler com `PingContext` (ou `SELECT 1`) no `*sql.DB` do runtime. 200 `{"status":"ok"}` ou corpo vazio; 503 se o ping falhar. Sem autenticação.

## Risks / Trade-offs

- **[Risk]** CSP quebrando a SPA (Vite inline, fontes, HMR em dev) → Mitigação: testar `web/dist` servido pelo Go; em dev o Vite proxy pode não usar a CSP do Go — documentar que a CSP vale no binário de produção.
- **[Risk]** `WriteTimeout` cortando uploads grandes de CMS → Mitigação: CMS já limita a 1 MiB; 30s é folgado; ajustar se necessário sem mudar specs.
- **[Risk]** Rate limit em memória some no restart e não compartilha entre processos → Mitigação: aceitável (um processo); alinhado a non-goal de Redis.
- **[Risk]** Log sem IP dificulta resposta a abuso → Mitigação: Caddy pode logar na borda; app prioriza LGPD.
- **[Risk]** Recoverer engolindo bugs em teste → Mitigação: testes de panic explícitos; em desenvolvimento o log do panic permanece no servidor.

## Migration Plan

1. Entregar na branch `endurecer-servidor-http` (base `origin/main`).
2. Smoke local: sobe server → `GET /healthz` → headers em `/api/v1/catalog` → asset `/assets/*` → corpo enorme → 413.
3. Rollback: reverter o deploy do binário; sem migração de banco.
4. Issue 04 passa a depender deste `/healthz` e do bind em `127.0.0.1`.

## Open Questions

Nenhuma que bloqueie specs ou tasks; valores exatos de timeout/limites/CSP directives são ajustáveis na implementação desde que os requisitos observáveis se mantenham.

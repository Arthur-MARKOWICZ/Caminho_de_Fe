# Tasks

## 1. Processo HTTP: timeouts, ADDR e shutdown

- [x] 1.1 Trocar `ListenAndServe` por `http.Server` com `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` e `IdleTimeout`; verificar que o servidor sobe e atende uma rota conhecida
- [x] 1.2 Aceitar endereço via `-addr` e `$ADDR` (flag vence env, padrão `127.0.0.1:8080`); verificar subindo com `ADDR` sem flag e com flag sobrescrevendo o env
- [x] 1.3 Em `SIGINT`/`SIGTERM`, chamar `Shutdown` com prazo, fechar o runtime e sair; manter `SIGHUP` só para reload; verificar com teste ou script que o sinal encerra limpo e que `SIGHUP` não derruba o processo

## 2. Middlewares: recover, headers, log e rate limit

- [x] 2.1 Adicionar recover na raiz do router para panics virarem 500 JSON `internal_error` sem matar o processo; verificar com httptest que força panic
- [x] 2.2 Middleware de cabeçalhos (CSP sem `unsafe-eval`, nosniff, Referrer-Policy, Permissions-Policy, X-Frame-Options DENY) em todas as respostas; verificar com httptest em `/api/v1/catalog` e num asset/SPA
- [x] 2.3 Access log com `slog` (método, rota, status, duração) sem IP completo, cookie, token, senha ou e-mail; verificar com teste que captura o handler de log e inspeciona os atributos
- [x] 2.4 Campo `MutateIP` em `auth.Limits` + middleware de rate limit em `POST`/`PUT`/`DELETE` sob `/api/v1` (inclui admin), reusando `ClientIP`; verificar 429 em burst e que login/cadastro/quiz ainda usam os limites próprios

## 3. Limite de corpo, healthz e cache da SPA

- [x] 3.1 Helper de decode JSON com `MaxBytesReader` (limites distintos para aprendiz/auth vs CMS) mapeando estouro para 413 JSON; aplicar em auth, atividade, quiz e demais corpos; verificar httptest 413 em pelo menos um endpoint de aprendiz e um de admin
- [x] 3.2 `GET /healthz` fora de `/api/v1` com ping no Postgres (200 ok / 503 se o banco falhar); verificar httptest 200 com banco ok e 503 com ping forçado a falhar
- [x] 3.3 `Cache-Control` no `spaHandler`: `/assets/*` hashed → `public, max-age=31536000, immutable`; `index.html` → `no-cache`; middleware ou writer da API → `no-store` em `/api/*`; verificar com httptest cada caso
- [x] 3.4 Extrair o script de tema de `web/index.html` para `web/public/theme-boot.js` e referenciar por `<script src="/theme-boot.js">`; verificar que o build coloca o arquivo na raiz do `dist` e que a página não tem script inline de tema

## 4. Integração

- [x] 4.1 Rodar `go test ./backend/...` (e testes web se tocados) e `openspec validate endurecer-servidor-http --strict`; verificar tudo verde
- [x] 4.2 Marcar a issue 03 / GitHub #21 como concluída no scratch quando a implementação passar; verificar o checkbox no arquivo da issue

## Workflow follow-up

- Archive a change depois da revisão do projeto.
- A issue 04 (Caddy/deploy) passa a usar `/healthz` e o bind local endurecido.

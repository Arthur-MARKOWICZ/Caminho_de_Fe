# Tasks

## 1. Origem pública e metadados padrão

- [x] 1.1 Adicionar flag/env `PUBLIC_BASE_URL` com validação na subida (`backend/cmd/server`); verificar com teste de `main_test.go` para valor válido, inválido e ausente
- [x] 1.2 Adicionar `meta description`, Open Graph, Twitter Card e o marcador `<!--seo-head-->` ao `web/index.html`; verificar que `pnpm --dir web build` mantém as tags em `dist/index.html`
- [x] 1.3 Criar `web/public/og-default.png` (1200×630, identidade do `DESIGN.md`); verificar dimensões com `file` e que `/og-default.png` responde `image/png`

## 2. Resolver de metadados por rota

- [x] 2.1 Implementar helper de texto plano truncado (sem Markdown) com teste de tabela (negrito, listas, links, truncamento)
- [x] 2.2 Implementar o resolver caminho → metadados/status para lição, biblioteca, evento, termo e padrão, com escape HTML; verificar com testes de tabela incluindo id inexistente e título com `"` e `<`
- [x] 2.3 Fazer o `spaHandler` injetar as tags no `index.html` e devolver 404 para id inexistente, mantendo `no-cache`; verificar com `httptest` (corpo contém `<title>` da rota, canonical absoluto, e sem origem não há canonical)

## 3. robots.txt e sitemap.xml

- [x] 3.1 Implementar `/robots.txt` (bloqueia `/admin` e `/api/`, linha `Sitemap:` quando há origem) com teste `httptest`
- [x] 3.2 Implementar `/sitemap.xml` a partir do `Runtime` (sem telas de conta/admin; 404 sem origem) e verificar com teste que lista lição, entrada, termo e evento do pacote de teste e omite `/entrar`, `/favoritos`, `/revisar`, `/admin`

## 4. Glossário com URL por termo

- [x] 4.1 Adicionar rota `glossario/:termId?` e fazer `GlossaryPage` abrir/rolar o termo pelo parâmetro, mantendo o `hash` e mostrando `NotFound` para id desconhecido; verificar com testes do componente (`/glossario/bispo`, `#bispo`, id inválido)
- [x] 4.2 Trocar `favorites.ts` para gerar `/glossario/${id}` e ajustar os testes que esperavam o hash; verificar com `pnpm --dir web test`

## 5. Deploy e documentação

- [x] 5.1 Definir `PUBLIC_BASE_URL` em `compose.prod.yaml` e documentar em `docs/deploy.md` (variável, conferência de prévia, envio do sitemap); verificar com `docker compose -f compose.prod.yaml config`
- [x] 5.2 Checagem integrada: `go test ./backend/...`, `pnpm --dir web lint test build`, subir o servidor local com `PUBLIC_BASE_URL` e conferir por `curl` uma lição, `/glossario/<id>`, `/robots.txt` e `/sitemap.xml`

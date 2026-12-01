# Proposal

## Why

A SPA renderiza tudo no cliente: buscadores e prévias de link (WhatsApp, redes) veem só `<div id="root">` e o título genérico. Lições, verbetes, termos e eventos não são encontrados nem geram prévia útil quando compartilhados. Cobre a issue GitHub #28 (10 — SEO e compartilhamento); o deploy (issue 04) já está praticamente fechado.

## What Changes

- `index.html` ganha `meta description`, Open Graph e Twitter Card padrão.
- O servidor Go injeta `<title>`, `description`, `canonical` e `og:*`/`twitter:*` no `<head>` por rota de conteúdo (lição, entrada da biblioteca, evento da linha do tempo, termo do glossário) ao servir o `index.html`, sem SSR completo. Valores vêm do conteúdo publicado e são escapados.
- Rota desconhecida de conteúdo (lição, entrada, evento ou termo inexistente) responde 404 com metadados padrão e o mesmo `index.html`.
- `robots.txt` e `sitemap.xml` gerados a partir do catálogo publicado, com URLs absolutas a partir de uma origem pública configurável (`PUBLIC_BASE_URL`).
- URL canônica por página; lições usam o caminho completo da primeira posição no catálogo.
- Imagem OG padrão (PNG 1200×630) com a identidade do `DESIGN.md`.
- Glossário ganha URL por termo: `/glossario/:termId` mostra o glossário com o termo aberto e em foco; `#termo` antigo continua funcionando no cliente e os links de favoritos passam a usar a nova URL.
- Decisão registrada (em `design.md`) sobre pré-renderizar o corpo das lições: não nesta change.

Fora do escopo: SSR/pré-renderização do corpo, página própria por termo, troca do favicon, dados estruturados (JSON-LD), hreflang, métricas.

## Capabilities

### New Capabilities
- `seo`: metadados por rota (título, descrição, canonical, Open Graph, Twitter Card), `robots.txt`, `sitemap.xml`, origem pública configurável e imagem de compartilhamento padrão.

### Modified Capabilities
- `local-web-app`: ADDED — URL própria por termo do glossário (sem alterar requisitos existentes).

## Impact

- Backend: `backend/internal/httpapi` (`spaHandler`, novos handlers de `robots.txt`/`sitemap.xml`), leitura do `Runtime` para título/descrição; `backend/cmd/server` (flag/env `PUBLIC_BASE_URL`).
- Web: `index.html`, rota `glossario/:termId?`, `GlossaryPage`, `lib/favorites.ts`, `web/public/` (PNG OG).
- Deploy: nova variável `PUBLIC_BASE_URL` em `compose.prod.yaml`/`docs/deploy.md`.
- Sem migração de banco e sem mudança de contrato da API JSON.

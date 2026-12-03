# Proposal

## Why

Hoje o leitor só chega a um conteúdo navegando por trilha, biblioteca, glossário ou linha do tempo. Quem procura "Espírito Santo" ou "concílio" não tem como achar o texto pela palavra. A issue 31 (US31 da SPEC) pede uma busca única, sem sensibilidade a acento ou maiúscula.

## What Changes

- Novo `GET /api/v1/search?q=` que procura em lições, entradas da biblioteca, termos do glossário e eventos da linha do tempo, devolvendo resultados tipados com trecho de contexto.
- O Content Runtime monta um índice em memória ao carregar o pacote (e o refaz no `Reload`), reaproveitando `foldKey`.
- Nova página `/busca?q=` na SPA e campo de busca no cabeçalho (e no menu móvel) que leva a ela, acessível por teclado.
- `/busca` não é indexada por buscadores (`robots.txt`) nem entra no sitemap.

## Capabilities

### New Capabilities
- `search`: busca por palavra-chave no conteúdo publicado, com casamento por substring sem acento e sem caixa, ordenação por campo e limites de entrada e saída.

### Modified Capabilities
- `local-web-app`: cabeçalho ganha o campo de busca e a SPA ganha a página `/busca`.
- `seo`: `robots.txt` passa a bloquear `/busca`.

## Impact

- Backend: `contentruntime` (índice e `Search`), `httpapi` (handler e `robots.txt`), `openapi/openapi.yaml` e `types.gen.go`.
- Web: `SiteHeader`, `MobileMenu`, `App.tsx`, nova `SearchPage`, `lib/api.ts`, `schema.d.ts`.
- Sem migração de banco e sem dependência nova.
- Fora de escopo: dropdown ao vivo, relevância por pontuação, busca em quizzes, busca por frase ou operadores.

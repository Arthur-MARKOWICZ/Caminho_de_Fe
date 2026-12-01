# Design

## Context

Motivação em `proposal.md`. Estado atual:

- `spaHandler` (`backend/internal/httpapi/handler.go`) é o `NotFound` do chi: serve `web/dist/index.html` cru para qualquer caminho que não seja arquivo, sempre com 200 e `Cache-Control: no-cache`.
- `Runtime` já expõe `GetLesson`, `GetCatalog`, `GetLibraryEntry`, `GetTimelineEvent` e `ListGlossary`, todos em memória.
- O `index.html` do Vite tem só `<title>`; `useDocumentTitle` ajusta o título depois do JS.
- Glossário: rota única `/glossario`; o termo abre por `#id` (`GlossaryPage.tsx`) e `favorites.ts` gera `/glossario#id`.
- CSP já permite `img-src 'self' data:`; meta tags não são afetadas.
- Não existe origem pública configurada; o servidor lê flags/env via `defaultPath`.

## Goals / Non-Goals

**Goals:**
- Metadados corretos no HTML inicial por rota de conteúdo, sem SSR.
- `robots.txt` e `sitemap.xml` sempre coerentes com o pacote publicado.

**Non-Goals:**
- Renderizar o corpo do conteúdo no servidor.
- Página própria por termo, JSON-LD, hreflang, troca do favicon.

## Decisions

### 1. Injeção no servidor por template do `index.html`

O `index.html` ganha um marcador `<!--seo-head-->` dentro do `<head>`, com as tags padrão ao lado. No pedido de fallback o servidor lê o arquivo (já em disco; cache por `mtime`), troca o marcador pelas tags da rota e serve com `http.ServeContent`/`Write`. Rota sem conteúdo usa as tags padrão.

- **Por quê:** é o ponto único por onde toda rota da SPA já passa; custo por pedido é um `strings.Replace`.
- **Alternativa:** pré-gerar um HTML por rota no build. Rejeitada: acopla o build ao banco e fica velha ao publicar conteúdo.
- **Alternativa:** SSR/Node. Rejeitada: segunda runtime sem ganho para prévia de link.

### 2. Resolver de rota → metadados em pacote próprio

Um pequeno pacote `seo` (ou arquivo em `httpapi`) mapeia o caminho para `{título, descrição, canonical, og:type, status}` usando o `Runtime`, com a mesma tabela de rotas do `App.tsx`:

| Caminho | Fonte |
|---|---|
| `/trilhas/:t/cursos/:c/modulos/:m/licoes/:l` | `GetLesson` (descrição = início do corpo) |
| `/biblioteca/:id` | `GetLibraryEntry` (descrição = `Summary`) |
| `/linha-do-tempo/:id` | `GetTimelineEvent` |
| `/glossario/:id` | `ListGlossary` (descrição = início da definição) |
| demais | padrão |

Identificador inexistente → status 404 + metadados padrão. Lição: valida só o `lessonId` e canonicaliza para o caminho da primeira posição no catálogo (hoje o front já assume ids únicos). Descrições passam por um helper que remove Markdown e trunca em ~160 caracteres.

- **Por quê:** testável sem HTTP; a tabela espelha as rotas do front e vira o contrato.
- **Risco:** divergência entre rotas do front e do resolver → um teste lê as rotas conhecidas e confere.

### 3. Origem pública via `PUBLIC_BASE_URL`

Flag `-base-url` / env `PUBLIC_BASE_URL`, validada na subida (esquema http/https, sem caminho). Sem ela: servidor sobe normalmente, mas omite `canonical`, `og:url`, `og:image` absoluto e responde 404 em `/sitemap.xml`. `docs/deploy.md` e `compose.prod.yaml` definem `https://caminho-de-fe.arthurmlopes.systems`.

- **Por quê:** a origem não pode ser inferida do `Host` atrás do proxy sem abrir injeção de cabeçalho; desenvolvimento local não precisa dela.
- **Alternativa:** derivar de `X-Forwarded-Host`. Rejeitada: confiança em cabeçalho do cliente.

### 4. Escape e segurança

Todo valor de conteúdo entra por `html.EscapeString` (atributos e texto). Metadados vão só no `<head>`; nenhum script é injetado, então a CSP não muda.

### 5. `robots.txt` e `sitemap.xml` dinâmicos

Handlers no router chi, fora de `/api`, gerados do `Runtime` a cada pedido (conjunto pequeno, em memória) com `encoding/xml`. Entram no sitemap: `/`, `/biblioteca`, `/glossario`, `/linha-do-tempo` e cada lição/entrada/termo/evento. `robots.txt` bloqueia `/admin` e `/api/`.

### 6. Glossário por termo: mesmo componente

Rota `glossario/:termId?`. `GlossaryPage` passa a ler `termId` (e continua aceitando `hash`), abre e rola ao termo; id desconhecido renderiza o `NotFound`. `favorites.ts` gera `/glossario/${id}`. O servidor responde 404 para termo inexistente (Decisão 2).

- **Por quê:** a prévia de link, objetivo da issue, não exige página dedicada.
- **Trade-off:** cada URL de termo mostra o índice inteiro como corpo, o que o Google pode ver como conteúdo parecido. Mitigação: `canonical` próprio por termo e descrição específica; página dedicada fica como follow-up se a indexação por termo importar.

### 7. Imagem OG

PNG 1200×630 estático em `web/public/og-default.png` (WhatsApp/Facebook não aceitam SVG), servido pelo `spaHandler` como arquivo normal. Cores e nome seguem o `DESIGN.md` (Sinal `#D42A18`, Tinta, Fundo).

### 8. Pré-renderização do corpo (decisão registrada)

**Não fazer nesta change.** O Googlebot executa JavaScript e o ganho imediato está em prévia de link e título/descrição por rota, que a injeção já cobre. Reavaliar se a indexação das lições se mostrar fraca (Search Console) após o site ter tráfego. Caminho provável então: injetar o corpo em texto dentro de `<noscript>`/`<article>` oculto, avaliando risco de divergência com o DOM.

## Risks / Trade-offs

- [Divergência front/resolver] → teste de tabela de rotas conhecidas.
- [Conteúdo malicioso no CMS quebrar o HTML] → escape obrigatório + teste com `"` e `<`.
- [404 para `/glossario/x` com SPA 200 em outros caminhos] → só rotas de conteúdo com id retornam 404; caminhos arbitrários seguem como hoje.
- [Origem mal configurada] → validação na subida e `docs/deploy.md`.

## Migration Plan

Sem dados a migrar. Deploy: definir `PUBLIC_BASE_URL` no `compose.prod.yaml`, publicar, conferir prévia no WhatsApp/Facebook Debugger e enviar o sitemap ao Search Console. Rollback: reverter a imagem; a variável ausente só desliga as URLs absolutas.

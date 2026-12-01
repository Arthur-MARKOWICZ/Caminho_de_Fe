# Stack tecnológica — Caminhos da Fé

Documento de entendimento compartilhado sobre tecnologias (web, backend, mobile e desktop), fechado após grilling. Alinha-se à arquitetura do MVP offline em `.scratch/arquitetura-mvp-offline/SPEC.md`.

**Status:** acordado  
**Data de referência:** 2026-11-10

---

## Princípios

1. Escolher uma **família de longo prazo** agora; o MVP usa só o subconjunto local.
2. MVP = **offline / local**, audiência = autor; plataforma pública multi-usuário em horizonte 6–12 meses.
3. Clientes (web, desktop, mobile) compartilham contrato via **OpenAPI**, sem compartilhar UI nem domínio entre linguagens.
4. **Content Runtime** vive no backend Go; o React não parseia o pacote editorial.

---

## Visão por fase

| Fase | O que é | Stack em uso |
|------|---------|--------------|
| **MVP** | Binário Go em `localhost`: API + estáticos; uso no **browser**; SQLite; sem auth | Go + Vite/React |
| **Desktop (pós-MVP)** | Mesma UI React empacotada com **Wails**; HTTP embutido no processo | Wails + React + Go |
| **Online (6–12 meses)** | Monólito Go na VPS Hostinger; PostgreSQL; contas | Go + Postgres + proxy |
| **Mobile (pós-MVP)** | Android-first; v1 online-only contra a API | Kotlin + Jetpack Compose |

---

## Web

| Item | Decisão |
|------|---------|
| Framework | **React** + **TypeScript** |
| Bundler / app | **Vite** (SPA) — sem Next.js no MVP |
| Estilo | **Tailwind CSS** + **shadcn/ui** |
| Dados remotos | **TanStack Query** (sem Redux no MVP) |
| Pacotes | **pnpm** |
| Lições | API devolve **Markdown** + metadados; render com **react-markdown** (com sanitização) |
| Geração de tipos | Cliente a partir do OpenAPI (**openapi-typescript** ou Orval) |

**Fora do MVP web:** SSR/SEO (avaliar na fase pública), E2E pesado.

---

## Backend

| Item | Decisão |
|------|---------|
| Linguagem | **Go** |
| HTTP | **chi** + `net/http` |
| Persistência | **sqlc** + driver SQLite/pgx; migrações **goose** |
| MVP DB | **SQLite** |
| Online DB | **PostgreSQL** (migração sem redesenhar entidades) |
| Conteúdo | Pacote versionado no repo (Markdown/JSON/YAML); carregado **só pelo Go** |
| Contrato | **OpenAPI** como fonte; **oapi-codegen** no Go |
| Auth (fase online) | Email/senha + **JWT** (access) + **refresh**; sem OAuth no primeiro release público |
| Cache | Sem Redis / cache distribuído como dependência padrão |

**MVP local:** um **único binário Go** serve API + build estático do Vite. Em desenvolvimento pode haver Vite dev com proxy; o critério de produto offline é o binário (ou equivalente).

**Alternativas consideradas e rejeitadas para o backend:** Spring Boot, Quarkus, Node/Nest, Python/FastAPI — Go escolhido por binário único, footprint na VPS e simplicidade de deploy.

---

## Desktop (pós-MVP)

| Item | Decisão |
|------|---------|
| Shell | **Wails** (WebView do SO + UI React) |
| API no desktop | Mesma **API HTTP** embutida no processo (um único `web/`) |
| Bindings Wails | Só extras de SO (janela, paths), se necessário — **não** como API principal |

**Rejeitado:** Fyne (segunda UI 100% Go), Tauri (fora do eixo “solução em Go” pedida), Electron (overhead alto).

**Performance (contexto da decisão):** Wails usa mais RAM que Fyne (~WebView, ordem ~60–160 MB ocioso vs ~20–50 MB Fyne), mas bem menos que Electron. O MVP já é browser; Wails é custo semelhante ao Chrome em `localhost`, com reuso total da UI React. Aceito em troca de uma UI canônica.

**Quando:** só após o MVP no browser; não acoplar packaging nativo à validação de conteúdo.

---

## Mobile (pós-MVP)

| Item | Decisão |
|------|---------|
| Plataforma inicial | **Android-first** |
| UI | **Jetpack Compose** (**Kotlin**) |
| v1 | **Online-only** (consome a API); sem SQLite/sync offline no aparelho na primeira versão mobile |
| iOS | Depois (nativo ou KMP — decisão futura) |

**Rejeitado como núcleo mobile:** React Native/Expo, Flutter.

---

## Fase online (VPS)

| Item | Decisão |
|------|---------|
| Host | Hostinger VPS KVM 2 (2 vCPU / 8 GB, compartilhada) |
| Forma | **Binário Go** + reverse proxy (**Caddy** ou **Nginx**) + **PostgreSQL** |
| Docker | **Não** obrigatório |
| Arquitetura | Monólito modular (não microsserviços pesados) |

---

## Repositório

Monorepo único:

```text
backend/     # Go (API, Content Runtime, SQLite/Postgres)
web/         # Vite + React + TypeScript
content/     # Pacote editorial versionado
openapi/     # Spec OpenAPI
desktop/     # Wails (quando a fase desktop começar)
android/     # App Kotlin/Compose (quando a fase mobile começar)
```

---

## Testes

| Camada | Abordagem |
|--------|-----------|
| Principal | Testes **Go** no **Content Runtime** (fixture → catálogo → lição → quiz → progresso) |
| Front | **Vitest** em helpers/UI pura |
| E2E browser | **Adiado** até o loop feliz existir |

---

## Explicitamente fora deste acordo

- iOS
- Sync / progresso offline no mobile
- OAuth social
- Docker como requisito
- Schema exato dos arquivos do pacote de conteúdo (Markdown/JSON/YAML layout detalhado)
- CI/CD completo da fase online
- Object storage

Esses itens entram em mudanças futuras, sem reabrir a família de stack acima.

### Decisões posteriores

- **CMS online (2026-11-26, issue 02 de `.scratch/producao-web-inicial/`):** saiu da lista acima. O conteúdo educacional passa a morar no **PostgreSQL**, com histórico de versões por item e só a versão publicada servida. `content/` vira a carga inicial (`content seed`) e um export de mão única (`content export`, banco → arquivo) gera backup legível. Admins escrevem pela área `/admin` e pela API `/api/v1/admin/content/*` (issues 02f e 02h, feitas): rascunho, revisão, publicação e despublicação com histórico, validação do pacote antes de publicar, recarga do runtime sem reinício e auditoria em `admin_audit` (issue 02b). Tokens de agente de IA (02g) ficaram em aberto por decisão do projeto; a API exige sessão humana para publicar. Mídia segue fora (object storage continua fora do acordo). Fluxo detalhado no `README.md`.

---

## Relação com outros documentos

- Arquitetura MVP offline (modo de entrega, SQLite, escopo): `.scratch/arquitetura-mvp-offline/SPEC.md`
- Visão de produto mais ampla: `ideia-do-projeto.md` (a tabela React/Spring/PostgreSQL dessa ideia fica **supersedida** por este documento quanto a stack)

---

## Próximos passos sugeridos

1. Registrar esta decisão em OpenSpec (`/openspec-propose`), se desejado.
2. Implementar o esqueleto do MVP (ticket `01-esqueleto-web-local-primeira-licao`) com Go + Vite/React conforme esta stack.

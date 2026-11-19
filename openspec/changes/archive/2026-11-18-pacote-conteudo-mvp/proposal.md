# Proposal

## Why

O loop do MVP (trilha → lição → quiz → progresso) e todas as superfícies de consulta já funcionam, mas só com um esboço sobre o próprio aplicativo. A história 40 do SPEC diz que o MVP se valida com **conteúdo real**. As issues 01–08 adiaram esse conteúdo para a issue 09: as trilhas de Introdução, História da Igreja e Sacramentos, uma fatia de símbolos, cerca de 30–50 lições, cerca de 100 perguntas e uma linha do tempo de eventos-chave. Esta change entrega a issue 09, com tudo revisado pelo autor e marcado como `published`.

## What Changes

- **Fixture de teste separado do pacote real:** os testes Go que hoje leem `content/` (o esboço) passam a ler um fixture próprio em `backend/internal/contentruntime/testdata/`. Assim o `content/` fica livre para o conteúdo real sem quebrar testes.
- **BREAKING (conteúdo):** o esboço sai de `content/`. Saem as trilhas `esboco` e `navegacao`, as lições, o quiz, os eventos, os termos e as entradas sobre o app, e também as categorias `uso-do-app` e `sobre-o-conteudo`. Favoritos e progresso locais que apontem para esses ids passam a aparecer como indisponíveis ou deixam de contar, como as specs já preveem.
- **Pacote real em `content/`:**
  - Trilha **Introdução ao Catolicismo**: ~10–12 lições.
  - Trilha **História da Igreja**: ~12–14 lições.
  - Trilha **Os sete sacramentos**: ~12–14 lições, com a classificação (iniciação, cura, serviço da comunhão) e uma lição por sacramento no mínimo.
  - Total de 30–50 lições. Cada lição tem um quiz de 2–3 perguntas, somando ~100 perguntas, cada uma com explicação e fonte.
  - **Biblioteca:** a categoria `simbolos`, com uma fatia de ~8–10 símbolos tirados da seção 5.3 do `ideia-do-projeto.md`, só em texto, sem imagens.
  - **Linha do tempo:** ~15–25 acontecimentos-chave, de Jesus e os apóstolos à Igreja contemporânea.
  - **Glossário:** os termos técnicos usados pelas lições, com cerca de 20–30 termos.
- **Tudo publicado:** cada item do pacote real tem `natureza`, ao menos uma referência, `classificacaoTematica` e as duas datas. O status derivado é `published`.
- **`responsavelEditorial` passa a ser opcional** para o status `published` (decisão do autor: o pacote não exibe nome de responsável).
- **Fluxo editorial com subagentes** (ver design):
  - Redação em paralelo por trilha, mais linha do tempo, símbolos e glossário, sempre com as skills `pesquisa-fontes` e `editorial`.
  - Depois, um subagente **revisor** confere o conteúdo, e um subagente **avaliador** audita a conclusão do revisor.
  - O autor recebe um relatório só com os problemas (arquivo, trecho, fonte, sugestão), mais uma amostra de itens sem apontamento, e decide caso a caso.
- **Guardas automáticas:**
  - Um teste falha se algum item de `content/` não estiver `published`.
  - Outro teste falha se o pacote não cobrir o escopo do MVP: as três trilhas, a categoria de símbolos, os limites de volume e a linha do tempo.

Fora deste recorte:
- Imagens, ícones e o explorador visual de símbolos (seção 6.3 do `ideia-do-projeto.md`).
- As trilhas de Liturgia e tradições e as demais áreas fora das três do MVP.
- Biografias de personagens e relações entre eventos na linha do tempo.
- Mudanças de código no runtime, na API ou na SPA além da troca do fixture de teste.
- Novos tipos de pergunta.

## Capabilities

### New Capabilities

Nenhuma.

### Modified Capabilities

- `content-package`: o pacote versionado do repositório passa a ter um requisito de cobertura do MVP (três trilhas, fatia de símbolos, volumes e linha do tempo), verificado por teste.
- `editorial-metadata`: o status `published` deixa de exigir `responsavelEditorial`. O pacote do repositório passa a exigir que todo item esteja `published`. Os drafts continuam válidos no carregamento em geral, por exemplo em fixtures de teste.
- `content-runtime`: o cenário de frações de progresso deixa de citar o "fixture do repositório" e passa a usar o fixture de teste, já que o `content/` deixa de ser o esboço.

## Impact

- **Conteúdo:** `content/` é reescrito por inteiro: `catalog.yaml`, `lessons/`, `quizzes/`, `library/` (com `categorias.yaml`), `glossary/` e `timeline/`.
- **Go:**
  - Um novo `backend/internal/contentruntime/testdata/fixture/` com o esboço atual.
  - `runtime_test.go` e `httpapi/handler_test.go` passam a apontar para o fixture.
  - Um teste novo valida o pacote real (cobertura e status `published`).
- **HTTP, SQLite e SPA:** sem mudança de contrato nem de schema.
- **Artefatos editoriais na change:**
  - `fontes/<fatia>.md`, o registro de fontes por fatia.
  - `revisao/relatorio.md`, os apontamentos do revisor e do avaliador e as decisões do autor.
- **Dependências:** nenhuma nova.
- **Testes:**
  - `go test ./backend/...`.
  - `pnpm --dir web test` e `pnpm --dir web build`.
  - Verificação manual do loop no app com o pacote real.

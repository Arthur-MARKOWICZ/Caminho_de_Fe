# Tasks

## 1. Regra editorial no Content Runtime

- [x] 1.1 Criar em `contentruntime` o `editorialFrontmatter` (seis chaves), os tipos `Editorial`/`Reference`, `ErrInvalidEditorial` e `parseEditorial`, que valida natureza, referências (tipo, citação, URL http(s) absoluta), datas `AAAA-MM-DD` reais, a ordem entre publicação e revisão, e deriva `draft`/`published`. Verificar com testes de tabela de `parseEditorial` que cobrem cada cenário de validação e de status da spec `editorial-metadata`.
- [x] 1.2 Atualizar os helpers de fixture (`writeLessonFile`, `libraryFixture`, `timelineFixture`, `quizFixture`, `newTestHandler` e os demais que escrevem conteúdo) para escrever `natureza: interpretativa` por padrão. Verificar que `go test ./backend/...` continua verde antes de ligar a validação.

## 2. Ligar os metadados em cada tipo de conteúdo

- [x] 2.1 Lição: embutir `editorialFrontmatter` em `frontmatter`, chamar `parseEditorial` em `parseLessonFile` e expor `Lesson.Editorial`. Verificar com um teste de seam: um fixture com metadados completos expõe todos os campos com status `published`, e uma lição sem `natureza` falha no `Load` com o caminho do arquivo na mensagem.
- [x] 2.2 Biblioteca: o mesmo em `libraryFrontmatter`/`LibraryEntry`, mantendo `LibraryEntrySummary` sem mudança. Verificar com um teste que `GetLibraryEntry` expõe o editorial e que `ListLibrary` não muda.
- [x] 2.3 Glossário: o mesmo em `glossaryFrontmatter`/`GlossaryTerm`. Verificar com um teste que `ListGlossary` expõe o editorial de cada termo e que natureza inválida falha com `ErrInvalidGlossary`.
- [x] 2.4 Linha do tempo: o mesmo em `timelineFrontmatter`/`TimelineEvent`, sem tocar em `TimelineEventSummary`. Verificar com um teste que `GetTimelineEvent` expõe o editorial e que `ListTimeline` não muda.
- [x] 2.5 Quiz: embutir `editorialFrontmatter` em `quizFile`, expor `Quiz.Editorial` e `QuizView.Editorial`. Verificar com testes que (a) um quiz sem `natureza` falha, (b) uma chave desconhecida na raiz ainda falha com `KnownFields`, (c) `GetQuiz` expõe o editorial sem respostas.
- [x] 2.6 Acrescentar `natureza: interpretativa` à raiz de `content/quizzes/primeira-licao.yaml`, removendo o comentário que adiava isso para a issue 07. Verificar com o teste que carrega o `content/` real (`repoContentDir`), que deve passar.

## 3. Contrato HTTP

- [x] 3.1 Em `openapi/openapi.yaml`, adicionar os schemas `Editorial` (`nature`, `references`, `editor?`, `theme?`, `publishedOn?`, `lastReviewedOn?`, `status`) e `Reference` (`kind`, `citation`, `url?`), e `editorial` obrigatório em `Lesson`, `LibraryEntry`, `GlossaryTerm`, `TimelineEvent` e `Quiz`. Regenerar `types.gen.go` (`go generate ./backend/internal/httpapi`) e `web/src/api/schema.d.ts`, e verificar que os dois compilam.
- [x] 3.2 Criar o helper `toAPIEditorial` nos handlers e usá-lo nas cinco respostas. Verificar com testes `httptest` que `GET /lessons/{id}`, `/library/{id}`, `/timeline/{id}`, `/quizzes/{id}` e `/glossary` devolvem o objeto `editorial`, omitindo campos de revisão ausentes, e que `/quizzes/{id}` continua sem respostas.

## 4. SPA

- [x] 4.1 Criar `web/src/lib/editorial.ts` com os rótulos de natureza e de tipo, a ordem fixa dos grupos e uma função de agrupamento. Verificar com vitest a ordem `catecismo, biblia, concilio, magisterio, outra` e a preservação da ordem do pacote dentro de cada grupo.
- [x] 4.2 Criar `NatureBadge` e `EditorialBlock` (datas pt-BR, responsável, grupos de referências, link `target="_blank" rel="noopener noreferrer"`, sem seções vazias, sem status). Verificar com um teste de componente que cobre "rascunho não aparece", "campos ausentes omitidos" e "referência com URL vira link".
- [x] 4.3 Passar `editorial` para `LessonArticle` em `LessonPage`, `LibraryEntryPage` e `TimelineEventPage`, e renderizar o bloco no cabeçalho de `QuizPage`. Verificar com testes de página que cada uma mostra o rótulo de natureza.
- [x] 4.4 Em `GlossaryPage`, mostrar o `NatureBadge` ao lado de cada termo e as referências num `<details>` recolhido. Verificar com um teste em `libraryGlossary.test.tsx` que o rótulo aparece e que a referência começa recolhida.

## 5. Documentação e verificação integrada

- [x] 5.1 Documentar no `README.md` as chaves editoriais, os valores aceitos, o formato das referências e a regra do status `draft`/`published`. Verificar que o exemplo do README carrega, copiando-o num fixture temporário de teste ou conferindo-o contra os testes da tarefa 2.1.
- [x] 5.2 Rodar `go test ./backend/...` e `pnpm --dir web test`, subir o app e abrir uma lição, uma entrada da biblioteca, um evento, o quiz e o glossário. Verificar que cada tela mostra a natureza e nenhum indicador de rascunho.

## Workflow follow-up

- Arquivar a change depois de aceita e marcar a issue 07 como concluída em `.scratch/arquitetura-mvp-offline/issues/`.

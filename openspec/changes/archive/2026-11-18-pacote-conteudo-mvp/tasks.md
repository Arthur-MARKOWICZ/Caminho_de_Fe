# Tasks

## 1. Fixture de teste fora de `content/`

- [x] 1.1 Copiar o esboço atual de `content/` para `backend/internal/contentruntime/testdata/fixture/` e apontar `repoContentDir` (contentruntime) e o helper de `httpapi/handler_test.go` para ele. Atualizar os comentários que falam do "fixture do repositório". Verificar com `go test ./backend/...` verde e sem nenhuma outra mudança nos testes.

## 2. Checagens do pacote real (red primeiro)

- [x] 2.1 Criar `backend/internal/contentruntime/package_mvp_test.go` com `checkMVPPackage(rt)`: as três trilhas, 30–50 lições, ≥90 perguntas, toda lição com quiz de ≥2 perguntas, os sete sacramentos por id, a categoria `simbolos` com ≥6 entradas, ≥15 eventos, tudo `published` e `doutrinaria` com referência primária. Cada problema deve nomear o item. Verificar com os testes de detecção (cópia mutada em `t.TempDir()`: trilha ausente, lição sem quiz, termo `draft`, doutrina com só `outra`), que devem passar, e com o teste sobre o `content/` real marcado com `t.Skip("pacote-conteudo-mvp: aguardando publicação")`.
- [x] 2.2 Adicionar um teste de loop completo sobre o `content/` real (abrir lição de trilha do MVP, tentativa aprovada, lição concluída, fração da trilha 1/N), também em `t.Skip` até a seção 6. Verificar que ele compila e aparece como skipped em `go test -v`.

## 3. Esqueleto real e remoção do esboço

- [x] 3.1 Escrever `content/catalog.yaml` com as trilhas, cursos, módulos e ids de lição do design (Decisão 3), e `content/library/categorias.yaml` só com `simbolos`. Remover lições, quiz, timeline, glossário e biblioteca do esboço. Criar uma lição e um quiz placeholder mínimos por id (natureza `interpretativa`, texto "em redação"), para o pacote carregar. Verificar com `go test ./backend/...` verde (com os skips da seção 2) e com o app subindo e listando as três trilhas.
- [x] 3.2 Escrever em `openspec/changes/pacote-conteudo-mvp/fontes/brief-comum.md` o brief comum dos subagentes: formatos de frontmatter com exemplo, vocabulário de `classificacaoTematica`, regra de copyright, uso obrigatório das skills `pesquisa-fontes` e `editorial`, campos de revisão vazios e formato do resumo de entrega. Verificar que o arquivo existe e cita cada um desses pontos.

## 4. Redação por subagentes

- [x] 4.1 Lançar em paralelo os subagentes A (Introdução), B (História), C (Sacramentos), D (Linha do tempo) e E (Símbolos), cada um com o brief comum, seus ids e a seção do `ideia-do-projeto.md`. Cada um entrega arquivos `draft` e `fontes/<fatia>.md` verificado. Verificar com os cinco resumos recebidos, `go test ./backend/...` verde e nenhuma linha `NÃO VERIFICADO` nos arquivos de conteúdo.
- [x] 4.2 Lançar o subagente F (Glossário) com a lista de termos técnicos usados nas lições de A–C. Verificar com o resumo recebido, `go test ./backend/...` verde e os termos com natureza e referência.
- [x] 4.3 Conferir o volume: 30–50 lições, ~100 perguntas, ≥15 eventos e ≥6 símbolos, por contagem de arquivos e perguntas. Ajustar com o subagente da fatia se faltar. Verificar rodando `checkMVPPackage` sem o filtro de `published` (ou um log temporário do teste) e mostrando só os problemas de status.

## 5. Revisão em duas camadas e decisão do autor

- [x] 5.1 Lançar o subagente revisor sobre `content/` e `fontes/*.md` (Decisão 5). Verificar que `revisao/revisor.md` existe, com apontamentos `R-xxx` que trazem `arquivo:linha`, trecho, fonte, gravidade e sugestão, e com a lista de itens limpos.
- [x] 5.2 Lançar o subagente avaliador sobre a saída do revisor e uma amostra de ~20% dos itens limpos. Verificar que `revisao/avaliador.md` existe, com o veredito de cada `R-xxx`, os achados `A-xxx` e o parecer de calibragem.
- [x] 5.3 Montar `revisao/relatorio.md`, agrupado por fatia, com os apontamentos confirmados, os achados do avaliador, as divergências, a coluna Decisão vazia e a amostra de calibragem (1 em 10 itens limpos). Entregar ao autor e parar até as decisões. Verificar que o relatório existe e foi apresentado.
- [x] 5.4 Aplicar as decisões do autor e rodar o revisor só nos itens alterados (no máximo 2 rodadas). Verificar com o relatório com todas as decisões preenchidas e sem apontamento 🔴 em aberto.

## 6. Publicação e verificação do loop

- [x] 6.0 Tornar `responsavelEditorial` opcional no status derivado (decisão D-06): teste vermelho em `TestParseEditorialStatus` (casos sem editor e sem classificação), mudança em `parseEditorial`, descrição do OpenAPI e tipos Go/TS regerados, delta de `editorial-metadata`. Verificar com `go test ./backend/...` verde.
- [x] 6.1 Preencher `dataPublicacao`/`dataUltimaRevisao` (data da aprovação) em todos os itens aprovados, sem `responsavelEditorial`. Verificar com `go test ./backend/...` verde.
- [x] 6.2 Remover os `t.Skip` das tarefas 2.1 e 2.2. Verificar com `go test ./backend/...`, `pnpm --dir web test` e `pnpm --dir web build` verdes.
- [x] 6.3 Percorrer no app, com o pacote real, o loop trilha → lição → quiz → progresso numa lição de cada trilha, além da biblioteca de símbolos, do glossário e da linha do tempo. Verificar com screenshots no navegador do app.

## Workflow follow-up

- Marcar a issue `.scratch/arquitetura-mvp-offline/issues/09-pacote-conteudo-mvp.md` como concluída.
- Arquivar a change com `/openspec-archive-change` depois da verificação.

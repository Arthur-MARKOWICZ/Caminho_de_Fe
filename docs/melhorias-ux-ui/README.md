# Melhorias de UX/UI — plano de implementação

**Status:** aprovado em 24/11/2026, ainda não implementado.
**Base:** [DESIGN.md](../../DESIGN.md) (Grade Suíça, claro + Azul-Noite). **As cores não mudam**: este plano trata só de estrutura, fluxo, hierarquia e acessibilidade. Todo valor visual citado aqui vem do DESIGN.md.
**Comparativo visual (antes × proposta):** [comparativo.html](comparativo.html). Abra no navegador.

## Como a revisão foi feita

O app foi executado de verdade (`go run ./backend/cmd/server` com um SQLite novo) e percorrido em desktop (1280px) e celular (375px): início → trilha → curso → módulo → lição → quiz (enviado com 2/3), biblioteca, glossário e linha do tempo. Os problemas abaixo foram observados nessas telas ou medidos no DOM. As propostas seguem as diretrizes de UX da skill `ui-ux-pro-max` (breadcrumbs para 3+ níveis, indicador de progresso em sequências, feedback após envio, skip link) e as regras do DESIGN.md.

**O que já está bom e deve ser mantido:** o quiz usa `fieldset`/`legend` e rótulos associados; `lang="pt-BR"`; a página do módulo já marca ✓ "Concluída" e "Revisar"; o favorito vazio já explica onde fica o botão; a correção do quiz acontece no servidor, sem expor o gabarito.

## Ordem sugerida

| Ordem | Item | Prioridade | Esforço | Depende de |
|---|---|---|---|---|
| 1 | [08 · Acessibilidade e estados](#08--acessibilidade-e-estados) | Média | Baixo | — (base para os outros) |
| 2 | [01 · Menu do celular](#01--menu-do-celular) | Alta | Baixo | — |
| 3 | [02 · Orientação e um clique a menos](#02--orientação-e-um-clique-a-menos) | Alta | Médio | — |
| 4 | [06 · "Continuar" aponta para a próxima lição](#06--continuar-aponta-para-a-próxima-lição) | Alta | Baixo | função `nextLesson` (item 03) |
| 5 | [03 · Lista de lições com próximo passo](#03--lista-de-lições-com-próximo-passo) | Média | Baixo | 02 (migalhas) |
| 6 | [04 · Lição com o texto primeiro](#04--lição-com-o-texto-primeiro) | Alta | Médio | 02, 03 |
| 7 | [05 · Quiz em sequência com resultado à vista](#05--quiz-em-sequência-com-resultado-à-vista) | Alta | Médio | 03 (`nextLesson`) |
| 8 | [07 · Glossário e linha do tempo navegáveis](#07--glossário-e-linha-do-tempo-navegáveis) | Média | Médio | 04 (termos na lição) |

Cada item pode virar uma change do OpenSpec (`/opsx propose`) ou um PR próprio. Os itens 01, 02 e 08 mexem no shell da aplicação ([App.tsx](../../web/src/App.tsx)) e devem ser feitos em sequência, não em paralelo.

---

## 01 · Menu do celular

**Problema (375px):** os cinco links do cabeçalho quebram em 2–3 linhas, **"Favoritos" fica cortado fora da tela**, a marca quebra ao lado deles e os alvos de toque têm cerca de 20px de altura.

**Proposta**
- Abaixo de 768px, o cabeçalho mostra só a marca ("Caminhos / da Fé") e um botão **☰ Menu**.
- O menu abre em **tela cheia** sobre o fundo, com os destinos como lista numerada (01 Início, 02 Biblioteca, 03 Glossário, 04 Linha do tempo, 05 Para revisar, 06 Favoritos) em Title, com o alternador de tema ◑ no fim.
- "Para revisar" mostra a contagem quando houver ("1 lição").
- O item da página atual é marcado como atual (numeral em sinal e `aria-current="page"`).
- No desktop, nada muda além do item 02: links à direita, atual com sublinhado de sinal.

**Comportamento**
- O botão é `<button aria-expanded aria-controls="menu-principal">`, com rótulo "Abrir menu" / "Fechar menu".
- Ao abrir, o foco vai para o primeiro item e fica preso no menu. `Esc` ou ✕ fecha e devolve o foco ao botão. Escolher um destino também fecha o menu.
- O corpo da página não rola com o menu aberto.

**Arquivos:** [App.tsx](../../web/src/App.tsx) (extrair `SiteHeader` e `MobileMenu` para `components/`).

**Aceite**
- [ ] Em 320px e 375px todos os destinos são alcançáveis e nada transborda horizontalmente.
- [ ] Itens do menu com pelo menos 48px de altura.
- [ ] Navegável só por teclado; `Esc` fecha; o foco volta ao botão.
- [ ] Teste de componente cobrindo abrir, navegar e fechar.

---

## 02 · Orientação e um clique a menos

**Problema:** as três trilhas têm **um único curso, com o mesmo nome da trilha**. A página da trilha mostra um único item igual ao título, ou seja, um clique que não decide nada (são 5 níveis até a lição). Nenhuma página tem migalhas ou "voltar"; dentro da lição não se sabe em que módulo ou trilha se está.

**Proposta**
- **Trilha com um curso só:** a página da trilha renderiza direto os **módulos** desse curso (título da trilha em Display, numeral da trilha, descrição em Lead, módulos como lista numerada com contagem "1/3"). Com 2+ cursos, mostra os cursos como hoje.
- **Migalhas** em trilha, curso, módulo, lição, quiz, verbete da biblioteca e evento da linha do tempo: `Início / História da Igreja / Idade Média / Lição 01`. Quando o curso tem o mesmo nome da trilha, o nível do curso é omitido das migalhas.
- Cada linha de módulo mostra quantas lições tem e onde você parou ("você está aqui" no módulo da última atividade).

**Comportamento**
- As rotas não mudam: `/trilhas/:trailId/cursos/:courseId` continua válida (links antigos e testes). Os links gerados passam a pular o curso quando ele é único.
- Migalhas: `<nav aria-label="Você está em">` com `<ol>`; o último item é texto com `aria-current="page"`, não link.

**Arquivos:** [TrailPage.tsx](../../web/src/pages/TrailPage.tsx), [CoursePage.tsx](../../web/src/pages/CoursePage.tsx), novo `components/Breadcrumbs.tsx`, [lib/catalog.ts](../../web/src/lib/catalog.ts) (função que monta as migalhas a partir dos ids).

**Aceite**
- [ ] De Início até uma lição são 3 cliques (trilha → módulo → lição) quando a trilha tem um curso.
- [ ] Toda página abaixo do Início tem migalhas corretas, com o nível do curso omitido quando for redundante.
- [ ] A URL do curso continua funcionando.

---

## 03 · Lista de lições com próximo passo

**Problema:** a página do módulo já marca ✓ e "Revisar" (manter), mas não diz **qual é a próxima lição**, quais têm quiz nem quanto tempo cada uma leva, e não há botão para seguir.

**Proposta**
- Cabeçalho do módulo: migalhas, título em Headline e resumo "3 lições · 1 concluída · ~28 min".
- Linhas da lista: `numeral · título + linha de apoio · tempo + estado`.
  - Concluída: "✓" (como hoje); com revisão pendente, "Quiz 2/3 · revisar".
  - **Próxima:** numeral e seta em sinal, linha de apoio "Próxima · com quiz".
  - Demais: "com quiz" quando houver.
- Botão primário abaixo da lista: "Começar lição 02 →" (ou "Retomar lição 02 →" se ela é a última atividade).

**Regra da próxima lição** (nova função `nextLesson(catalog, progress, escopo)` em `lib/catalog.ts`, reutilizada nos itens 05 e 06): a primeira lição **não concluída** na ordem do catálogo, dentro do módulo; se todas estiverem concluídas, a primeira não concluída do módulo seguinte; se a trilha estiver completa, nenhuma.

**Tempo de leitura (dado novo):** hoje não existe. Calcular pelo número de palavras do Markdown da lição a ~200 palavras/min, arredondando para cima. **Decisão em aberto:** calcular no Go e expor no catálogo (`readingMinutes` no OpenAPI, recomendado, pois o catálogo não traz o corpo) ou deixar de fora nesta etapa.

**Arquivos:** [ModulePage.tsx](../../web/src/pages/ModulePage.tsx), [CatalogList.tsx](../../web/src/components/CatalogList.tsx) (vira a lista numerada do DESIGN.md), [lib/catalog.ts](../../web/src/lib/catalog.ts); se o tempo vier da API: OpenAPI → backend → `api/schema.d.ts`, pelo fluxo da skill `go-api-caminhos`.

**Aceite**
- [ ] A próxima lição está destacada e o botão leva a ela.
- [ ] Estados continuam distinguíveis sem cor (✓, seta, texto "revisar").
- [ ] `nextLesson` tem testes unitários: módulo vazio, parcialmente concluído, concluído e trilha concluída.

---

## 04 · Lição com o texto primeiro

**Problema:** no celular, **o primeiro parágrafo só aparece depois de uma tela inteira** de título, datas e quatro referências. O título aparece **duas vezes** (cabeçalho do card e `#` do Markdown). O texto fica dentro de um card com borda e margem dupla. "Para guardar" é só mais uma seção, e não há lição anterior/próxima.

**Proposta** (estrutura de cima para baixo)
1. Migalhas + "☆ Favoritar".
2. Desktop: sumário do módulo à esquerda (3 col) e coluna de leitura (≤640px). Celular: faixa "Idade Média · 1/3 ▾" que abre o sumário.
3. Barra de sinal, **uma linha de etiquetas**: natureza (com glifo), "9 min" e "4 fontes ↓" (âncora para o fim).
4. Título em Headline, **uma vez só**: o `#` inicial do Markdown é omitido quando igual ao título.
5. Corpo sem card, com seções numeradas a partir dos `##` (DESIGN.md › Seção de lição).
6. Quando existe (hoje em 13 das 33 lições), a seção "Para guardar" é renderizada como **bloco de resumo** (borda de 1.5px tinta, rótulo Label).
7. Fim: **Fontes** (lista completa, hoje no topo) e datas de publicação/revisão, depois a ação: "Fazer o quiz (3 perguntas) →" + "A lição é concluída quando você passa no quiz." (texto atual mantido).
8. Navegação "← Lição anterior" / "Próxima lição →" presa às bordas.

**Comportamento**
- O bloco editorial (natureza, datas, referências) continua completo, só muda de lugar: etiqueta no topo e detalhes no fim.
- Os termos do glossário no texto dependem de decisão de conteúdo (ver item 07).
- Chamadas numeradas no texto (`¹`) só se o conteúdo as marcar; não inferir.

**Arquivos:** [LessonPage.tsx](../../web/src/pages/LessonPage.tsx), [LessonArticle.tsx](../../web/src/components/LessonArticle.tsx) (remover o `Card`), [EditorialBlock.tsx](../../web/src/components/EditorialBlock.tsx) (variante compacta para o topo), [MarkdownBody.tsx](../../web/src/components/MarkdownBody.tsx) (pular o h1 duplicado, numerar `##`, bloco "Para guardar"), novo `components/LessonToc.tsx`. A mesma estrutura serve para [LibraryEntryPage.tsx](../../web/src/pages/LibraryEntryPage.tsx) e [TimelineEventPage.tsx](../../web/src/pages/TimelineEventPage.tsx), sem o sumário.

**Aceite**
- [ ] Em 375×812, o primeiro parágrafo da lição aparece sem rolar.
- [ ] O título aparece uma vez no DOM como `h1`.
- [ ] Todas as referências e datas continuam presentes na página.
- [ ] Os testes existentes de editorial ([editorial.test.tsx](../../web/src/pages/editorial.test.tsx)) seguem passando, ajustados só no que for posição.

---

## 05 · Quiz em sequência com resultado à vista

**Problema:** as mesmas referências da lição se repetem **antes das perguntas**. Ao clicar "Enviar respostas", **a parte visível da tela não muda**: o resultado ("2 de 3 · +97 XP · Aprovado") aparece lá embaixo e o foco fica no botão. Depois de aprovar não há "Próxima lição", só "Tentar de novo", e não há indicador de progresso.

**Proposta**
- **Uma pergunta por tela**, com cabeçalho "Quiz · A Igreja na Idade Média", contador "2 / 3" e barra segmentada (DESIGN.md › Quiz).
- Botões "← Anterior" e "Próxima →"; na última, "Enviar respostas →". As respostas podem ser revistas antes de enviar.
- Referências e bloco editorial saem do topo do quiz (continuam na lição; o quiz linka "← Voltar para a lição").
- **Tela de resultado** depois do envio: acertos em Numeral ("2/3"), "Aprovado · lição concluída" ou "Ainda não foi desta vez", XP ganho, lista das perguntas com ✓/✕ e explicação expansível, e as ações:
  - aprovado: **"Próxima lição: As Cruzadas →"** (via `nextLesson`) e "Refazer quiz";
  - reprovado: "Refazer quiz" e "Reler a lição".
- O histórico "Suas tentativas" continua disponível, recolhido, na tela de resultado.

**Comportamento**
- **A correção continua igual:** um único `POST /api/v1/quizzes/{id}/attempts` no envio; a API de leitura segue sem gabarito. A navegação entre perguntas é só estado local.
- Ao mostrar o resultado, o foco vai para o título do resultado (`tabIndex=-1`) e uma região `aria-live="polite"` anuncia "Você acertou 2 de 3. Aprovado."
- As setas e o `Enter` funcionam como hoje nos radios; "Próxima" fica desabilitado sem resposta.
- A pergunta atual fica na URL (`?q=2`) para o "voltar" do navegador funcionar entre perguntas.

**Arquivos:** [QuizPage.tsx](../../web/src/pages/QuizPage.tsx) (dividir em `QuizQuestionStep` e `QuizResult`), [quizReview.test.tsx](../../web/src/pages/quizReview.test.tsx).

**Aceite**
- [ ] Depois de enviar, o resultado está no topo da tela e recebe o foco.
- [ ] Aprovado mostra a próxima lição correta; sem próxima, mostra "Voltar à trilha".
- [ ] Nenhuma mudança no contrato da API.
- [ ] Testes cobrindo navegação entre perguntas, envio, aprovado e reprovado.

---

## 06 · "Continuar" aponta para a próxima lição

**Problema:** depois de passar no quiz, **"Continuar" ainda leva à lição já concluída**. O card "Continuar" é discreto e menor que o card de nível, que ocupa o espaço com um parágrafo explicando XP. Não há sinal de que existe lição para revisar.

**Proposta**
- **Regra do Continuar:** se a lição da última atividade **não** está concluída, continuar nela ("Continuar"). Se está concluída, sugerir `nextLesson` a partir dela ("Próxima lição"). Se a trilha acabou, sugerir a próxima trilha não iniciada ou esconder o bloco.
- O bloco vira o maior elemento da tela (DESIGN.md › Bloco "Continuar"): título da lição em Display, trilha · módulo · posição · tempo, "Começar →" ou "Retomar →".
- **Nível compacto** ao lado: "NÍVEL 01", "97/100 XP · falta 3". O texto explicativo atual do `LevelCard` é mantido **sem alteração**, atrás de um botão "?" (disclosure) com `aria-expanded`.
- **Aviso de revisão** quando houver: "1 lição para revisar · A Igreja na Idade Média (2/3) · Revisar →". Some quando não houver.
- Trilhas como lista numerada com contagem, como hoje.

**Arquivos:** [HomePage.tsx](../../web/src/pages/HomePage.tsx), [LevelCard.tsx](../../web/src/components/LevelCard.tsx), [lib/catalog.ts](../../web/src/lib/catalog.ts) (`nextLesson`, `reviewLessonSet` já existe).

**Aceite**
- [ ] Concluir uma lição e voltar ao Início sugere a próxima lição do módulo.
- [ ] O texto de XP é o mesmo de hoje, acessível pelo "?".
- [ ] O aviso de revisão aparece só quando `reviewLessonSet` não está vazio.
- [ ] Teste em [favoritesXp.test.tsx](../../web/src/pages/favoritesXp.test.tsx) ou novo teste da home cobrindo as três situações da regra.

---

## 07 · Glossário e linha do tempo navegáveis

**Problema:** o glossário mostra cerca de 30 verbetes **completos** (definição, Catecismo, "veja também", referências) numa rolagem só, sem índice. Os termos não são ligados a partir das lições. Na linha do tempo, os séculos não têm atalho.

**Proposta: glossário**
- Busca no topo (como hoje) + **índice A–Z**: letras com termos são links para a seção; letras sem termos aparecem apagadas (fio fino) e não são focáveis.
- Seções por letra: letra em Numeral à esquerda e termos à direita.
- Cada termo em **forma compacta**: termo, etiqueta de natureza e a primeira frase da definição. "▾" expande o verbete completo no lugar (`<details>` ou disclosure com `aria-expanded`).
- Abrir `/glossario#bispo` expande e rola até o termo (os ids já existem).

**Proposta: linha do tempo**
- **Faixa de séculos** no topo, fixa ao rolar no desktop (segmentos com o rótulo do século; o século visível fica em sinal). No celular, a faixa rola na horizontal.
- O agrupamento por século de [lib/century.ts](../../web/src/lib/century.ts) é mantido; cada grupo ganha um `id` para a âncora.

**Termos do glossário dentro das lições (decisão em aberto):**
- **Opção A (recomendada):** marcação explícita no Markdown, por exemplo `[Regra](glossario:regra)`, renderizada como termo pontilhado com popover. Exige mudança editorial e validação no Content Runtime (link para termo inexistente impede o servidor de subir, como já acontece com quizzes).
- **Opção B:** casamento automático pelo nome do termo. Sem trabalho editorial, mas com falsos positivos ("Papa" em contextos diferentes).

**Arquivos:** [GlossaryPage.tsx](../../web/src/pages/GlossaryPage.tsx), [TimelinePage.tsx](../../web/src/pages/TimelinePage.tsx), [MarkdownBody.tsx](../../web/src/components/MarkdownBody.tsx) (opção A), backend do Content Runtime (validação dos links).

**Aceite**
- [ ] Qualquer letra do glossário e qualquer século da linha do tempo estão a 1 clique.
- [ ] A busca continua filtrando e o índice reflete o resultado.
- [ ] `/glossario#<id>` abre o termo expandido.
- [ ] Testes em [libraryGlossary.test.tsx](../../web/src/pages/libraryGlossary.test.tsx) e [timeline.test.tsx](../../web/src/pages/timeline.test.tsx) atualizados.

---

## 08 · Acessibilidade e estados

**Problema (medido):**
- **O título da aba é sempre "Caminhos da Fé"**: histórico, abas e leitores de tela não distinguem lição de quiz.
- Não há link "pular para o conteúdo"; ao trocar de página na SPA, o foco não vai para o novo conteúdo.
- O carregamento é só um texto ("Carregando o quiz…") e a página "pula" quando o conteúdo chega.
- "Para revisar" vazio diz só "Nada para revisar.", sem próximo passo.

**Proposta**
- **Título por página:** `<página> · <contexto> · Caminhos da Fé` (ex.: "A Igreja na Idade Média · História da Igreja · Caminhos da Fé"; "Quiz: A Igreja na Idade Média · Caminhos da Fé"). Um hook `useDocumentTitle`.
- **Skip link** "Pular para o conteúdo" como primeiro elemento focável, visível só no foco, apontando para `<main id="conteudo" tabIndex={-1}>`.
- **Foco ao navegar:** a cada troca de rota, o foco vai para o `h1` da nova página (ou para o `main`), sem rolagem brusca. Não aplicar no primeiro carregamento.
- **Esqueletos** no lugar dos textos "Carregando…", com a forma do conteúdo (blocos em cor de fio fino), sem shimmer; pulso de opacidade desligado com `prefers-reduced-motion`. A mensagem textual fica para leitores de tela (`aria-busy` + texto `sr-only`).
- **Estados vazios com saída:** "Para revisar" vazio ganha a explicação "Quando você passar num quiz sem acertar tudo, a lição aparece aqui." e o link "Continuar <trilha> →". Favoritos vazio mantém o texto atual.
- **Erro e 404** conforme DESIGN.md › Estados globais.

**Arquivos:** [App.tsx](../../web/src/App.tsx), [CatalogQuery.tsx](../../web/src/components/CatalogQuery.tsx), todas as páginas (título e esqueleto), novo `hooks/useDocumentTitle.ts` e `components/Skeleton.tsx`, [ReviewPage.tsx](../../web/src/pages/ReviewPage.tsx).

**Aceite**
- [ ] Cada rota tem um título único e descritivo.
- [ ] O primeiro `Tab` em qualquer página mostra o skip link, e ele leva ao conteúdo.
- [ ] Depois de navegar, o leitor de tela anuncia o novo `h1`.
- [ ] Sem deslocamento de layout visível quando o conteúdo carrega.

---

## Fora do escopo

- Cores, fontes e tokens (definidos no DESIGN.md).
- Conteúdo editorial, regras de XP, critério de aprovação do quiz e contrato da API (exceto o `readingMinutes` opcional do item 03).
- Contas, login e sincronização (fora do MVP local).

## Decisões em aberto

1. **Tempo de leitura (item 03):** calcular no Go e expor no catálogo, ou adiar.
2. **Termos do glossário nas lições (item 07):** marcação explícita no Markdown (recomendado) ou casamento automático.
3. **Aplicar junto com o DESIGN.md ou depois:** recomenda-se implementar cada item já com os componentes do DESIGN.md (lista numerada, barra segmentada, etiquetas), para não refazer a mesma tela duas vezes.

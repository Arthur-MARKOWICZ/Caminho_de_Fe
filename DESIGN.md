---
name: Caminhos da Fé
description: Estudo do Catolicismo em grade suíça — clareza de cartaz, leitura de livro.
colors:
  # Tema claro (padrão)
  light-bg: "#F7F6F2"
  light-surface: "#FFFFFF"
  light-ink: "#111111"
  light-body: "#1F1F1D"
  light-muted: "#5A5A56"
  light-hairline: "#D6D4CC"
  light-signal: "#D42A18"
  light-on-signal: "#FFFFFF"
  light-correct: "#1E7A45"
  # Tema escuro — Azul-Noite
  dark-bg: "#0C1320"
  dark-surface: "#121B2B"
  dark-ink: "#ECEFF4"
  dark-body: "#D8DEE8"
  dark-muted: "#98A2B3"
  dark-hairline: "#26324A"
  dark-signal: "#FF6A4D"
  dark-on-signal: "#0C1320"
  dark-correct: "#6FD3A8"
typography:
  numeral:
    fontFamily: "Schibsted Grotesk Variable, Schibsted Grotesk, Arial, sans-serif"
    fontSize: "8rem"
    fontWeight: 800
    lineHeight: 0.85
    letterSpacing: "-0.06em"
  display:
    fontFamily: "Schibsted Grotesk Variable, Schibsted Grotesk, Arial, sans-serif"
    fontSize: "4.75rem"
    fontWeight: 800
    lineHeight: 0.9
    letterSpacing: "-0.045em"
  headline:
    fontFamily: "Schibsted Grotesk Variable, Schibsted Grotesk, Arial, sans-serif"
    fontSize: "3.5rem"
    fontWeight: 800
    lineHeight: 0.95
    letterSpacing: "-0.04em"
  title:
    fontFamily: "Schibsted Grotesk Variable, Schibsted Grotesk, Arial, sans-serif"
    fontSize: "1.75rem"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "-0.015em"
  section:
    fontFamily: "Schibsted Grotesk Variable, Schibsted Grotesk, Arial, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 700
    lineHeight: 1.25
    letterSpacing: "-0.01em"
  lead:
    fontFamily: "Source Serif 4 Variable, Source Serif 4, Georgia, serif"
    fontSize: "1.3125rem"
    fontWeight: 400
    lineHeight: 1.5
    letterSpacing: "0em"
  body:
    fontFamily: "Source Serif 4 Variable, Source Serif 4, Georgia, serif"
    fontSize: "1.125rem"
    fontWeight: 400
    lineHeight: 1.65
    letterSpacing: "0em"
  ui:
    fontFamily: "Schibsted Grotesk Variable, Schibsted Grotesk, Arial, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 500
    lineHeight: 1.4
    letterSpacing: "0em"
  label:
    fontFamily: "Schibsted Grotesk Variable, Schibsted Grotesk, Arial, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 700
    lineHeight: 1.3
    letterSpacing: "0.05em"
rounded:
  none: "0px"
spacing:
  "1": "4px"
  "2": "8px"
  "3": "12px"
  "4": "16px"
  "5": "20px"
  "6": "24px"
  "8": "32px"
  "10": "40px"
  "14": "56px"
  "20": "80px"
components:
  button-primary:
    backgroundColor: "{colors.light-signal}"
    textColor: "{colors.light-on-signal}"
    typography: "{typography.ui}"
    rounded: "{rounded.none}"
    padding: "14px 16px"
  button-primary-dark:
    backgroundColor: "{colors.dark-signal}"
    textColor: "{colors.dark-on-signal}"
    typography: "{typography.ui}"
    rounded: "{rounded.none}"
    padding: "14px 16px"
  button-secondary:
    backgroundColor: "transparent"
    textColor: "{colors.light-ink}"
    typography: "{typography.ui}"
    rounded: "{rounded.none}"
    padding: "12px 16px"
  tag-nature:
    backgroundColor: "transparent"
    textColor: "{colors.light-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.none}"
    padding: "3px 8px"
  quiz-option:
    backgroundColor: "transparent"
    textColor: "{colors.light-body}"
    typography: "{typography.ui}"
    rounded: "{rounded.none}"
    padding: "14px 0"
---

# Design System: Caminhos da Fé

> **Status:** especificação aprovada **antes** da implementação. Ela substitui o visual atual (shadcn neutro + Geist). Quando for aplicada, o código passa a ser a fonte da verdade e este arquivo deve ser revisado a partir do que foi construído.
> Esboços de referência: [.impeccable/mocks/decision/swiss.html](.impeccable/mocks/decision/swiss.html) (tema claro) e [.impeccable/mocks/swiss-dark/3-azul-noite-home.html](.impeccable/mocks/swiss-dark/3-azul-noite-home.html) / [3-azul-noite-licao.html](.impeccable/mocks/swiss-dark/3-azul-noite-licao.html) (tema escuro).

## Overview

**Creative North Star: "O cartaz que ensina"**

O Caminhos da Fé usa a disciplina do Estilo Tipográfico Internacional (a escola suíça dos cartazes em grade modular) para organizar um conteúdo que costuma chegar disperso. Uma grade de 12 colunas, numerais enormes, fios pretos e um único vermelho de sinal fazem o papel que ícones, ilustrações e cores decorativas fariam num app comum. O efeito é de seriedade sem solenidade: quem chega sem saber nada vê imediatamente onde está e o que vem depois, e quem quer estudo sério encontra um texto de livro, calmo, com fontes visíveis.

A grade é dona da moldura (cabeçalho, listas, aberturas de lição, progresso); a coluna de leitura é dona do texto. Dentro da coluna, nada compete com a leitura: serifa de livro, medida de ~68 caracteres, contraste alto. O visual recusa os clichês da categoria — azul-marinho com dourado, cruzes e vitrais decorativos, cards arredondados com sombra, gradientes, saudações com emoji — e a monotonia cinza do shadcn padrão.

Dois temas com a mesma estrutura: **claro** (papel de cartaz, tinta preta, vermelho de sinal) e **escuro Azul-Noite** (tinta azul profunda, texto branco frio, vermelho-coral). O tema escuro não é a inversão do claro: é o mesmo cartaz impresso em azul.

**Key Characteristics:**
- Grade de 12 colunas visível na composição; tudo alinha a ela.
- Hierarquia por tamanho e peso tipográfico, não por cor nem por caixa com sombra.
- Numerais grandes (01, 02, 03) como sistema de navegação e de posição.
- Uma única cor de sinal, reservada para ação e "você está aqui".
- Zero raio, zero sombra, zero gradiente. Profundidade só por fios.
- Gamificação discreta: nível e XP existem, mas nunca dominam a tela.

## Colors

Duas tintas e um sinal: o fundo, o texto e uma cor que só aparece quando é preciso agir ou se localizar.

### Primary
- **Vermelho de Sinal** (claro `#D42A18` · escuro `#FF6A4D`): botão principal, link "Retomar →", item atual em listas e sumários (numeral e seta), barra de abertura da lição (10px), arco do nível, segmento atual do progresso do quiz. Contraste sobre o fundo: 4,69:1 (claro) e 6,57:1 (escuro).
- **Texto sobre o sinal** (claro `#FFFFFF` · escuro `#0C1320`): rótulo de botões preenchidos com o sinal.

### Secondary
- **Verde de Acerto** (claro `#1E7A45` · escuro `#6FD3A8`): **exclusivo** do quiz e da revisão — resposta correta e explicação de acerto. Nunca é usado para navegação, sucesso genérico ou decoração.

### Neutral
- **Fundo** (claro `#F7F6F2` papel de cartaz · escuro `#0C1320` azul-noite): fundo de todas as telas.
- **Superfície** (claro `#FFFFFF` · escuro `#121B2B`): áreas que se destacam do fundo sem sombra — campo de busca, card de entrada do glossário aberto, popovers.
- **Tinta** (claro `#111111` · escuro `#ECEFF4`): títulos, numerais, fios principais (2px), barras de progresso preenchidas.
- **Texto corrido** (claro `#1F1F1D` · escuro `#D8DEE8`): corpo das lições, levemente mais suave que a tinta para leitura longa.
- **Secundário** (claro `#5A5A56` · escuro `#98A2B3`): metadados, rótulos, numerais de itens não atuais, descrições. 6,4:1 e 7,2:1.
- **Fio fino** (claro `#D6D4CC` · escuro `#26324A`): divisórias de linhas em listas, trilho vazio das barras de progresso. Nunca carrega texto.

### Named Rules
**A Regra do Sinal Único.** O vermelho aparece em no máximo ~10% de qualquer tela e só significa duas coisas: "faça isto" ou "você está aqui". Se um elemento vermelho não é nem ação nem posição atual, ele está errado.

**A Regra do Verde Fechado.** O verde só existe dentro do quiz e da revisão. Fora deles, sucesso é comunicado por marca (✓) e texto.

**A Regra da Marca antes da Cor.** Todo estado tem forma além de cor: concluída = ✓, atual = numeral em sinal + seta, bloqueado/não iniciado = barra vazia, incorreta = ✕ + rótulo "Incorreta". Ninguém depende de distinguir cores.

## Typography

**Display Font:** Schibsted Grotesk (fallback Arial, sans-serif)
**Body Font:** Source Serif 4 (fallback Georgia, serif)

**Character:** Uma grotesca de cartaz, pesada e apertada, para estruturar e orientar; uma serifa de livro, aberta e calma, para ler. A grotesca nunca é usada no texto corrido; a serifa nunca é usada em navegação ou rótulos.

Ambas existem como pacotes `@fontsource-variable/schibsted-grotesk` e `@fontsource-variable/source-serif-4` (substituem `@fontsource-variable/geist`).

### Hierarchy
- **Numeral** (800, 8rem desktop / 4.5rem mobile, lh 0.85, tracking −0.06em): nível na home ("03"), número da trilha na página de trilha.
- **Display** (800, 4.75rem desktop / 2.5rem mobile, lh 0.9, tracking −0.045em): título do bloco "Continuar" e título de página de trilha/curso.
- **Headline** (800, 3.5–4rem desktop / 2.25–2.5rem mobile, lh 0.92–0.95): título da lição, do verbete da biblioteca e do evento da linha do tempo.
- **Title** (700, 1.75rem / 1.375rem, lh 1.15): itens de lista de trilhas/módulos, pergunta do quiz.
- **Section** (700, 1.25rem, lh 1.25): subtítulos dentro da lição (`##`), sempre precedidos de fio de 2px e numeral em sinal ("01 Os mosteiros: São Bento").
- **Lead** (Source Serif 4, 400, 1.3125rem, lh 1.5): parágrafo de abertura da lição.
- **Body** (Source Serif 4, 400, 1.125rem desktop / 1.0625rem mobile, lh 1.65, máx. 68ch / 640px): texto corrido.
- **UI** (500, 0.9375rem, lh 1.4): navegação, botões, opções do quiz, metadados em linha.
- **Label** (700, 0.75rem, tracking 0.05em, MAIÚSCULAS): "CONTINUAR", "NÍVEL", "MÓDULO · IDADE MÉDIA", tags de natureza.

### Named Rules
**A Regra das Duas Vozes.** Grotesca orienta, serifa ensina. Se um texto precisa ser lido por mais de duas linhas, ele é serifa.

**A Regra do Tamanho que Manda.** Hierarquia é feita com tamanho e peso. Não use cor para hierarquia de títulos, nem itálico para ênfase estrutural.

## Layout

**Grade:** 12 colunas, gutter de 20px, margens laterais de 56px (desktop ≥1024px), 32px (tablet 640–1023px), 20px (mobile). Largura máxima do conteúdo: 1328px, centralizado.

**Ritmo:** escala de espaçamento de base 4 (4, 8, 12, 16, 20, 24, 32, 40, 56, 80). Distância entre blocos maiores da página: 40px; entre linhas de lista: 20px de padding vertical.

**Coluna de leitura:** máximo 640px (≈68 caracteres em 18px). Na lição desktop, a grade é `sumário (3 col) + coluna de leitura (≤7 col)`; o resto fica vazio de propósito.

**Responsivo:**
- **Desktop:** cabeçalho com marca em 2 linhas à esquerda e navegação à direita; home com "Continuar" em 7 col + nível em 4 col; listas em linhas de 4 colunas (numeral · título · progresso · contagem).
- **Tablet:** "Continuar" e nível empilham; a coluna de progresso da lista vai para baixo do título.
- **Mobile:** navegação vira menu (☰) em tela cheia com itens em Title; sumário da lição vira faixa "Módulo · 3/6" no topo com botão para abrir a lista; numerais caem de tamanho, nunca somem.

## Elevation & Depth

Sem sombras, em nenhum tema. A profundidade é construída só com fios e com a superfície:
- **Fio principal** (2px, cor Tinta): separa regiões maiores — sob o cabeçalho, topo de listas, antes de cada seção da lição.
- **Fio fino** (1px, cor Fio fino): separa linhas dentro de uma lista.
- **Barra de sinal** (10px, cor Sinal): abre o bloco "Continuar" e o título da lição. É a única "decoração" do sistema.
- **Superfície**: no máximo um nível acima do fundo, para campos e painéis sobrepostos (menu mobile, popover do glossário). Popovers ganham borda de 2px Tinta em vez de sombra.

### Named Rules
**A Regra do Plano.** Tudo é impresso no mesmo plano. Se um elemento parece flutuar, ele está errado.

## Shapes

Ângulo reto em tudo: botões, campos, tags, barras de progresso, popovers (`border-radius: 0`). As únicas curvas do sistema são o **arco do nível** (anel de 10px, que mostra a fração até o próximo nível) e a seta "→". Barras de progresso são retângulos segmentados, um segmento por lição, com 3px de espaço entre eles.

## Components

### Buttons
- **Forma:** retângulo reto (0px), sem borda arredondada, sem sombra.
- **Primário:** fundo Sinal, texto "Sobre o sinal", UI 800, padding 14px 16px, rótulo à esquerda e "→" à direita quando avança ("Próxima pergunta →"). Um por tela.
- **Secundário:** contorno 1.5px Tinta, texto Tinta, fundo transparente.
- **Link de ação:** texto Sinal em UI 700 com "→" ("Retomar →"). Usado em listas e no bloco "Continuar".
- **Hover:** primário escurece 8% (claro) / clareia 8% (escuro), sempre pelo token `--primary-hover` (classe `hover:bg-primary-hover`), nunca com opacidade; secundário inverte (fundo Tinta, texto Fundo). **Foco:** contorno 2px Sinal com offset 2px, sempre visível no teclado.

### Tags (natureza editorial)
- **Estilo:** contorno 1.5px Tinta, texto Label, sem preenchimento.
- **Natureza** recebe um glifo além do texto: **■ Doutrinária**, **▲ Histórica**, **● Interpretativa** (os rótulos vêm de `natureLabels`). Nunca cor diferente por natureza.
- **Metadados** (data de revisão, tempo de leitura): contorno em Fio fino, texto Secundário.

### Listas numeradas (trilhas, cursos, módulos, lições)
O componente principal do sistema; substitui os cards.
- **Linha:** `numeral (Title 52px, Secundário) · título (Title) + descrição (UI, Secundário) · barra de progresso segmentada · contagem "5/13"`.
- **Atual:** numeral e contagem em Sinal, contagem ganha "→".
- **Concluída:** barra cheia, contagem "10/10 ✓".
- Topo da lista com fio principal; linhas separadas por fio fino. Linha inteira é clicável; hover sublinha o título.

### Barra de progresso segmentada
Um segmento por lição. Preenchido = Tinta, altura total (26px em listas, 4px no quiz). Vazio = Fio fino, 3px. No quiz, o segmento da pergunta atual é Sinal.

### Bloco "Continuar"
Barra de sinal de 10px no topo, Label "CONTINUAR", título da lição em Display, linha de metadados (trilha · lição x/y · minutos) e "Retomar →". Ocupa 7 colunas no desktop. Some quando não há última atividade; a home começa direto pelas trilhas.

### Nível (gamificação)
Label "NÍVEL", numeral "03", texto Secundário "240/400 XP" e o arco do nível. Ocupa 4 colunas, à direita do "Continuar". No mobile vira uma linha só: "Nível 03 · 240/400 XP". Níveis **não têm nome** (XP mede estudo, não mérito espiritual); manter o texto explicativo atual do LevelCard em Body Secundário, recolhível. Ganho de XP aparece como texto discreto ao concluir lição ("+20 XP"), nunca como modal ou confete.

### Inputs / Fields
- **Estilo:** fundo Superfície, fio inferior 2px Tinta (sem caixa completa), texto UI, 0px de raio.
- **Foco:** o fio inferior vira Sinal.
- **Erro:** texto de erro em Tinta com "✕" à frente, abaixo do campo.

### Navigation
- **Cabeçalho:** marca "Caminhos / da Fé" em duas linhas (Title 800, tracking −0.025em) à esquerda; links em UI à direita, cor Secundário; atual em Tinta com sublinhado de 3px Sinal. Último item: alternador de tema "◑". Fio principal abaixo.
- **Migalhas** (lição, curso, módulo): "História da Igreja / Idade Média / **Lição 03**", UI Secundário, atual em Tinta.
- **Mobile:** "☰" abre o menu em tela cheia sobre Fundo; itens em Title com numerais 01–06; fechar com "✕".

### Sumário da lição (signature)
Coluna de 3 colunas à esquerda da lição: Label "MÓDULO · IDADE MÉDIA", fio principal, lista ordenada com numerais (01–06). Concluídas com "✓", atual em Tinta 700 com numeral em Sinal, futuras em Secundário. No mobile vira faixa colapsável no topo.

### Seção de lição
Fio principal de 2px, e então `numeral em Sinal + título Section` numa grade de 40px + resto. Os numerais das seções são gerados a partir dos `##` do Markdown.

### Referências
Seção "Fontes" no fim da lição, **agrupada por tipo de fonte** (Magistério, Escritura…), em UI 13px Secundário, autor em Tinta. Links abrem em nova aba, com "↗". Sem numeração enquanto o conteúdo não marcar chamadas `[n]` no texto (decisão de 25/11/2026; o plano de UX proíbe inferir chamadas).

### Termo do glossário no texto
Sublinhado pontilhado de 1.5px em Sinal. Ao tocar/clicar, abre popover (Superfície, borda 2px Tinta) com o termo em Title e a definição em Body.

### Quiz
- **Cabeçalho:** Label "QUIZ · IDADE MÉDIA" e o contador "1 / 4" à direita; barra segmentada de 4px.
- **Pergunta:** Title.
- **Opções:** linhas separadas por fio fino; letra (A, B, C) em UI 800 numa coluna de 30px; a linha inteira é alvo de clique (mín. 48px de altura).
- **Correta:** fio superior de 2px Verde, "✓" em Verde no lugar da letra (na tela de resultado), explicação com borda esquerda de 4px Verde, rótulo "CORRETA".
- **Incorreta:** "✕" no lugar da letra, rótulo "INCORRETA" em Tinta, explicação com borda esquerda tracejada de 4px Tinta.
- **Ação:** botão primário em largura total no mobile ("Próxima pergunta →", "Ver resultado →").

## Do's and Don'ts

### Do:
- **Do** alinhar tudo à grade de 12 colunas e manter margens vazias como parte da composição.
- **Do** usar numerais (01, 02…) para trilhas, módulos, lições, seções e perguntas.
- **Do** manter o texto corrido em Source Serif 4, 18px, linha 1.65, máximo 640px.
- **Do** dar a todo estado uma marca além da cor (✓, ✕, seta, segmento cheio/vazio).
- **Do** testar cada tela nos dois temas; o escuro é Azul-Noite `#0C1320`, nunca preto puro.
- **Do** respeitar `prefers-color-scheme` na primeira visita e guardar a escolha do "◑" em `localStorage`.

### Don't:
- **Don't** usar `border-radius`, `box-shadow`, gradientes ou desfoque, em nenhum componente.
- **Don't** usar ícones decorativos, cruzes, vitrais, pombas ou fotos de catedral como ornamento.
- **Don't** usar azul-marinho com dourado, nem cores diferentes para cada trilha.
- **Don't** usar o vermelho para alertas, decoração ou "erro" — ele é só ação e posição.
- **Don't** usar o verde fora do quiz e da revisão.
- **Don't** pôr a grotesca no texto corrido nem a serifa na navegação.
- **Don't** transformar XP em espetáculo: sem modais, confete, streaks ou contadores piscando.
- **Don't** dar nomes ou títulos aos níveis (ex.: "Discípulo"); nível é só um número.
- **Don't** usar cards em grade para listar conteúdo; listas são linhas numeradas.

## Telas

Todas compartilham o cabeçalho e a grade. Descrição no desktop; o mobile segue as regras de Layout.

### 1. Início (`/`)
1. Cabeçalho.
2. Linha superior: **Continuar** (7 col) + **Nível** (4 col, alinhado à direita). Sem última atividade: só o Nível, com um texto de boas-vindas em Lead: "Comece pela trilha 01".
3. **Trilhas** como lista numerada (01 Introdução ao Catolicismo, 02 História da Igreja, 03 Os sete sacramentos) com barra segmentada e contagem.
4. Rodapé de uma linha em Secundário: "**2** lições para revisar · **4** favoritos", cada um como link.

### 2. Trilha (`/trilhas/:trailId`)
Numeral da trilha gigante ("02") à esquerda em Numeral, título em Display ao lado, descrição em Lead. Abaixo, cursos como lista numerada. Se a trilha tem um só curso, mostra direto os módulos do curso.

### 3. Curso (`/…/cursos/:courseId`)
Migalhas, título em Display, e módulos como lista numerada; cada linha leva à página do módulo. *(Pendente: expandir a linha no lugar para mostrar as lições. Hoje toda trilha tem um curso só, então esta página só é alcançada por URL antiga.)*

### 4. Módulo (`/…/modulos/:moduleId`)
Título do módulo em Headline e lições como lista numerada: `01 · título · 9 min · ✓/→`. A lição atual fica marcada em Sinal. Botão primário "Começar lição 01 →" ou "Retomar lição 03 →".

### 5. Lição (`/…/licoes/:lessonId`)
1. Migalhas + "☆ Favoritar" à direita.
2. Sumário do módulo (3 col) | coluna de leitura (≤640px).
3. Barra de sinal de 10px, uma linha de tags (natureza com glifo · minutos · "N fontes ↓"), título em Headline, Lead. A data de revisão fica no fim, junto das fontes.
4. Seções numeradas, referências `[n]`, termos do glossário pontilhados.
5. Fim: bloco de resumo "Para guardar" (quando existe); fontes e datas; ação da lição (com quiz: botão primário "Fazer o quiz (N perguntas) →"; sem quiz: "Marcar como concluída"); e a navegação "← Lição anterior" / "Próxima lição →" presa às bordas, como link (não botão), abaixo da ação.

### 6. Quiz (`/…/licoes/:lessonId/quiz`)
Uma pergunta por tela, em coluna de 640px (largura total no mobile). Resultado final: numeral gigante com os acertos ("3/4"), texto "Aprovado" ou "Revise e tente de novo" em Title, lista das perguntas com ✓/✕, e "Voltar à lição" / "Próxima lição →".

### 7. Para revisar (`/revisar`)
Lista numerada das lições com quiz não aprovado, cada uma com a data da última tentativa e "Refazer quiz →". Vazio: "Nada para revisar." em Title e um link para continuar a trilha.

### 8. Favoritos (`/favoritos`)
Lista numerada agrupada por tipo (Lições, Biblioteca, Glossário) com rótulos Label. Remover com "✕ Remover" em texto, sem ícone de lixeira. Vazio: "Você ainda não favoritou nada." e explicação de onde fica o "☆".

### 9. Biblioteca (`/biblioteca` e `/biblioteca/:entryId`)
Índice: busca (campo com fio inferior) + filtros como tags clicáveis por classificação temática + lista numerada de verbetes com tag de natureza. Verbete: mesma estrutura da lição, sem sumário de módulo. *(Pendente: "Verbetes relacionados" no lugar do sumário; a API ainda não oferece esse dado.)*

### 10. Glossário (`/glossario`)
Índice alfabético: letras A–Z como faixa de navegação em Title; cada letra abre uma seção com a letra em Numeral à esquerda (3 col) e os termos à direita (termo em Section, definição em Body). Letras sem termos ficam em Fio fino e não são clicáveis.

### 11. Linha do tempo (`/linha-do-tempo` e `/…/:eventId`)
Eixo vertical por século: numeral do século em Headline ("XIII") à esquerda e eventos à direita como linhas com o ano em UI 800 e o título em Title. No desktop, uma faixa horizontal no topo mostra os séculos como segmentos (estilo barra de progresso), com o século visível em Sinal. Evento: mesma estrutura da lição, com o ano em Numeral antes do título.

### Estados globais
- **Carregando:** barras de Fio fino nas posições do conteúdo (sem shimmer animado; um pulso de opacidade de 1,2s no máximo, desligado com `prefers-reduced-motion`).
- **Erro:** "✕ Não foi possível carregar." em Title, explicação em Body e botão secundário "Tentar de novo".
- **404:** numeral "404" em Numeral, "Esta página não existe." e link "Voltar ao início →".

## Implementação (mapa para o código atual)

O app usa Tailwind v4 + shadcn com variáveis em [web/src/index.css](web/src/index.css). Ao aplicar o design, troque os valores do `:root` (claro) e `.dark` (escuro) assim:

| Variável shadcn | Claro | Escuro (Azul-Noite) |
|---|---|---|
| `--background` | `#F7F6F2` | `#0C1320` |
| `--foreground` | `#111111` | `#ECEFF4` |
| `--card` / `--popover` | `#FFFFFF` | `#121B2B` |
| `--primary` | `#D42A18` | `#FF6A4D` |
| `--primary-foreground` | `#FFFFFF` | `#0C1320` |
| `--muted-foreground` | `#5A5A56` | `#98A2B3` |
| `--border` / `--input` | `#D6D4CC` | `#26324A` |
| `--ring` | `#D42A18` | `#FF6A4D` |
| `--radius` | `0rem` | `0rem` |
| novo `--rule` (fio principal) | `#111111` | `#ECEFF4` |
| novo `--body` (texto corrido) | `#1F1F1D` | `#D8DEE8` |
| novo `--correct` | `#1E7A45` | `#6FD3A8` |
| novo `--primary-hover` | sinal 8% mais escuro (`color-mix`) | sinal 8% mais claro (`color-mix`) |

- Fontes: `--font-sans` = Schibsted Grotesk Variable; novo `--font-serif` = Source Serif 4 Variable, aplicado em `.lesson-body` e nos Leads.
- Tema: adicionar o alternador "◑" no cabeçalho, alternando a classe `.dark` no `<html>`, com padrão em `prefers-color-scheme`.
- O `Card` do shadcn deixa de ser usado para listar conteúdo; criar componentes `NumberedList`, `SegmentedProgress`, `NatureTag`, `LessonToc` e `LevelArc`.
- Contrastes verificados (WCAG AA): todo texto ≥ 4,5:1 nos dois temas; o vermelho de sinal fica em 4,69:1 (claro) e 6,57:1 (escuro).

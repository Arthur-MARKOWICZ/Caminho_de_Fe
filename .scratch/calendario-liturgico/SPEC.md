# SPEC: Calendário litúrgico — Caminhos da Fé

**Labels:** `calendario-liturgico`

## Problem Statement

O ano litúrgico (Advento, Natal, Quaresma, Páscoa, festas e solenidades) está previsto na seção 5.5 de `ideia-do-projeto.md`, mas não existe no produto. O aprendiz não sabe em que tempo litúrgico a Igreja está, não encontra conteúdo ligado à época e não há como marcar uma lição, termo ou evento como "do Advento" ou "da Páscoa".

## Solution

1. **Campo `liturgia` nos conteúdos:** lições, termos do glossário, entradas da biblioteca e eventos da linha do tempo ganham uma lista opcional de ids de tempos ou celebrações (ex.: `liturgia: [advento, imaculada-conceicao]`).
2. **Bloco na home:** tempo e semana atuais ("1ª semana do Advento"), cor litúrgica, celebração do dia (se houver) e até 3 conteúdos ligados — primeiro os da celebração do dia, depois os do tempo. Sem conteúdo ligado, só o resumo do tempo e o link para o calendário. No Tempo Comum, uma linha discreta.
3. **Página do calendário** do ano litúrgico e **página de cada tempo/celebração**.

## Implementation Decisions

- **Calendário:** Rito Romano, forma ordinária, calendário próprio do Brasil (CNBB).
- **Datas calculadas no servidor (Go)**, numa função pura: cômputo pascal, datas derivadas, transferências do Brasil, Tabela de Precedência das *Normas Universais sobre o Ano Litúrgico*. Nada é cadastrado à mão por ano.
- **"Hoje" é o dia civil** em America/Sao_Paulo; sem primeiras vésperas. A Vigília Pascal é celebração do Sábado Santo.
- **Faixa suportada:** anos litúrgicos de 1970 a 2100; fora disso, 404.
- **Ano litúrgico** começa no 1º Domingo do Advento; o calendário mostra o ciclo dominical (A/B/C) e o ferial (I/II).
- **Modelo preparado para o santoral desde a fase 1:** cada celebração tem grau (solenidade, festa, memória obrigatória, memória facultativa), regra de data (fixa dia/mês ou móvel relativa à Páscoa/Advento) e cor litúrgica.
- **Textos são conteúdo editorial:** tipo novo `liturgia` (um texto por tempo/celebração) com id estável, `natureza`, referências e metadados de revisão, passando por `pesquisa-fontes` e `editorial`. Mesmo modelo de versões e publicação dos demais conteúdos (issue 02e de `producao-web-inicial`), seed/export e CMS.
- **Celebração sem texto publicado** aparece no calendário, sem link.
- **Validação:** vínculo `liturgia` para id inexistente é erro (boot, seed, publicação). Ligar a uma celebração sem texto publicado é permitido.
- **Cor litúrgica:** indicador pequeno (marcador/faixa), sempre com o nome escrito; não muda o tema do site nem os tokens do DESIGN.md.
- **API contract-first:** `GET /api/liturgia/hoje`, `GET /api/liturgia/ano/{ano}`, `GET /api/liturgia/{id}` (skill `go-api-caminhos`).
- **Depende da 02e** (conteúdo no PostgreSQL) para não escrever o campo duas vezes.

## Fase 1 — conteúdo

- **Tempos (6):** Advento, Natal, Tempo Comum, Quaresma, Tríduo Pascal, Tempo Pascal.
- **Celebrações (28):** Imaculada Conceição, Natal, Sagrada Família, Santa Maria Mãe de Deus, Epifania, Batismo do Senhor, Apresentação do Senhor, Quarta-feira de Cinzas, São José, Anunciação, Domingo de Ramos, Quinta-feira Santa, Sexta-feira Santa, Vigília Pascal, Páscoa, Ascensão, Pentecostes, Santíssima Trindade, Corpus Christi, Sagrado Coração de Jesus, Natividade de São João Batista, São Pedro e São Paulo, Transfiguração, Assunção, Exaltação da Santa Cruz, Nossa Senhora Aparecida, Todos os Santos, Fiéis Defuntos, Cristo Rei.
- As transferências para o domingo no Brasil (Epifania, Ascensão, São Pedro e São Paulo, Assunção, Todos os Santos) são **regras a conferir contra a CNBB** na issue 01, não fatos assumidos.

## Fase 2 — santoral

Memórias obrigatórias e facultativas do Calendário Romano Geral + próprias do Brasil (fontes: calendário da CNBB, Missal Romano). Não o Martirológio Romano inteiro.

## Ordem

| # | Issue | Bloqueada por | Status |
|---|---|---|---|
| 01 | Cálculo do calendário litúrgico | — | ready-for-agent |
| 02 | Tipo de conteúdo `liturgia` e campo `liturgia` | 02e (producao-web-inicial) | blocked |
| 03 | API do calendário litúrgico | 01, 02 | blocked |
| 04 | Bloco do tempo litúrgico na home | 03 | blocked |
| 05 | Página do calendário e de cada tempo/celebração | 03 | blocked |
| 06 | Textos editoriais da fase 1 e vínculos | 02 | blocked |
| 07 | Liturgia no CMS | 02, 02h (producao-web-inicial) | blocked |
| 08 | Fase 2: santoral | 01–06 | needs-triage |

## Testing Decisions

- Cálculo: testes de tabela com datas conferidas contra o calendário publicado pela CNBB, incluindo anos com conflitos (Imaculada Conceição no domingo do Advento, Anunciação/São José na Semana Santa) e o caso de hoje: 29/11/2026 = 1º Domingo do Advento, início do ano litúrgico 2027 (Ano B, ciclo ferial I).
- API: `httptest` com relógio injetado.
- Front: testes de componente do bloco da home e das páginas.

## Out of Scope

- Texto das leituras da missa (direitos autorais do Lecionário da CNBB) e links para elas.
- Primeiras vésperas / dia litúrgico começando na véspera.
- Grade mensal do calendário.
- Calendários de outros países, ritos ou a forma extraordinária.
- Martirológio Romano completo.

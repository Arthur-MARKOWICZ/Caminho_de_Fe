# 01: Cálculo do calendário litúrgico

**What to build:** Dado qualquer dia entre os anos litúrgicos de 1970 e 2100, o sistema sabe em que tempo litúrgico e semana ele cai, qual a cor litúrgica, quais os ciclos (dominical A/B/C e ferial I/II) e qual celebração da fase 1 se celebra nele, seguindo o calendário do Brasil (CNBB). É uma função pura no backend, sem banco e sem HTTP, verificável só por testes.

**Labels:** `calendario-liturgico`

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

## Modelo
- [ ] Tempos: Advento, Natal, Tempo Comum (duas partes), Quaresma, Tríduo Pascal, Tempo Pascal — com início e fim calculados
- [ ] Celebração com id estável, nome, grau (solenidade, festa, memória obrigatória, memória facultativa), regra de data (fixa dia/mês ou móvel relativa à Páscoa ou ao Advento) e cor litúrgica — pronto para receber o santoral na 08 só com dados novos
- [ ] Definição dos 6 tempos e 28 celebrações da fase 1 (lista no SPEC) como dados, não espalhados em código

## Cálculo
- [ ] Data da Páscoa pelo cômputo eclesiástico gregoriano e todas as datas móveis derivadas (Cinzas, Ramos, Tríduo, Ascensão, Pentecostes, Trindade, Corpus Christi, Sagrado Coração, Cristo Rei)
- [ ] 1º Domingo do Advento como início do ano litúrgico; Batismo do Senhor como fim do Natal
- [ ] Nome do dia/domingo e semana ("1º Domingo do Advento", "XXX Domingo do Tempo Comum", "3ª semana da Quaresma"), incluindo o retorno correto da numeração do Tempo Comum depois de Pentecostes
- [ ] Ciclo dominical A/B/C e ciclo ferial I/II do ano litúrgico
- [ ] Regras próprias do Brasil conferidas contra a CNBB antes de implementar (transferência para o domingo de Epifania, Ascensão, São Pedro e São Paulo, Assunção, Todos os Santos; Nossa Senhora Aparecida como solenidade em 12/10) e a fonte registrada no código ou nos testes
- [ ] Tabela de Precedência das *Normas Universais sobre o Ano Litúrgico*: quem vence quando duas celebrações caem no mesmo dia e as transferências (ex.: Imaculada Conceição num domingo do Advento; São José e Anunciação na Semana Santa ou Oitava da Páscoa)
- [ ] Datas fora de 1970–2100 retornam erro explícito
- [ ] "Hoje" recebido de fora (relógio injetável); a conversão para America/Sao_Paulo fica na borda (issue 03)

## Testes
- [ ] Testes de tabela com vários anos conferidos contra o calendário publicado pela CNBB, cada caso citando a fonte
- [ ] Datas da Páscoa conhecidas (amostra de anos, incluindo extremos da faixa)
- [ ] Anos com conflito de precedência e transferência
- [ ] 29/11/2026 = 1º Domingo do Advento, cor roxa, início do ano litúrgico 2027, Ano B, ciclo ferial I
- [ ] Todo dia da faixa pertence a exatamente um tempo (teste de propriedade sobre a faixa inteira)

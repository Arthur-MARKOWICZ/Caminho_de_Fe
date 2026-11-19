# Avaliador — g1 (trilha Introdução + Glossário)

Método: em 2026-11-18 baixei de novo, por conta própria, as páginas de `vatican.va` necessárias e comparei o texto de cada § com o item. As páginas foram: Catecismo p1s1c2, p1s2 (185–197), p1s2c1, p1s2cap2, p1s2cap3, p2s1cap1 (1076–1134), p2s2cap1 (1210–1419 e 1420–1532), p2s2cap3, p3s1cap3, p3s2cap1; *Christus Dominus*; *In unitate fidei*; Jubileu 2000 (1525–1550). Não usei nenhuma fonte fora da lista branca.

## Vereditos sobre o revisor
| id | veredito | justificativa | sugestão corrigida (se houver) |
|---|---|---|---|
| R-g1-001 | confirmado (🔴) | O §891 condiciona a infalibilidade do Papa a "quando [...] proclama, por um acto definitivo, um ponto de doutrina respeitante à fé ou aos costumes". O item corta essa condição, e também a do corpo dos bispos ("quando exerce o seu Magistério supremo"). Isso deforma um ponto doutrinário e contradiz `o-magisterio.md:46`. | A sugestão do revisor está correta. |
| R-g1-002 | confirmado (🟡) | O §195 fala em "grande autoridade", mas a lição (l. 60) só diz "vem dos dois primeiros concílios". O gabarito continua inequívoco. A falha é só a palavra "autoridade", que não aparece na lição. | Prefira mudar o prompt para "Segundo a lição, de onde vem o Símbolo de Niceia-Constantinopla?", que é a edição menor. |
| R-g1-003 | confirmado (🟡) | O §869 diz "Cristo é quem a governa por meio de Pedro e dos outros apóstolos [...] o Papa e o colégio dos bispos". A lição omite o sujeito, que é Cristo. | A sugestão está correta. |
| R-g1-004 | confirmado (🟡) | O §892 diz "prestar o assentimento religioso do seu espírito". "Da inteligência" não está no texto e aparece colado a uma citação entre aspas. | A sugestão está correta. |
| R-g1-005 | falso positivo | A página do Jubileu diz que a recusa de Lutero "portò alla Bolla di Leone X 'Exsurge Domine' del 15 giugno 1520". Dizer que Leão X "respondeu com a bula *Exsurge Domine*, de 1520" é verdadeiro. É uma simplificação, sem mudança de sequência. Também não há incoerência: o resumo da própria lição `reforma-protestante.md:58` usa a mesma fórmula ("Leão X respondeu com *Exsurge Domine* (1520)"). Acrescentar o *Postquam* seria só uma melhoria opcional (🟢). | — |
| R-g1-006 | confirmado (🟡) | O registro (cisma #2) usa a página JUB ("lo scisma della Chiesa d'Inghilterra"), mas ela não entrou em `referencias`. A menção "citado nas lições" procede (`reforma-protestante.md:40`). | A sugestão está correta. |
| R-g1-007 | confirmado (🟡) | O registro (indulgencia #3) traz a JUB ("il 31 ottobre del 1517 le 95 tesi sulle indulgenze"), mas ela não aparece no frontmatter. | A sugestão está correta. |
| R-g1-008 | confirmado (🟡) | `fontes/glossario.md` (heresia) tem só as linhas #1 e #2, ambas do §2089. A frase sobre "grupos medievais" não tem registro. A origem provável é `a-igreja-medieval.md:44`, sobre os cátaros, atribuída a Bento XVI. | Prefira retirar a frase. Um termo doutrinário do glossário não precisa de exemplo histórico sem fonte própria. |
| R-g1-009 | confirmado (🟡) | O §1131 diz "Os sacramentos são sinais eficazes da graça, instituídos por Cristo e confiados à Igreja". O item põe a frase no singular entre aspas, e a citação deixa de ser literal. | A sugestão está correta. |
| R-g1-010 | confirmado (🟡) | O §97 diz "constituem um único depósito sagrado da Palavra de Deus" e o §86 diz "haurindo deste depósito único da fé tudo quanto propõe". O conteúdo está certo, mas faltam o registro e a citação. | A sugestão está correta. |
| R-g1-011 | confirmado (🟡) | O §883 diz "em união com o pontífice romano [...] como sua cabeça". O §891 também diz "chefe do colégio episcopal". O conteúdo está certo, mas falta o registro. | A sugestão está correta. Também é possível citar o §891. |
| R-g1-012 | confirmado (🟡, limítrofe) | O fato está correto: CD 20 diz "o sagrado Concílio Ecuménico declara". A falha é só a lacuna no registro, e o impacto é mínimo. | A sugestão está correta. |

## Achados novos
| id | gravidade | arquivo:linha | trecho atual | problema | fonte (URL) e o que ela diz | sugestão |
|---|---|---|---|---|---|---|
| A-g1-001 | 🟡 | content/quizzes/a-biblia.yaml:26; content/quizzes/escritura-e-tradicao.yaml:24; content/quizzes/estrutura-da-igreja.yaml:24 | "(CIC §105–106; Dei Verbum 11)"; "(CIC §76; Dei Verbum 7)"; "(CIC §1554; Lumen Gentium 28)" | As explicações citam documentos conciliares que não estão em `referencias` do quiz. Em `a-biblia` o frontmatter só traz o catecismo. Em `escritura-e-tradicao` ele traz DV 9–10, mas não DV 7. Em `estrutura-da-igreja` não há LG. Com isso, os metadados ficam incoerentes com o texto (critério 8). O conteúdo está correto: o CIC §76, §106 e §1554 confirmam as respectivas afirmações. | https://www.vatican.va/archive/cathechism_po/index_new/p1s1c2_50-141_po.html §76: "A transmissão do Evangelho [...] fez-se de duas maneiras". https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1554 (lição e registro `estrutura-da-igreja` #13 citam LG 28). | Acrescentar ao frontmatter de cada quiz a referência `concilio` correspondente (DV 11; DV 7; LG 28, com a URL do LG). Outra saída é tirar das explicações a citação conciliar e deixar só o CIC. |

Não encontrei mais nada na amostra. Conferi todas as afirmações doutrinárias e as datas dos itens abaixo contra o texto do § citado, e todas batem.

## Amostra auditada
São 17 dos 40 itens sem apontamento (~42%), com prioridade para quizzes e itens doutrinários.
- content/quizzes/quem-e-jesus-cristo.yaml: 3 perguntas. Gabarito, distratores e explicações conferem com o CIC §430, §436, §464 e §469.
- content/quizzes/a-santissima-trindade.yaml: 3 perguntas, conferidas com o CIC §233, §252, §253 e §254. Não há pegadinha.
- content/quizzes/a-biblia.yaml: 3 perguntas, conferidas com o CIC §105–106, §125 e §138. Ver A-g1-001.
- content/quizzes/escritura-e-tradicao.yaml: 3 perguntas, conferidas com o CIC §76, §82 e §83. Ver A-g1-001.
- content/quizzes/o-magisterio.yaml: 3 perguntas, conferidas com o CIC §85, §86 e §88.
- content/quizzes/estrutura-da-igreja.yaml: 3 perguntas, conferidas com o CIC §872 e §882. Ver A-g1-001.
- content/lessons/quem-e-jesus-cristo.md: 20 afirmações, todas conferidas (§423, 430, 436, 446, 454, 455, 457–459, 461, 464, 469, 481, 571, 638, 639 "por volta do ano 56", 681–682). A mistura de história com fé está sinalizada na l. 24.
- content/lessons/a-santissima-trindade.md: 18 afirmações, todas conferidas (§232–234, 237, 240, 243 "Paráclito (Defensor)", 245 "381", 249 "liturgia eucarística", 250, 252–255, 258, 262, 265, 267).
- content/lessons/a-biblia.md: 14 afirmações, todas conferidas (§103, 105–108, 120 "46 (45 [...])/27", 125, 131, 133, 138, 140).
- content/lessons/escritura-e-tradicao.md: amostra de 8 (§76, 77, 82, 83, 84, 97, 120, DV 9).
- content/lessons/o-magisterio.md: 14 afirmações, todas conferidas (§85, 86, 88–92, 884, 888, 890–892). Só confirmou R-g1-004.
- content/glossary/transubstanciacao.md: conferido com o §1376 ("de modo conveniente e apropriado, transubstanciação").
- content/glossary/ex-opere-operato.md: conferido com o §1128.
- content/glossary/carater-sacramental.md: conferido com o §1121, §1304 e §1582.
- content/glossary/concilio-ecumenico.md: conferido com o §884 e com *In unitate fidei* n. 4 ("Concílio Ecuménico, ou seja, universal"). O tipo `magisterio` está correto.
- content/glossary/dogma.md: conferido com o §88–89.
- content/glossary/graca.md: conferido com o §1996, §1997 e §1129.
- content/glossary/sucessao-apostolica.md: conferido com o §861–862.

## Calibragem
alto — O revisor acertou 11 dos 12 apontamentos e citou os trechos das fontes com exatidão, nas URLs certas. O único falso positivo (R-g1-005) é uma simplificação verdadeira que ele classificou com rigor excessivo. A gravidade 🔴 foi usada só onde cabia (R-g1-001). Na amostra de 17 itens, que conferi por conta própria, ele deixou passar apenas uma lacuna de metadados de baixa gravidade (A-g1-001) e nenhum erro de fato, doutrina ou gabarito.

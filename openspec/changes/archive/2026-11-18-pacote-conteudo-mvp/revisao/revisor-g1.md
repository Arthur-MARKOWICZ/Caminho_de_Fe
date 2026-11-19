# Revisor — g1 (trilha Introdução + Glossário)

Escopo: 10 lições, 10 quizzes, 30 termos de glossário (50 itens). Registros conferidos: `fontes/introducao.md` e `fontes/glossario.md`.

Método: baixei em 2026-11-17 todas as páginas de `vatican.va` citadas nos registros (Catecismo: Prólogo, p1s1c2, p1s1c3, p1s2, p1s2c1, p1s2cap2, p1s2cap3, p2s1cap1 1066/1076, p2s2cap1 1210/1420, p2s2cap3, p3s1cap3, p3s2cap1; Dei Verbum; Lumen Gentium; Christus Dominus; *In unitate fidei*; página do Jubileu 2000 (1525–1550); *Memória e reconciliação*). Comparei cada § citado com o texto do item. Todas as URLs ficam no domínio aprovado `vatican.va` (Nível 1).

## Apontamentos
| id | gravidade | arquivo:linha | trecho atual | problema | fonte (URL) e o que ela diz | sugestão |
|---|---|---|---|---|---|---|
| R-g1-001 | 🔴 | content/glossary/infalibilidade.md:13 | "Dele goza o Papa, como chefe do colégio dos bispos, por força do seu ofício, e também o corpo dos bispos [...] sobretudo num concílio ecumênico (CIC §891)." | A frase do §891 foi cortada antes da condição ("quando [...] proclama, por um acto definitivo"). Sem ela, o leitor pode entender que o Papa é infalível em tudo o que diz. Isso muda o sentido de um item doutrinário. Também fica incoerente com a lição `o-magisterio` (l. 46 e 60), que traz a condição. | https://www.vatican.va/archive/cathechism_po/index_new/p1s2cap3_683-1065_po.html §891: o Papa goza da infalibilidade "quando, na qualidade de pastor e doutor supremo [...] proclama, por um acto definitivo, um ponto de doutrina respeitante à fé ou aos costumes". Para o corpo dos bispos, vale "quando exerce o seu Magistério supremo em união com o sucessor de Pedro". | "Dele goza o Papa, por força do seu ofício, **quando** proclama por um ato definitivo uma doutrina sobre fé ou costumes, como pastor e mestre supremo de todos os fiéis; e também o corpo dos bispos, quando exerce o Magistério supremo unido ao sucessor de Pedro, sobretudo num concílio ecumênico (CIC §891)." |
| R-g1-002 | 🟡 | content/quizzes/fundamentos-da-fe-crista.yaml:29 | "de onde vem a autoridade do Símbolo de Niceia-Constantinopla?" | A pergunta cobra "autoridade", mas a lição (l. 60) não usa essa palavra: só diz que o Símbolo "vem dos dois primeiros concílios ecumênicos". A resposta certa ainda dá para deduzir, mas o brief exige que toda pergunta tenha resposta na própria lição. | https://www.vatican.va/archive/cathechism_po/index_new/p1s2_185-197_po.html §195: "deve a sua grande autoridade ao facto de ser proveniente desses dois primeiros concílios ecuménicos (dos anos de 325 e 381)". | Na lição l. 60, trocar por: "deve sua grande autoridade ao fato de vir dos dois primeiros concílios ecumênicos [...]". Outra saída é mudar o prompt para "Segundo a lição, de onde vem o Símbolo de Niceia-Constantinopla?". |
| R-g1-003 | 🟡 | content/lessons/o-que-e-a-igreja.md:49 | "**Apostólica**: [...] é governada por meio de Pedro e dos outros apóstolos, presentes nos seus sucessores, o Papa e os bispos (CIC §869)." | A paráfrase deixou de fora quem governa, que no Catecismo é Cristo. Na voz passiva, parece que o governo é de Pedro e dos apóstolos. Isso perde uma nuance doutrinal, ainda mais porque a mesma seção (l. 44) diz que é Cristo quem dá à Igreja as quatro notas. | p1s2cap3_683-1065_po.html §869: "Cristo é quem a governa por meio de Pedro e dos outros apóstolos, presentes nos seus sucessores, o Papa e o colégio dos bispos". | "[...] Cristo a governa por meio de Pedro e dos outros apóstolos, presentes nos seus sucessores, o Papa e o colégio dos bispos (CIC §869)." |
| R-g1-004 | 🟡 | content/lessons/o-magisterio.md:49 | "os fiéis devem dar-lhe o "assentimento religioso" da inteligência" | Imprecisão: o § citado fala em assentimento religioso "do seu espírito", não "da inteligência". Como a expressão está ao lado de uma citação entre aspas, o leitor pode tomá-la como parte do texto do Catecismo. | p1s2cap3_683-1065_po.html §892: "devem os fiéis «prestar o assentimento religioso do seu espírito», o qual, embora distinto do assentimento da fé, é, no entanto, seu prolongamento". | "os fiéis devem dar-lhe o "assentimento religioso do seu espírito", que é distinto do assentimento de fé [...]". |
| R-g1-005 | 🟡 | content/glossary/reforma.md:16 | "e que o Papa Leão X respondeu com a bula *Exsurge Domine*, de 1520" | Simplificação que muda a sequência. Segundo a página, a primeira resposta de Roma foi o decreto *Postquam* (1518). A *Exsurge Domine* veio depois, quando Lutero se recusou a se retratar. Também fica incoerente com a lição `reforma-protestante` (l. 32–38), que dá a sequência certa. | https://www.vatican.va/jubilee_2000/pilgrim/documents/ju_gp_15052000-6_it.html: "La risposta romana a Lutero si concretizzò nell'intervento di Leone X [...] con il decreto "Postquam" del 9 novembre del 1518"; "Il suo rifiuto portò alla Bolla [...] "Exsurge Domine" del 15 giugno 1520". | "[...] e que Leão X respondeu primeiro com o decreto *Postquam* (1518) e, diante da recusa de Lutero em se retratar, com a bula *Exsurge Domine* (1520)." |
| R-g1-006 | 🟡 | content/glossary/cisma.md:13 | "Um exemplo histórico citado nas lições é o cisma da Igreja da Inglaterra, no século XVI." | Afirmação histórica sem referência no item: o frontmatter só traz CIC §2089. O registro (cisma #2) usa a página do Jubileu, mas ela não entrou em `referencias`. | ju_gp_15052000-6_it.html (pontificado de Clemente VII, 1523–1534): "lo scisma della Chiesa d'Inghilterra a motivo del non concesso divorzio ad Enrico VIII". | Acrescentar a `referencias` o item `tipo: outra`, com a citação "Santa Sé, Jubileu 2000, Il Giubileo viaggio nella Storia (1525–1550)" e a URL acima. |
| R-g1-007 | 🟡 | content/glossary/indulgencia.md:13 | "Martinho Lutero publicou, em 1517, 95 teses sobre as indulgências." | Mesmo problema: a data histórica não tem referência no frontmatter. O registro (indulgencia #3) aponta a página do Jubileu, que não foi listada. | ju_gp_15052000-6_it.html: "Martin Lutero a pubblicare il 31 ottobre del 1517 le 95 tesi sulle indulgenze". | Acrescentar a referência `tipo: outra` com a página do Jubileu, como em `reforma.md`. |
| R-g1-008 | 🟡 | content/glossary/heresia.md:13 | "quando se fala de grupos medievais que retomavam antigas heresias" | Afirmação sem registro: não há linha no registro `glossario.md` nem referência no item. Ela vem da lição `a-igreja-medieval` (l. 44, cátaros, atribuída a Bento XVI). | Não há fonte para isso no registro do glossário. A lição `a-igreja-medieval.md:44` atribui o dado a Bento XVI. | Retirar a frase ou trocar por "como na lição sobre a Igreja medieval, que menciona os cátaros" e citar a mesma fonte da lição. |
| R-g1-009 | 🟡 | content/glossary/sacramento.md:11 | "um "sinal eficaz da graça, instituído por Cristo e confiado à Igreja" (CIC §1131)" | A frase entre aspas não é literal: o Catecismo usa o plural. Aspas indicam citação exata. | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1131: "Os sacramentos são sinais eficazes da graça, instituídos por Cristo e confiados à Igreja". | Tirar as aspas e manter a paráfrase, ou citar no plural: os sacramentos são "sinais eficazes da graça, instituídos por Cristo e confiados à Igreja". |
| R-g1-010 | 🟡 | content/glossary/deposito-da-fe.md:13 | "Por isso a Igreja fala de Escritura e Tradição como um único depósito, do qual o Magistério tira o que propõe como revelado." | Afirmação sem registro: o registro e as `referencias` só trazem o §84. A frase é sustentada pelos §97 e §86, que não estão citados. O conteúdo está correto. | https://www.vatican.va/archive/cathechism_po/index_new/p1s1c2_50-141_po.html §97: "constituem um único depósito sagrado da Palavra de Deus". §86: "haurindo deste depósito único da fé tudo quanto propõe à fé como divinamente revelado". | Pôr "(CIC §86, §97)" ao fim da frase, mudar a citação para "CIC §84, §86, §97" e acrescentar as linhas no registro. |
| R-g1-011 | 🟡 | content/glossary/papa.md:13 | "Ele é a cabeça do colégio dos bispos." | Afirmação sem registro e sem referência: o item só cita o §882. O conteúdo está correto. | p1s2cap3_683-1065_po.html §883: o colégio "não tem autoridade a não ser em união com o pontífice romano [...] como sua cabeça". | Acrescentar "(CIC §883)" e incluir o §883 na citação. |
| R-g1-012 | 🟡 | content/lessons/o-que-e-a-igreja.md:32 | "O Concílio Vaticano II — um concílio ecumênico, isto é, [...]" | Afirmação sem registro: as linhas de `o-que-e-a-igreja` só sustentam a definição (§884) e a data (LG). Que o Vaticano II é ecumênico não está registrado. O fato está certo. | https://www.vatican.va/archive/hist_councils/ii_vatican_council/documents/vat-ii_decree_19651028_christus-dominus_po.html n. 20: "o sagrado Concílio Ecuménico declara [...]". | Acrescentar a linha ao registro, com CD 20 como fonte. Opcional: citar CD 20 na lição. |

## Itens sem apontamento
Conferi as afirmações doutrinárias e as datas de todos os itens. Nas demais, conferi tudo o que estava no registro e as glosas mais relevantes.

- content/lessons/o-que-e-o-catolicismo.md — conferido: 13 afirmações (todas; §1–3, 11, 13, 816, 819, 830–831, 838, 870)
- content/quizzes/o-que-e-o-catolicismo.yaml — 3 perguntas: gabarito, distratores e explicações ok
- content/lessons/quem-e-jesus-cristo.md — conferido: 20 afirmações (todas, incluindo as históricas do §423 e "por volta do ano 56", §639). A mistura de dado histórico com confissão de fé está sinalizada no texto (l. 24).
- content/quizzes/quem-e-jesus-cristo.yaml — 3 perguntas ok
- content/lessons/o-que-e-a-igreja.md — conferido: 20 afirmações (todas). Exceções: R-g1-003 e R-g1-012.
- content/quizzes/o-que-e-a-igreja.yaml — 3 perguntas ok
- content/lessons/fundamentos-da-fe-crista.md — conferido: 16 afirmações (todas; datas 325/381 batem com §195)
- content/quizzes/fundamentos-da-fe-crista.yaml — Q1 e Q2 ok. Q3: ver R-g1-002.
- content/lessons/a-santissima-trindade.md — conferido: 18 afirmações (todas; 381 bate com §245). A citação de 2Cor 13,13 tem 1 frase, com referência: aceitável.
- content/quizzes/a-santissima-trindade.yaml — 3 perguntas ok
- content/lessons/a-biblia.md — conferido: 14 afirmações (todas; 46/45/27 batem com §120 e §138)
- content/quizzes/a-biblia.yaml — 3 perguntas ok. O distrator "39 + 27" é claramente errado segundo a lição.
- content/lessons/escritura-e-tradicao.md — conferido: 13 afirmações (todas; DV 7–10 e CIC §74–97)
- content/quizzes/escritura-e-tradicao.yaml — 3 perguntas ok
- content/lessons/o-magisterio.md — conferido: 14 afirmações (todas). Exceção: R-g1-004.
- content/quizzes/o-magisterio.yaml — 3 perguntas ok
- content/lessons/estrutura-da-igreja.md — conferido: 22 afirmações (todas). Amostra de LG 22, 23, 25, 28, 29 com o texto do LG.
- content/quizzes/estrutura-da-igreja.yaml — 3 perguntas ok
- content/lessons/igreja-particular-e-paroquia.md — conferido: 15 afirmações (todas; CD 11 e 30 com o texto do decreto)
- content/quizzes/igreja-particular-e-paroquia.yaml — 3 perguntas ok
- content/glossary/bispo.md — 3 afirmações (todas)
- content/glossary/canon.md — 2 (todas)
- content/glossary/carater-sacramental.md — 3 (todas; §1121, §1304, §1582)
- content/glossary/catecismo.md — 3 (todas)
- content/glossary/concilio-ecumenico.md — 3 (todas; IUF n. 4 e §884; tipo `magisterio` correto)
- content/glossary/credo.md — 2 (todas)
- content/glossary/crisma.md — 3 (todas)
- content/glossary/diacono.md — 3 (todas)
- content/glossary/diocese.md — 3 (todas)
- content/glossary/dogma.md — 2 (todas)
- content/glossary/eucaristia.md — 4 (todas)
- content/glossary/ex-opere-operato.md — 1 (toda; §1128)
- content/glossary/graca.md — 3 (todas)
- content/glossary/leigo.md — 2 (todas)
- content/glossary/liturgia.md — 3 (todas)
- content/glossary/magisterio.md — 3 (todas)
- content/glossary/missa.md — 1 (toda; §1332)
- content/glossary/paroquia.md — 3 (todas)
- content/glossary/presbitero.md — 3 (todas)
- content/glossary/sucessao-apostolica.md — 2 (todas)
- content/glossary/tradicao.md — 3 (todas)
- content/glossary/transubstanciacao.md — 2 (todas)

Coerência glossário × lições (todas as trilhas): conferi o uso de transubstanciação (`concilio-de-trento`), sucessão apostólica (`jesus-e-os-apostolos`), caráter (`ordem`), ex opere operato e sete sacramentos (`o-que-sao-sacramentos`), Crisma (`confirmacao`), Missa/*missio* (`eucaristia`, `eucaristia-na-missa`), concílio ecumênico (`primeiros-concilios`, `o-magisterio`), presbítero e diácono (`batismo`, `ordem`, `eucaristia`), cisma e Reforma (`reforma-protestante`). Encontrei duas incoerências: R-g1-001 (infalibilidade × `o-magisterio`) e R-g1-005 (Reforma × `reforma-protestante`). O resto bate.

## Não conferido
- LG 31 (leigos), na lição `estrutura-da-igreja`: não achei a frase correspondente no texto convertido do LG em português. A afirmação está sustentada pelo CIC §897, que cita o LG, e por isso não há apontamento.
- Não usei nenhuma fonte fora de `vatican.va`. Também não verifiquei por conta própria se as lições de outras trilhas usadas na checagem de coerência são exatas: isso cabe a outros grupos.

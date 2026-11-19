# Rodada 2 — G1 (Introdução + Glossário)

Data: 2026-11-18. Escopo: só o que mudou desde a primeira revisão nos arquivos do G1, conforme `correcoes-g1.md`, `correcoes-d02.md` e `correcoes-d01.md`, e as decisões do autor em `relatorio.md` (seção 3 e tabela G1).

Método: as páginas foram baixadas nesta sessão direto do `vatican.va` (curl, HTML convertido em texto) e cada § foi lido por inteiro. Páginas: CIC `p1s1c2_50-141`, `p1s1c3_142-184`, `p1s2_185-197`, `p1s2c1_198-421`, `p1s2cap2_422-682`, `p1s2cap3_683-1065`, `p2s1cap1_1066-1075`, `p2s1cap1_1076-1134`, `p2s2cap1_1210-1419` e `p2s2cap3_1533-1666`; *Dei Verbum*; *Lumen Gentium*; *Christus Dominus*; Jubileu 2000 `ju_gp_15052000-6_it`; CTI *Memória e reconciliação*. Nenhum arquivo de `content/` foi editado.

## Apontamentos

Não há 🔴.

| id | grav. | arquivo:linha | problema | fonte (o que ela diz) | sugestão |
|---|---|---|---|---|---|
| R2-g1-001 | 🟡 | content/lessons/o-magisterio.md:49 | A paráfrase D-02 do §892 perdeu uma condição doutrinária. O texto diz que o assentimento religioso é devido quando o Papa e os bispos "ensinam sem chegar a uma definição infalível". O §892 restringe esse dever: ele vale quando, no Magistério ordinário, eles **propõem uma doutrina que leva a uma melhor inteligência da Revelação em matéria de fé e de costumes**. Do jeito que está, o dever parece valer para qualquer ensino deles. É uma falha do mesmo tipo da G1-01, só que menor. Ela já existia antes, mas a linha foi reescrita nesta rodada (G1-04 e D-02). | CIC §892 (IGR): "quando, mesmo sem chegarem a uma definição infalível [...] no exercício do seu Magistério ordinário, propõem uma doutrina que leva a uma melhor inteligência da Revelação em matéria de fé e de costumes. A este ensinamento ordinário devem os fiéis «prestar o assentimento religioso do seu espírito»" | "...quando o Papa e os bispos em comunhão com ele, no Magistério ordinário, propõem sem uma definição infalível uma doutrina que ajuda a compreender melhor a Revelação em matéria de fé e de costumes, os fiéis devem acolhê-la com o assentimento religioso do seu espírito, que é distinto do assentimento de fé, embora seja seu prolongamento (CIC §892)." Ajustar também a afirmação em `fontes/introducao.md` (o-magisterio #12). |
| R2-g1-002 | 🟡 | content/lessons/a-biblia.md:24; content/quizzes/a-biblia.yaml:29 | A paráfrase D-02 do §106 / DV 11 perdeu a parte que explica a inspiração: "agindo Ele neles e por eles". Além disso, "Deus escolheu e serviu-se de homens" virou "Deus escolheu pessoas que usaram suas próprias faculdades", e o vínculo de causa ("para que") virou "de modo que". Assim, parece que os autores escreveram só o que Deus queria por mérito próprio, e não porque Deus agia neles. Por fim, "autores de verdade" é ambíguo em pt-BR: pode ser lido como "autores da verdade". Observação: "verdadeiros autores" já é pt-BR e não precisava de paráfrase. | CIC §106 e DV 11: "Deus escolheu e serviu-se de homens, na posse das suas faculdades e capacidades, para que, agindo Ele neles e por eles, pusessem por escrito, como verdadeiros autores, tudo aquilo e só aquilo que Ele queria" | "...Deus escolheu pessoas e se serviu delas, com suas próprias faculdades e capacidades, para que, agindo Ele nelas e por meio delas, escrevessem como verdadeiros autores tudo aquilo, e só aquilo, que Ele queria (CIC §106; Dei Verbum 11)." No quiz (l. 29), trocar "como autores de verdade" por "como verdadeiros autores". |
| R2-g1-003 | 🟡 | content/lessons/o-magisterio.md:47 × content/glossary/infalibilidade.md:13 | Coerência depois da G1-01. O glossário passou a dizer que a infalibilidade reside no corpo dos bispos "quando exerce o Magistério supremo unido ao sucessor de Pedro". A lição continua a dizer só "pelo corpo dos bispos unido ao sucessor de Pedro, sobretudo num concílio ecumênico", sem a condição. A linha não mudou nesta rodada, mas a correção G1-01 criou a diferença entre os dois textos. | CIC §891: "reside também no corpo dos bispos, quando exerce o seu Magistério supremo em união com o sucessor de Pedro" | "- pelo **corpo dos bispos**, quando exerce o Magistério supremo unido ao sucessor de Pedro, sobretudo num concílio ecumênico (CIC §891)." |
| R2-g1-004 | 🟡 | content/lessons/estrutura-da-igreja.md:25; content/quizzes/estrutura-da-igreja.yaml:42, :44; fontes/introducao.md:199 | A paráfrase D-02 do §872 cortou "e à atuação" e a finalidade ("pela qual todos cooperam para a edificação do Corpo de Cristo"). O trecho de apoio no registro também está cortado. O quiz continua com o gabarito certo (a afirmação parcial é verdadeira). É perda de conteúdo, não erro. | CIC §872: "existe entre todos os fiéis verdadeira igualdade no concernente à dignidade e à actuação, pela qual todos eles cooperam para a edificação do Corpo de Cristo, segundo a condição e a função próprias de cada um" | "...existe uma igualdade real quanto à dignidade e à ação, pela qual todos cooperam na edificação do Corpo de Cristo, cada um segundo a sua condição e função (CIC §872)." Completar o trecho de apoio no registro. |
| R2-g1-005 | 🟡 | content/lessons/a-santissima-trindade.md:33 | D-01 ("só a referência, sem texto bíblico") não foi aplicada aqui: o versículo inteiro de 2Cor 13,13 está entre aspas. `correcoes-d02.md` o manteve como "fórmula litúrgica", e não há risco de copyright, porque o texto é o do CIC §249 e a grafia é compatível com pt-BR. Mas o que está entre aspas é o versículo, e a forma usada no Brasil na Missa é outra, então a justificativa de "fórmula litúrgica" é fraca. O autor decide. | CIC §249: "esta saudação retomada na liturgia eucarística: «A graça do Senhor Jesus Cristo, o amor de Deus e a comunhão do Espírito Santo estejam com todos vós» (2 Cor 13, 13)" | Parafrasear: "...como na saudação de São Paulo que deseja a todos a graça do Senhor Jesus Cristo, o amor de Deus e a comunhão do Espírito Santo, retomada na Missa (2Cor 13,13, citado em CIC §249)". Ou registrar que D-01 admite essa exceção. |
| R2-g1-006 | 🟡 | content/glossary/dogma.md:11 × content/lessons/o-magisterio.md:38 e quizzes/o-magisterio.yaml:37 | Coerência; fora do escopo estrito, porque a linha 11 não mudou. A D-02 só alterou a linha 13. O glossário diz que a Igreja propõe o dogma "de modo a **pedir** dos fiéis" a adesão. O §88, a lição e a opção certa do quiz dizem "**obriga**". "Pedir" enfraquece o sentido. | CIC §88: "propõe, dum modo que obriga o povo cristão a uma adesão irrevogável de fé, verdades contidas na Revelação divina" | "...que a Igreja propõe de modo que obriga os fiéis a uma adesão irrevogável de fé (CIC §88)." |

## Conferido

### 1. Decisões G1 aplicadas como pedido (12 de 12)

- **G1-01** `infalibilidade.md:13`: ✅. Tem as duas condições do §891 ("por um ato definitivo", "fé ou costumes", "como pastor e mestre supremo"; o corpo dos bispos "quando exerce o Magistério supremo"). Ver R2-g1-003 sobre a lição.
- **G1-02** `quizzes/fundamentos-da-fe-crista.yaml:29`: ✅. O prompt é o pedido. O gabarito `b` está correto pelo CIC §195 ("proveniente desses dois primeiros concílios ecuménicos (dos anos de 325 e 381)"). Os distratores estão claramente errados.
- **G1-03** `o-que-e-a-igreja.md:49`: ✅. Bate com o §869.
- **G1-04** `o-magisterio.md:49`: ✅ quanto ao pedido ("do seu espírito" / "assentimento religioso"). A D-02 depois o reescreveu como paráfrase; ver R2-g1-001.
- **G1-05** `cisma.md:10–12` e **G1-06** `indulgencia.md:10–12`: ✅. A referência `tipo: outra` foi conferida na página do Jubileu: "lo scisma della Chiesa d'Inghilterra" e "pubblicare il 31 ottobre del 1517 le 95 tesi sulle indulgenze". O texto não a chama de "oficial" (D-03 a).
- **G1-07** `heresia.md`: ✅. A frase foi retirada e a retirada está anotada no registro (`glossario.md:200`).
- **G1-08** `sacramento.md:11`: a citação no plural foi trocada pela paráfrase D-02 ("um sinal que comunica de fato a graça, instituído por Cristo e confiado à Igreja"). O sentido do §1131 foi mantido. O pedido da G1-08 (não fingir literalidade) foi atendido, porque não há mais aspas.
- **G1-09** `deposito-da-fe.md:8, 13`: ✅. Tem "(CIC §86, §97)" e a citação "CIC §84, §86, §97". O §84, o §86 ("haurindo deste depósito único da fé tudo quanto propõe") e o §97 ("um único depósito sagrado da Palavra de Deus") foram conferidos.
- **G1-10** `papa.md:8, 13`: ✅. O §883 traz "como sua cabeça", e o §891 diz "chefe do colégio episcopal".
- **G1-11** `fontes/introducao.md:92`: ✅. CD 20 diz "o sagrado Concílio Ecuménico declara". A lição não mudou.
- **G1-12**: ✅. `a-biblia.yaml` tem DV 11, `estrutura-da-igreja.yaml` tem LG 28 e `escritura-e-tradicao.yaml` tem DV 7, 9–10. As explicações batem com DV 7 (pregação oral, exemplos, instituições), DV 9, DV 11 e LG 28 ("desde a antiguidade são chamados Bispos, presbíteros e diáconos").

### 2. Paráfrases D-02 do G1 contra o § no vatican.va (35)

- **Glossário (9):** diacono:11 (§1569), dogma:13 (§89), eucaristia:11 (§1374, com "a alma e a divindade") e :13 (§1324), ex-opere-operato:11 (§1128), liturgia:17 (§1069), reforma:16 (MR 5.2, "laceração causada pelos acontecimentos «comummente conhecidos com o nome de Reforma»"), sacramento:11 e :13 (§1131). Todas ✅.
- **a-biblia (6):** :24 ⚠️ (R2-g1-002). Com sentido mantido (✅): :28 e :30 (§108), :34 (§109), :44 (§125), :50 (§131, §133).
- **a-santissima-trindade (2):** :19 (§234) e :48 (§254), ✅.
- **escritura-e-tradicao (4):** :31 (DV 8), :41 duas vezes (DV 9; §80, §82), :49 (DV 8), ✅.
- **estrutura-da-igreja (2):** :25 ⚠️ (R2-g1-004) e :47 (§1569), ✅.
- **fundamentos-da-fe-crista (1):** :31 (§166), ✅.
- **o-magisterio (5):** :32 (DV 10, §86), :34 (§888) e :40 (§89), ✅; :49 ⚠️ (R2-g1-001); :53 (§92), ✅.
- **o-que-e-a-igreja (1):** :32 (LG 1, §748), ✅.
- **quem-e-jesus-cristo (3):** :35 (§461), :37 (§469) e :49 (§638), ✅.
- **quizzes/a-biblia.yaml (2):** :29 ⚠️ (R2-g1-002) e :32 (§125), ✅.
- Busca de grafia de Portugal e de "«" em todos os arquivos do G1: nenhuma ocorrência restante. As aspas que sobraram são glosas, fórmulas ou títulos, como `correcoes-d02.md` declara. A exceção é R2-g1-005.

### 3. Linhas `auto` do registro, conferidas de forma independente (14)

- **fontes/introducao.md:** o-que-e-a-igreja #20 (§869) e #21 (CD 20); a-biblia #2 (§106 / DV 11, trecho literal ✅; ver R2-g1-002 sobre a afirmação); escritura-e-tradicao #2 (DV 7); o-magisterio #12 (§892, trecho literal ✅; ver R2-g1-001); estrutura-da-igreja #13 (§1554 / LG 28). Todos os trechos foram achados literalmente.
- **fontes/glossario.md:** deposito-da-fe #2 (§97) e #3 (§86); infalibilidade #2 e #3 (§891); papa #4 (§883); sacramento #1 (§1131); cisma #2 e indulgencia #3 (JUB). Todos os trechos foram achados literalmente e sustentam a afirmação.

### 4. Fontes e gabaritos

- Nenhuma afirmação nova ficou sem fonte. A única frase nova de conteúdo vem da G1-09, e o §86 e o §97 a sustentam.
- Gabaritos dos 10 quizzes do G1 que tiveram mudança ou que têm explicação ligada às mudanças: fundamentos (`b`, `true`, `a`), a-biblia (`a`, `false`, `b`), escritura-e-tradicao (`b`, `true`, `b`), estrutura-da-igreja (`b`, `a`, `true`) e o-magisterio (`b`, `false`, `b`). Todos continuam corretos segundo a lição e o CIC.
- Uma diferença leve, que não exige ação: o prompt de `escritura-e-tradicao.yaml:27` ainda usa "igual espírito de piedade e reverência" (texto do CIC), enquanto a lição (l. 41) agora diz "a mesma piedade e o mesmo respeito". O sentido é o mesmo e o gabarito `true` continua certo.
- D-01: não há referência `tipo: biblia` nos arquivos do G1, e isso continua assim. Ver R2-g1-005.

## Não conferido

- `o-que-e-o-catolicismo` e `igreja-particular-e-paroquia` (lições e quizzes): não aparecem em nenhuma lista de correções. Não foram relidos.
- Linhas do registro marcadas só "✅ subagente" que não correspondem a afirmação nova ou alterada nesta rodada: ficaram fora do escopo.
- As afirmações do glossário que não foram tocadas (por exemplo, `reforma.md:16`, *Exsurge Domine* de 1520) não foram reavaliadas. A data 15/06/1520 está na página JUB, conferida de passagem.
- Não usei WebFetch. Baixei o HTML direto do `vatican.va` com curl e li o texto completo de cada §, o que permitiu conferir os trechos literalmente.

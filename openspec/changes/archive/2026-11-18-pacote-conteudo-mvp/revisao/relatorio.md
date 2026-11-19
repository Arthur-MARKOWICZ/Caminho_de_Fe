# Relatório de decisão do autor — pacote de conteúdo do MVP

Fontes deste relatório: `revisor-g1.md`, `avaliador-g1.md`, `revisor-g2.md`, `avaliador-g2.md`, `revisor-g3.md` e `avaliador-g3.md`, todos nesta pasta. Os grupos são: G1 = Introdução + Glossário; G2 = História + Linha do tempo; G3 = Sacramentos + Símbolos.

## 1. Como responder

Preencha a coluna **Decisão** de cada linha com `A` (aceitar a sugestão), `M` (manter como está) ou um texto livre com outra instrução.
Nas decisões transversais (D-…), responda com a letra da opção ou com um texto livre.
Também pode responder no chat só com os ids, por exemplo: "tudo A, exceto G2-07: M; D-01: c".

## 2. Resumo

| Grupo | Itens revisados | 🔴 | 🟡 | Falsos positivos descartados | Calibragem do avaliador |
|---|---|---|---|---|---|
| G1 — Introdução + Glossário | 50 | 1 | 11 | 1 | alto: 11 de 12 apontamentos confirmados; deixou passar só uma lacuna de metadados |
| G2 — História + Linha do tempo | 46 | 3 | 22 | 1 | médio: citações precisas, mas pôs 🟡 em 3 pontos que eram 🔴 e deixou passar um corte de citação |
| G3 — Sacramentos + Símbolos | 29 | 0 | 20 | 0 | alto: 18 de 18 confirmados (1 em parte); uma citação inventada numa sugestão (G3-10) |
| **Total** | **125** | **4** | **53** | **2** | |

Os 4 🔴 bloqueiam a publicação: G1-01, G2-01, G2-02 e G2-03.

## 3. Decisões transversais

Estas decisões valem para o pacote inteiro. Quando você decidir uma delas, as linhas por grupo ligadas a ela seguem a mesma decisão, a menos que você diga o contrário.

### D-01 — Qual Bíblia citar

**Contexto:** a vatican.va não tem Bíblia em português. Hoje cada trilha faz uma coisa diferente: Sacramentos aponta `biblia` para a Nova Vulgata (latim), Símbolos aponta para a NAB (inglês, tradução protegida por direitos autorais) e Introdução e História só citam versículos por meio do Catecismo. Os revisores conferiram que todas as citações batem com a passagem indicada e que não há cópia da NAB. O problema é só de padrão e de utilidade: um link para uma página inteira em latim ou inglês ajuda pouco quem está aprendendo.

**Opções:**
- (a) Padronizar em uma das versões da vatican.va (Nova Vulgata ou NAB).
- (b) Aprovar outro domínio com tradução em português. Você escolhe o domínio e edita `fontes-aprovadas.md`.
- (c) Citar a Bíblia só por meio do Catecismo, sem referência `biblia` própria.

**Recomendação:** (c) para o MVP. O CIC em português já cita os versículos usados, e isso deixa o pacote coerente sem abrir um domínio novo. A opção (b) pode ficar para depois do MVP.

**Decisão:** pesquisar com a skill pesquisa-fontes uma fonte confiável de Bíblia em pt-BR. Resultado (ver candidatas-verificadas.md): nenhuma tradução católica em pt-BR pode ser reproduzida hoje sem risco. **Decisão final do autor: só a referência** (ex.: `Mt 28,19`), sem link e sem texto bíblico. O módulo da Bíblia inteira fica para uma change futura.

### D-02 — Grafia de Portugal em citações literais do Catecismo

**Contexto:** o CIC em português da vatican.va usa a grafia de Portugal ("baptizai-os", "acto"). O roteiro de revisão aceita essa grafia quando a citação está entre aspas e tem referência.

**Opções:**
- (a) Manter a citação literal entre aspas, como está no Catecismo.
- (b) Trocar as citações por paráfrase em português do Brasil.

**Recomendação:** (a). A citação literal preserva a fidelidade, e o roteiro já a aceita. Use paráfrase só quando a grafia atrapalhar a leitura de quem está começando.

**Decisão:** pesquisar se já existe o texto do Catecismo em pt-BR numa fonte confiável; se não houver, parafrasear em pt-BR.

### D-03 — Páginas da vatican.va que não são atos do Magistério

**Contexto:** várias fontes estão em vatican.va mas não são Magistério: o site do Jubileu 2000, a newsletter da Ordem do Santo Sepulcro, o site da Basílica de São Paulo, a página das catacumbas, a Comissão Teológica Internacional e o boletim de imprensa do Sínodo. Várias linhas dependem disso. Algumas são de tipagem (G2-12, G2-18, G2-19, G2-20, G1-05, G1-06). Outras tratam de como a fonte é apresentada no texto (G2-08, G3-02). E uma é um caso em que a fonte erra uma data (G2-01, Basílica).

**Opções:**
- (a) Aceitar essas páginas como tipo `outra`, como fonte de apoio histórico.
- (b) Exigir que sejam substituídas por fontes do Magistério.

**Recomendação:** (a), com três condições: tipar sempre como `outra`; não chamar essas fontes de "oficiais" nem de "documentos da Igreja"; e, quando a página for a única fonte de uma data, conferir a data em outra fonte (o erro de 306–332 em G2-01 mostra que isso é necessário).

**Decisão:** (a).

### D-04 — Datas obtidas por cálculo

**Contexto:** algumas datas não estão escritas na fonte e foram calculadas a partir dela. A morte de Jesus e Pentecostes ficaram em c. 30 porque o Angelus de 18/09/2011 fala em "cerca de vinte anos" antes do ano 50. Bolonha ficou em c. 1088 porque a carta de 1988 fala no IX centenário. Todas estão marcadas `aproximado: true`. O revisor e o avaliador acharam as derivações aceitáveis. O problema de Bolonha é outro: ela entra em conflito com a lição (ver G2-13).

**Opções:**
- (a) Aceitar as datas com `aproximado: true`.
- (b) Remover as datas.

**Recomendação:** (a). Registre a derivação em `fontes/timeline.md` e deixe claro no texto que o ano é aproximado ou tradicional. O mesmo vale para o fim das Cruzadas em 1291 (G2-11).

**Decisão:** (a).

### D-05 — Aprovar o domínio osservatoreromano.va

**Contexto:** um redator sugeriu o domínio osservatoreromano.va (L'Osservatore Romano), mas não o usou. O registro de Símbolos o deixou pendente. Ele poderia dar uma base mais forte ao acrônimo do ichthys (G3-02 e G3-03). Só você edita a lista branca.

**Opções:**
- (a) Aprovar o domínio na lista branca.
- (b) Não aprovar.

**Recomendação:** (b) por enquanto. G3-02 e G3-03 podem ser resolvidos com as fontes atuais, ajustando como a fonte é descrita e tirando o superlativo. Reavalie se, depois disso, você quiser manter o acrônimo com uma fonte mais forte.

**Decisão:** (a) aprovar osservatoreromano.va.

### D-06 — Nome em `responsavelEditorial`

**Contexto:** escreva o nome que deve aparecer como responsável editorial nos itens do pacote.

**Decisão (resposta livre):** deixar sem nome.

## 4. Apontamentos por grupo

### G1 — Introdução + Glossário

| id | grav. | arquivo:linha | problema | sugestão | Decisão |
|---|---|---|---|---|---|
| G1-01 (R-g1-001) | 🔴 | content/glossary/infalibilidade.md:13 | O item cita o CIC §891, mas corta a condição: a infalibilidade vale "quando [...] proclama, por um acto definitivo" algo sobre fé ou costumes. Do jeito que está, o leitor pode entender que o Papa é infalível em tudo, o que contradiz `o-magisterio.md:46`. | "Dele goza o Papa, por força do seu ofício, **quando** proclama por um ato definitivo uma doutrina sobre fé ou costumes, como pastor e mestre supremo de todos os fiéis; e também o corpo dos bispos, quando exerce o Magistério supremo unido ao sucessor de Pedro, sobretudo num concílio ecumênico (CIC §891)." |  A |
| G1-02 (R-g1-002) | 🟡 | content/quizzes/fundamentos-da-fe-crista.yaml:29 | A pergunta cobra a "autoridade" do Símbolo, mas essa palavra não aparece na lição (l. 60). | O avaliador prefere a edição menor: mudar a pergunta para "Segundo a lição, de onde vem o Símbolo de Niceia-Constantinopla?". |  A |
| G1-03 (R-g1-003) | 🟡 | content/lessons/o-que-e-a-igreja.md:49 | Na nota "Apostólica", a voz passiva apagou quem governa. No §869, é Cristo quem governa por meio de Pedro e dos apóstolos. | "[...] Cristo a governa por meio de Pedro e dos outros apóstolos, presentes nos seus sucessores, o Papa e o colégio dos bispos (CIC §869)." |  A |
| G1-04 (R-g1-004) | 🟡 | content/lessons/o-magisterio.md:49 | O texto diz "assentimento religioso da inteligência", colado a aspas. O §892 diz "do seu espírito". | "assentimento religioso do seu espírito", que é distinto do assentimento de fé [...]. |  A |
| G1-05 (R-g1-006) | 🟡 | content/glossary/cisma.md:13 | O exemplo do cisma da Inglaterra não tem referência. O registro usa a página do Jubileu 2000, mas ela não entrou em `referencias`. | Acrescentar uma referência `tipo: outra` com a página do Jubileu (1525–1550). Ver D-03. |  A |
| G1-06 (R-g1-007) | 🟡 | content/glossary/indulgencia.md:13 | A data de 1517 das 95 teses não tem referência no item. O registro aponta a página do Jubileu, que não foi listada. | Acrescentar a mesma referência `tipo: outra` com a página do Jubileu. |  A |
| G1-07 (R-g1-008) | 🟡 | content/glossary/heresia.md:13 | A frase sobre "grupos medievais que retomavam antigas heresias" não tem registro nem fonte. | O avaliador prefere retirar a frase. |  A |
| G1-08 (R-g1-009) | 🟡 | content/glossary/sacramento.md:11 | A citação está entre aspas no singular, mas o §1131 está no plural. Com isso, ela não é literal. | Tirar as aspas ou citar no plural: os sacramentos são "sinais eficazes da graça, instituídos por Cristo e confiados à Igreja". |  A |
| G1-09 (R-g1-010) | 🟡 | content/glossary/deposito-da-fe.md:13 | A frase sobre o "único depósito" está correta, mas vem do §86 e do §97, que não estão citados nem registrados. | Pôr "(CIC §86, §97)" ao fim da frase, ampliar a referência para §84, §86 e §97 e acrescentar as linhas ao registro. |  A |
| G1-10 (R-g1-011) | 🟡 | content/glossary/papa.md:13 | "Cabeça do colégio dos bispos" está correto, mas não tem referência. | Acrescentar "(CIC §883)" (ou o §891) e incluir o parágrafo na referência. |  A |
| G1-11 (R-g1-012) | 🟡 | content/lessons/o-que-e-a-igreja.md:32 | Que o Vaticano II é um concílio ecumênico está certo, mas não está no registro. O avaliador considera o impacto mínimo. | Acrescentar a linha ao registro, com *Christus Dominus* 20 como fonte. |  A |
| G1-12 (A-g1-001) | 🟡 | content/quizzes/a-biblia.yaml:26; escritura-e-tradicao.yaml:24; estrutura-da-igreja.yaml:24 | As explicações citam DV 11, DV 7 e LG 28, que não estão em `referencias` dos quizzes. O conteúdo está correto. | Acrescentar a cada quiz a referência `concilio` correspondente, ou deixar nas explicações só o CIC. |  A |

Descartados pelo avaliador: R-g1-005 (`reforma.md:16`, "Leão X respondeu com a *Exsurge Domine*"). É uma simplificação verdadeira e usa a mesma fórmula da lição `reforma-protestante`.

### G2 — História + Linha do tempo

| id | grav. | arquivo:linha | problema | sugestão | Decisão |
|---|---|---|---|---|---|
| G2-01 (R-g2-014) | 🔴 | content/timeline/edito-de-milao.md:26 | ⚖ divergência. O texto diz que Constantino "reinou de 306 a 332". **Revisor (🟡):** o dado tem uma fonte só, que não é Magistério (site da Basílica), e ele não o confirmou em outra. **Avaliador (🔴):** a data está errada. Bento XVI (13/06/2007) diz que Constantino festejou 30 anos de reinado e morreu em 337. O registro `fontes/timeline.md:39` também está errado. | Retirar o intervalo e corrigir `fontes/timeline.md:39`. Se quiser manter um dado, use "morreu em 337" (Audiência de 13/06/2007). |  retirar o intervalo |
| G2-02 (R-g2-016) | 🔴 | content/quizzes/primeiros-concilios.yaml:40 | O distrator "Calcedônia (451)" também é verdadeiro: Calcedônia confirmou Maria Mãe de Deus, e o evento `timeline/concilio-de-calcedonia.md:27` diz isso. Com duas respostas certas, vale como gabarito errado. O revisor tinha posto 🟡. | Trocar o distrator por "Niceia (325)", ou mudar a pergunta para "Qual concílio condenou Nestório e proclamou Maria Mãe de Deus?". |  trocar a pergunta para "Qual concílio condenou Nestório e proclamou Maria Mãe de Deus?" |
| G2-03 (R-g2-021) | 🔴 | content/timeline/concilio-vaticano-i.md:28 | A explicação de *ex cathedra* é doutrina sem fonte e corta as condições do CIC §891 (ato definitivo, matéria de fé e costumes). É a mesma falha de G1-01. O revisor tinha posto 🟡. | Citar o CIC §891 como `catecismo` e escrever "quando, como pastor supremo, define de modo definitivo um ponto de doutrina sobre fé ou costumes". Outra saída é deixar só "fala *ex cathedra*", com link para o glossário. |  A |
| G2-04 (R-g2-001) | 🟡 | content/lessons/cruzadas.md:31 | O texto repete 9 palavras seguidas de um artigo do Vatican News, sem aspas. O site proíbe reprodução. | Reescrever com palavras próprias, por exemplo: "Em 1095, no Concílio de Clermont, o Papa Urbano II fez um apelo para que cristãos partissem rumo a Jerusalém". |  A |
| G2-05 (R-g2-002) | 🟡 | content/lessons/cruzadas.md:31 × content/timeline/cruzadas.md:25 | Os registros se contradizem sobre Clermont (1095). `historia.md` usa o Vatican News (nível 2) como fonte, e `timeline.md:193` diz "sem fonte aprovada". | O avaliador prefere aceitar o Vatican News nos dois registros e citar Clermont também na timeline. |  A |
| G2-06 (R-g2-003) | 🟡 | content/lessons/cruzadas.md:47 | "Sem julgar com a mentalidade de hoje" exagera *Memória e reconciliação*. O documento faz uma pergunta e pede juízo histórico e também teológico. | "O documento cita as Cruzadas ao perguntar se é justo julgar o passado com a consciência de hoje, e pede primeiro um juízo histórico rigoroso, que sirva de base para uma avaliação teológica." |  A |
| G2-07 (R-g2-004) | 🟡 | content/lessons/cruzadas.md:48 | A frase sobre "métodos de intolerância [...] no serviço à verdade" (TMA 35) fala de formas de evangelização em geral, não das Cruzadas. Pela posição em que está, parece que fala delas. | Apresentar a frase como um reconhecimento geral, sem ligá-la às Cruzadas. |  A |
| G2-08 (R-g2-005) | 🟡 | content/lessons/cruzadas.md:50 e :57 | A l. 50 é uma síntese da redação sem atribuição. Na l. 57, "Documentos da Igreja" dá peso de Magistério a um texto da Comissão Teológica Internacional (CTI). | Na l. 50: "Em resumo, nesta lição: ...". Na l. 57: "Um documento da Comissão Teológica Internacional (2000) pede...". Ver D-03. |  A |
| G2-09 (R-g2-006) | 🟡 | content/lessons/cruzadas.md:55 | O resumo diz que a Igreja "pediu perdão" pelo saque de Constantinopla. Em 2001, o pedido de perdão foi geral, e o saque foi lembrado com "profundo pesar". | "Em 2001, João Paulo II lamentou o saque de Constantinopla e pediu a Deus perdão pelos pecados de católicos contra os ortodoxos." |  A |
| G2-10 (R-g2-007) | 🟡 | content/timeline/cruzadas.md:31 | O evento só contextualiza e não menciona nenhum reconhecimento de erros. Fica desequilibrado em relação à lição. | Acrescentar uma frase sobre a purificação da memória ou sobre o pesar de 2001, e ajustar a moldura como em G2-06. |  A |
| G2-11 (R-g2-008) | 🟡 | content/timeline/cruzadas.md:5–6, :27 | 1291 (queda de Acre) é um marco escolhido pela redação, mas o resumo o apresenta como o fim das Cruzadas. | Marcar `aproximado: true` ou dizer que 1291 é o marco usado pela linha do tempo, e registrar a derivação. Ver D-04. |  A |
| G2-12 (R-g2-009) | 🟡 | content/timeline/cruzadas.md:16 | A CTI está tipada como `magisterio`. A lição tipa a mesma fonte como `outra`. | `tipo: outra`. |  A |
| G2-13 (R-g2-010) | 🟡 | content/timeline/universidades-medievais.md:4, :29 × content/lessons/universidades.md:25, :46 | A timeline diz "Nascem as universidades" em 1088, e a lição diz "final do século XII". São cerca de 100 anos de diferença sem explicação. | O avaliador prefere mudar o título do evento para "Fundação tradicional da Universidade de Bolonha" e explicar que Bento XVI situa o surgimento no fim do séc. XII. |  A |
| G2-14 (R-g2-011) | 🟡 | content/timeline/universidades-medievais.md:25 | O texto só dá o lado de João Paulo II ("a Igreja deu origem às universidades"). Falta a nuance de Francisco (2017): instituições civis e Igreja contribuíram. Essa fonte já está nas referências. | Acrescentar a nuance de Francisco. |  A |
| G2-15 (R-g2-012) | 🟡 | content/lessons/perseguicoes.md:50 | "Não como esconderijos" atribui à fonte uma negação que ela não faz. | Retirar "não como esconderijos". |  A |
| G2-16 (R-g2-013) | 🟡 | content/lessons/perseguicoes.md:46 | Quem disse *Sine dominico non possumus* foi um mártir, Emérito. "Sem o domingo não podemos viver" era o tema do Congresso. | "Um deles, Emérito, respondeu ao juiz: *Sine dominico non possumus* ('sem o domingo não podemos [viver]')." |  A |
| G2-17 (R-g2-015) | 🟡 | content/lessons/concilio-de-trento.md:34 | A data de 4/12/1563 está certa, mas a página citada não a traz. Ela está em outra página do Jubileu (01/06/2000). | Acrescentar essa página às referências da lição e do quiz (`outra`) e ao registro. |  A |
| G2-18 (R-g2-017) | 🟡 | content/timeline/jesus-de-nazare.md:17 | O documento da Pontifícia Comissão Bíblica está tipado como `magisterio`. A data que ele sustenta está correta. | `tipo: outra`. |  A |
| G2-19 (R-g2-018) | 🟡 | content/timeline/concilio-vaticano-i.md:10; concilio-vaticano-ii.md:10; propaganda-fide.md:9 | Biografias e um perfil institucional estão tipados como `magisterio`, ao contrário do resto do grupo. | `tipo: outra` nos três. |  A |
| G2-20 (R-g2-019) | 🟡 | content/timeline/reforma-protestante.md:12; comemoracao-conjunta-da-reforma.md:12 | A declaração conjunta da FLM com o dicastério para a unidade (2017) está tipada como `magisterio`. É uma declaração ecumênica. | `tipo: outra`. |  A |
| G2-21 (R-g2-020) | 🟡 | content/timeline/concilio-de-constantinopla.md:26 | Em "ele definiu a divindade do Espírito Santo", o "ele" pode ser lido como Gregório de Nissa. Na fonte, quem definiu foi o concílio. | "...e lembrou que esse concílio definiu a divindade do Espírito Santo." |  A |
| G2-22 (R-g2-022) | 🟡 | content/lessons/concilio-vaticano-ii.md:36 | O título latino *Gaudet Mater Ecclesia* não está no registro. A página em português não o mostra. | Acrescentar a versão latina do discurso na vatican.va (`.../john-xxiii/la/speeches/1962/...opening-council.html`) às referências e ao registro. |  A |
| G2-23 (A-g2-001) | 🟡 | content/lessons/perseguicoes.md:33, :54; content/timeline/edito-de-milao.md:6; content/lessons/constantino-e-a-liberdade-religiosa.md:52 | A citação de João Paulo II foi cortada. Ele diz que as perseguições foram até Diocleciano "e depois até ao período de Juliano". Os itens apresentam 313 e Diocleciano como fim absoluto. | Na lição: "as grandes perseguições foram de Nero a Diocleciano; segundo João Paulo II, houve ainda hostilidade até Juliano". No Édito: "terminam as perseguições oficiais do Império". |  A |
| G2-24 (A-g2-002) | 🟡 | content/lessons/a-igreja-hoje.md:12 | "A Europa foi o continente que menos cresceu" é afirmado como fato, mas a fonte tem uma tensão interna: pelos números dela, a Ásia teria crescido cerca de 0,55%. | "a Europa, segundo o Vatican News, foi o continente menos dinâmico (+0,8%)", ou retirar a comparação. |  retirar a comparação |
| G2-25 (A-g2-003) | 🟡 | content/quizzes/concilio-vaticano-ii.yaml (explicação de `quem-abriu`) | Em "continuado por ele", o "ele" pode ser lido como João XXIII. Quem continuou o concílio foi Paulo VI. | "...inaugurado em 11/10/1962 por João XXIII e, depois da morte dele, continuado e concluído por Paulo VI." |  A |

Descartados pelo avaliador: R-g2-023 (`expansao-missionaria.md:50`, "defenderam os povos originários"). A frase seguinte do mesmo discurso de Francisco diz isso.

### G3 — Sacramentos + Símbolos

Não há 🔴 neste grupo. O avaliador recomenda corrigir G3-05, G3-12 e G3-14 antes de publicar, porque mexem em pontos doutrinários centrais.

| id | grav. | arquivo:linha | problema | sugestão | Decisão |
|---|---|---|---|---|---|
| G3-01 (R-g3-001) | 🟡 | content/library/simbolos/cores-liturgicas.md:22-28 | A lista de cores omite o preto, que está na norma universal da IGMR (n. 346 e), e omite as adaptações pelas Conferências Episcopais. A fonte usada é a edição inglesa com adaptações para os EUA. O registro também está errado. | Acrescentar o preto ("onde é costume, nas Missas pelos falecidos") e a frase sobre as adaptações. Trocar a URL da IGMR pela versão italiana ou espanhola aqui, em `crucifixo.md` e em `cordeiro-de-deus.md`. Corrigir o registro. |  A |
| G3-02 (R-g3-002) | 🟡 | content/library/simbolos/ichthys.md:21 | O texto chama de "oficial" um boletim que se declara instrumento jornalístico com traduções não oficiais. Além disso, a fonte é fraca para a afirmação principal do item. | "Um boletim de imprensa do Sínodo dos Bispos (2001), publicado no site da Santa Sé, registra que...". Ver D-03 e D-05. |  A |
| G3-03 (R-g3-003) | 🟡 | content/library/simbolos/ichthys.md:33 (e :3, :17) | O texto generaliza a partir de uma única capela ("continua aparecendo em igrejas"). O superlativo "um dos mais antigos" não tem fonte, e a grafia "Ichthys" não aparece em nenhuma fonte. | "Peixes também aparecem em igrejas de hoje: um boletim do Sínodo descreve uma capela em que..."; trocar por "um símbolo antigo"; você confirma "Ichthys" no título ou tira. |  A |
| G3-04 (R-g3-004) | 🟡 | content/library/simbolos/cruz.md:33-35 | Três glosas do redator aparecem como ensino num item doutrinário: "centro da fé", "justificação = reconciliação" e "não só sofrimento". Além disso, o §617 diz "cantando", não "na liturgia". | Ficar no §618 ("o único sacrifício de Cristo, mediador único..."). Tirar as glosas ou marcá-las como explicação. Usar "A Igreja venera a cruz cantando: 'Avé, ó cruz, esperança única!' (CIC §617)". |  A |
| G3-05 (R-g3-005) | 🟡 | content/library/simbolos/cruz.md:51 | O texto diz que o II Concílio de Niceia definiu que as representações da cruz "podem" ser colocadas. O texto citado no §1161 diz "devem". | Trocar "podem" por "devem". |  A |
| G3-06 (R-g3-006) | 🟡 | content/library/simbolos/crucifixo.md:30 (e :20) | "Mostra quem se ofereceu na cruz" é uma leitura do redator num item doutrinário, sem fonte. A IGMR n. 308 só diz que a cruz recorda a Paixão. | Atribuir à IGMR ("A Instrução diz que essa cruz recorda aos fiéis a Paixão do Senhor") ou marcar como explicação. |  A |
| G3-07 (R-g3-007) | 🟡 | content/library/simbolos/alfa-e-omega.md:27 | "Escrito originalmente em grego" e "aparece três vezes" não estão em nenhuma fonte. | Tirar "escrito originalmente em grego" e usar "Ela aparece, por exemplo, em:". |  A |
| G3-08 (R-g3-008) | 🟡 | content/library/simbolos/rosario.md:32 | ⚖ divergência. **Revisor:** "do Batismo à Paixão" está errado, porque a lista termina na instituição da Eucaristia; e falta dizer que a inserção é opcional. **Avaliador:** "entre o Baptismo e a Paixão" está literalmente na RVM n. 19, mas procede a falta do caráter opcional. | Sugestão corrigida do avaliador: "momentos da vida pública de Jesus, entre o Batismo e a Paixão (do Batismo no Jordão à instituição da Eucaristia), que João Paulo II propôs nessa carta como acréscimo deixado à livre escolha de cada pessoa e comunidade (n. 19, 21)". |  A |
| G3-09 (R-g3-009) | 🟡 | content/lessons/confirmacao.md:65 | O "quem celebra" está incompleto. Faltam o padre que batiza um adulto ou recebe alguém na plena comunhão, o sacerdote no Oriente e qualquer sacerdote em perigo de morte (§1312, §1314). | Acrescentar esses casos (CIC §1312, §1314). |  A |
| G3-10 (R-g3-010) | 🟡 | content/lessons/eucaristia.md:63-67 | ⚖ divergência. A seção "Quem pode receber" não diz quem pode, só as condições. Os dois concordam com a lacuna. **Revisor:** sugere citar o CIC §1355 e o CDC cân. 912. **Avaliador:** o trecho atribuído ao §1355 não existe na página; só o cân. 912 se sustenta. | Sugestão corrigida do avaliador: "Podem comungar os batizados que não estejam impedidos pelas normas da Igreja e que se preparem como descrito abaixo (CDC cân. 912)", com referência ao PDF do CDC e sem citar o §1355. |  A |
| G3-11 (R-g3-011) | 🟡 | content/lessons/eucaristia.md:68 | "A Igreja pede" atenua o preceito. O §1389 fala em "obrigação" e em "preparados pelo sacramento da Reconciliação". | "A Igreja estabelece como obrigação participar da Missa aos domingos e dias de festa e comungar ao menos uma vez por ano...". |  A |
| G3-12 (R-g3-012) | 🟡 | content/lessons/eucaristia-na-missa.md:49-53 | A lista da oração eucarística pula a narração da instituição (consagração). Assim, parece que só a epiclese transforma o pão e o vinho, o que é incoerente com a l. 61. | Acrescentar "**Narração da instituição** (consagração): pela força das palavras e da ação de Cristo e pelo poder do Espírito Santo, Cristo se torna presente sob as espécies do pão e do vinho (CIC §1353)", sem reproduzir as palavras da consagração. |  A |
| G3-13 (R-g3-013) | 🟡 | content/lessons/eucaristia-na-missa.md:24 | O texto atribui Lc 22,19 ao §1356, mas o §1356 só cita 1 Cor 11,24-25. | "(1 Cor 11,24-25, citado em CIC §1356; ver também Lc 22,19, em CIC §1339)". |  A |
| G3-14 (R-g3-014) | 🟡 | content/lessons/penitencia-e-reconciliacao.md:59 | O texto diz "o modo ordinário", mas o §1484 diz "o **único** modo ordinário". | "...é o único modo ordinário de reconciliação...". O avaliador sugere acrescentar, se couber, que só a impossibilidade física ou moral dispensa (§1484). |  A |
| G3-15 (R-g3-015) | 🟡 | content/lessons/penitencia-e-reconciliacao.md:66 | O "quem celebra" omite que o padre precisa da faculdade para a absolvição ser válida (§1462; CDC cân. 966). | "Os padres exercem esse ministério com a autorização (faculdade) recebida do bispo ou do direito da Igreja (CIC §1462)." |  A |
| G3-16 (R-g3-016) | 🟡 | content/lessons/uncao-dos-enfermos.md:56 | Falta a condição do uso da razão (CDC cân. 1004 §1). É uma melhoria opcional para o nível iniciante. | "o fiel que já atingiu o uso da razão e que..." com referência ao CDC. |  A |
| G3-17 (R-g3-017) | 🟡 | content/lessons/matrimonio.md:51 | "Livres para contrair matrimônio" fica sem explicação, e o leitor tende a entender "solteiros". | "...livres para casar, isto é, sem serem forçados e sem impedimento previsto pela lei natural ou pela lei da Igreja (CIC §1625)." |  A |
| G3-18 (R-g3-018) | 🟡 | content/lessons/matrimonio.md:57 | A pergunta sugere uma exigência do templo. O §1663 fala de celebração pública e litúrgica e diz "é conveniente". | "Por que o casamento católico é celebrado de forma pública, numa celebração da Igreja?". |  A |
| G3-19 (A-g3-001) | 🟡 | content/library/simbolos/ichthys.md:23 | "Um desenho de peixe resumia uma afirmação de fé" é uma conclusão do redator, sem registro, num item histórico. | Tirar a frase ou marcar como leitura ("Por isso, pode-se dizer que..."). |  A |
| G3-20 (A-g3-002) | 🟡 | content/library/simbolos/crucifixo.md:30 | No aposto "o único mediador", parece que o mediador é a cruz. No §618, o mediador é Cristo. | "...a cruz é o único sacrifício de Cristo, que é o único mediador entre Deus e os homens (CIC §618)." |  A |

Descartados pelo avaliador: nenhum. R-g3-008 foi confirmado só em parte (ver G3-08).

## 5. Amostra de calibragem

Estes itens foram sorteados entre os que o revisor listou em "Itens sem apontamento" e nos quais o avaliador também não achou nada: 75 itens no total (G1: 35, G2: 24, G3: 16). O sorteio usou `random.seed(9)` e `random.sample` por grupo (4 + 3 + 3), cerca de 1 em cada 7,5. A amostra serve para você conferir se o "sem apontamento" se sustenta numa leitura sua.

| # | Grupo | arquivo | natureza | o que conferir | Decisão (`ok` / problema) |
|---|---|---|---|---|---|
| C-01 | G1 | content/glossary/missa.md | doutrinaria | Leia o termo e diga se a explicação de "Missa" (CIC §1332) está clara e correta. | |
| C-02 | G1 | content/glossary/eucaristia.md | doutrinaria | Leia o termo e diga se algo parece errado ou exagerado. | |
| C-03 | G1 | content/glossary/concilio-ecumenico.md | doutrinaria | Leia o termo e diga se a definição de concílio ecumênico está correta e acessível. | |
| C-04 | G1 | content/lessons/escritura-e-tradicao.md | doutrinaria | Leia a lição e diga se algo parece errado (relação entre Escritura, Tradição e Magistério). | |
| C-05 | G2 | content/quizzes/jesus-e-os-apostolos.yaml | historica | Responda às 3 perguntas sem olhar o gabarito e diga se alguma é ambígua ou tem distrator verdadeiro. | |
| C-06 | G2 | content/timeline/concilio-de-trento.md | historica | Leia o evento e diga se as datas (13/12/1545 a 4/12/1563, três períodos) e o resumo parecem corretos. | |
| C-07 | G2 | content/lessons/jesus-e-os-apostolos.md | historica | Leia a lição e diga se algo parece errado ou se mistura história com doutrina sem avisar. | |
| C-08 | G3 | content/quizzes/uncao-dos-enfermos.yaml | doutrinaria | Responda às 3 perguntas sem olhar o gabarito e diga se alguma é ambígua ou tem distrator verdadeiro. | |
| C-09 | G3 | content/quizzes/eucaristia-na-missa.yaml | doutrinaria | Responda às 3 perguntas sem olhar o gabarito e diga se alguma é ambígua ou tem distrator verdadeiro. | |
| C-10 | G3 | content/quizzes/eucaristia.yaml | doutrinaria | Responda às 3 perguntas sem olhar o gabarito e diga se alguma é ambígua ou tem distrator verdadeiro. | |

## 6. Decisões da rodada 2 (2026-11-18)

- **G2-23:** fica a redação atual do redator, fiel a João Paulo II (04/07/1979); a sugestão do avaliador é descartada.
- **Postquam (1518):** tirar o ano (fonte única, não Magistério); manter a menção ao decreto só se a frase não depender da data.
- **Frases bíblicas curtas (D-01):** frases curtas e conhecidas, até uma linha, podem ficar entre aspas com a referência (ex.: Lc 22,19). Textos maiores continuam parafraseados.
- Demais apontamentos 🟡/🔴 de `rodada2-g1.md`, `rodada2-g2.md` e `rodada2-g3.md`: aplicar a sugestão (decisões anteriores do autor já cobrem: paráfrase fiel, aceitar sugestões).

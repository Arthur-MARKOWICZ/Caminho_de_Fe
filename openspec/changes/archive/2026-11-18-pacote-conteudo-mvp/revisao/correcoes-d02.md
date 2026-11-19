# Correções D-02 — citações do Catecismo e de textos do vatican.va em pt-PT viram paráfrase em pt-BR

Data: 2026-11-18. Decisão D-02 do autor: não há Catecismo em português do Brasil confiável online; por isso as citações literais do CIC e de outros textos do vatican.va em português de Portugal (Vaticano II, CTI, audiências e documentos papais na tradução portuguesa) passam a ser **paráfrase em pt-BR, sem aspas**, com a referência mantida. Cada paráfrase foi conferida contra o § ou o número do documento, no HTML do vatican.va baixado nesta sessão. Condições doutrinárias foram mantidas (ex.: "tudo aquilo, e só aquilo, que Deus queria" em CIC §106; as quatro negações de Calcedônia em CIC §467; "com a alma e a divindade" em CIC §1374).

Resumo: **108 citações trocadas em 45 arquivos de `content/`** (96 linhas abaixo; algumas linhas juntam duas citações da mesma frase). Gabaritos de quiz não mudaram (só o texto da opção `a` de `o-que-sao-sacramentos.yaml`, que repetia a definição literal do §1131). Referências `tipo: biblia` e links bíblicos não foram tocados (D-01). Datas e `responsavelEditorial` não foram preenchidos.

Registros `fontes/*.md`: a coluna Afirmação das linhas correspondentes passou a ter a paráfrase (marcada "paráfrase D-02"); o trecho de apoio continua literal da fonte. Em `fontes/sacramentos.md`, a pendência que mantinha a grafia de Portugal nas citações foi substituída por uma nota sobre D-02.

## Trocas

| arquivo:linha | citação antiga (curta) | paráfrase nova | § / fonte |
|---|---|---|---|
| content/glossary/diacono.md:11 | não em vista do sacerdócio, mas do serviço | **Diácono** é quem recebe a imposição das mãos na ordenação não para o sacerdócio, mas para o serviço (CIC §1569). | CIC §1569 |
| content/glossary/dogma.md:13 | luzes no caminho da nossa fé | O Catecismo compara os dogmas a luzes que iluminam o caminho da nossa fé e o tornam seguro (CIC §89). | CIC §89 |
| content/glossary/eucaristia.md:11 | verdadeira, real e substancialmente | A Igreja crê que nela estão contidos, de modo verdadeiro, real e substancial, o corpo e o sangue de Cristo, junto com a sua alma e a sua divindade (CIC §1374). | CIC §1374 |
| content/glossary/eucaristia.md:13 | fonte e cume de toda a vida cristã | o Catecismo a apresenta como a fonte e o ponto mais alto de toda a vida cristã (CIC §1324). | CIC §1324 |
| content/glossary/ex-opere-operato.md:11 | pelo próprio fato de a ação ser realizada | é uma expressão latina que, ao pé da letra, indica que algo acontece pela simples realização da ação (CIC §1128). | CIC §1128 |
| content/glossary/liturgia.md:17 | obra de Deus | a participação do povo de Deus na obra que o próprio Deus realiza (CIC §1069). | CIC §1069 |
| content/glossary/reforma.md:16 | laceração… comummente conhecidos com o nome de Reforma | fala do rompimento profundo (uma laceração) causado pelos acontecimentos que costumam ser chamados de Reforma (n. 5.2). | MR 5.2 (cita UR 13) |
| content/glossary/sacramento.md:11 | sinais eficazes da graça, instituídos por Cristo e confiados à Igreja | um sinal que comunica de fato a graça, instituído por Cristo e confiado à Igreja (CIC §1131). | CIC §1131 |
| content/glossary/sacramento.md:13 | significam e realizam | Segundo o Catecismo, os ritos visíveis ao mesmo tempo indicam e produzem a graça própria de cada sacramento (CIC §1131). | CIC §1131 |
| content/lessons/a-biblia.md:24 | como verdadeiros autores | de modo que, sendo eles mesmos autores de verdade, puseram por escrito tudo aquilo, e só aquilo, que Deus queria (CIC §106; Dei Verbum 11). | CIC §106; DV 11 |
| content/lessons/a-biblia.md:28 | do Livro (título) | ## Uma religião da Palavra, não de um livro | CIC §108 |
| content/lessons/a-biblia.md:30 | religião do Livro | a fé cristã não é uma religião centrada num livro. | CIC §108 |
| content/lessons/a-biblia.md:34 | à maneira dos homens | Como, na Escritura, Deus fala às pessoas do modo como as pessoas falam, | CIC §109; DV 12 |
| content/lessons/a-biblia.md:44 | coração de todas as Escrituras | são apresentados como o centro de todas as Escrituras, por serem | CIC §125 |
| content/lessons/a-biblia.md:50 | largo acesso; a ignorância das Escrituras é ignorância de Cristo | os fiéis devem ter acesso amplo à Sagrada Escritura (CIC §131) e exorta todos à leitura frequente, lembrando que quem não conhece as Escrituras não conhece Cristo (CIC … | CIC §131, §133 |
| content/lessons/a-igreja-hoje.md:44 | as alegrias e as esperanças…; para servir e não para ser servida | a Igreja sente como suas as alegrias e esperanças, as tristezas e angústias das pessoas de hoje e existe **para servir, e não para ser servida**, | Leão XIV, AG 02/09/2026 (GS 1, 3) |
| content/lessons/a-igreja-medieval.md:28 | mínima; uma escola ao serviço do Senhor | que ele mesmo chamava de mínima, traçada só para o começo, e apresentava a vida monástica como uma escola onde se aprende a servir o Senhor. | Bento XVI, AG 09/04/2008 |
| content/lessons/a-igreja-medieval.md:34 | com os olhos de um bom pastor | olhando-os, diz o Papa, como um bom pastor olha o seu rebanho, | Bento XVI, AG 28/05/2008 |
| content/lessons/a-igreja-medieval.md:38 | uma síntese de fé e de arte | as catedrais góticas uniam fé e arte de modo harmonioso. | Bento XVI, AG 18/11/2009 |
| content/lessons/a-santissima-trindade.md:19 | o mistério central da fé e da vida cristã | apresenta a Trindade como o mistério que está no centro da fé e da vida cristã (CIC §234). | CIC §234 |
| content/lessons/a-santissima-trindade.md:48 | O Pai gera, o Filho é gerado…; é um só, mas não solitário | elas se distinguem pelas relações de origem: o Pai é quem gera, o Filho é quem é gerado e o Espírito Santo é quem procede (CIC §254). O Catecismo resume: Deus é um só, … | CIC §254 |
| content/lessons/batismo.md:41 | não está prisioneiro dos seus sacramentos | mas Ele próprio não fica preso aos sacramentos (CIC §1257). | CIC §1257 |
| content/lessons/batismo.md:48 | se revestiu de Cristo | sinal de que a pessoa batizada agora está revestida de Cristo e ressuscitou com Ele (CIC §1243). | CIC §1243 |
| content/lessons/classificacao-dos-sacramentos.md:51 | em vasos de barro | a vida nova recebida na iniciação é carregada como num recipiente frágil, de barro: | CIC §1420 |
| content/lessons/concilio-de-trento.md:59 | em total fidelidade | diz que sua reforma foi feita com plena fidelidade ao que o Concílio de Trento mandou. | Bento XVI, Lumen caritatis (2010) |
| content/lessons/cruzadas.md:47 | entrar no mundo | é preciso colocar-se dentro do mundo de quem viveu aqueles fatos. | MR 4 |
| content/lessons/cruzadas.md:48 | no serviço à verdade | **métodos de intolerância e até de violência para servir a verdade**; | MR 5.3 (TMA 35) |
| content/lessons/escritura-e-tradicao.md:31 | na sua doutrina, vida e culto | a Igreja, por meio do seu ensino, da sua vida e do seu culto, transmite a todas as gerações | DV 8; CIC §78 |
| content/lessons/escritura-e-tradicao.md:41 | intimamente unidas e compenetradas entre si | a Tradição e a Escritura estão estreitamente unidas e entrelaçadas uma com a outra: | DV 9; CIC §80 |
| content/lessons/escritura-e-tradicao.md:41 | com igual espírito de piedade e reverência | as duas devem ser recebidas e veneradas com a mesma piedade e o mesmo respeito (CIC §82; Dei Verbum 9). | CIC §82; DV 9 |
| content/lessons/escritura-e-tradicao.md:49 | progride na Igreja | essa Tradição avança na Igreja com a assistência do Espírito Santo: | DV 8 |
| content/lessons/estrutura-da-igreja.md:25 | verdadeira igualdade; diversidade de ministérios, mas unidade de missão | existe uma igualdade real quanto à dignidade (CIC §872). As diferenças existem, mas servem à unidade e à missão: na Igreja há ministérios diferentes, mas uma só missão … | CIC §872, §873 |
| content/lessons/estrutura-da-igreja.md:47 | não em vista do sacerdócio, mas do serviço | recebem a imposição das mãos não para o sacerdócio, mas para o serviço (CIC §1569; Lumen Gentium 29). | CIC §1569; LG 29 |
| content/lessons/eucaristia-na-missa.md:33 | um só e mesmo acto de culto | Juntas, elas formam um único ato de culto: | CIC §1346 |
| content/lessons/eucaristia-na-missa.md:45 | tomando o pão e o cálice | É o mesmo gesto de Jesus, que na Última Ceia tomou o pão e o cálice (CIC §1350). | CIC §1350 |
| content/lessons/eucaristia.md:31 | fonte e cume de toda a vida cristã | a apresenta como a fonte e o ponto mais alto de toda a vida cristã (CIC §1324). | CIC §1324 |
| content/lessons/eucaristia.md:44 | na noite em que foi entregue | na **Última Ceia**, na noite em que ia ser entregue, como memorial | CIC §1323 |
| content/lessons/eucaristia.md:53 | verdadeira, real e substancialmente | estão contidos, de modo verdadeiro, real e substancial, o corpo e o sangue de Cristo, com a sua alma e divindade (CIC §1374). | CIC §1374 |
| content/lessons/eucaristia.md:60 | fruto da terra; do trabalho do homem | pão e vinho são fruto da terra e também do trabalho humano, | CIC §1333 |
| content/lessons/expansao-missionaria.md:40 | a Igreja peregrina é, por sua natureza, missionária | O Concílio Vaticano II ensina que a Igreja, enquanto peregrina neste mundo, é missionária por sua própria natureza (*Ad Gentes* 2). | AG 2 |
| content/lessons/expansao-missionaria.md:44 | às portas da China | morreu em **3 de dezembro de 1552** numa pequena ilha perto da costa da China, sem ter conseguido entrar no país. | Francisco, AG 17/05/2023 |
| content/lessons/expansao-missionaria.md:48 | lançou os fundamentos culturais de uma Nação em Jesus Cristo | Para Francisco, Anchieta ajudou a lançar, em Jesus Cristo, as bases culturais de uma nação. | Francisco, homilia 24/04/2014 |
| content/lessons/expansao-missionaria.md:56 | chamada conquista da América; cometeram-se muitos e graves pecados… | durante o período que o Papa Francisco chamou de chamada conquista da América. Em **2015**, na Bolívia, o Papa **Francisco** reconheceu que muitos e graves pecados foram … | Francisco, Santa Cruz de la Sierra 09/07/2015 |
| content/lessons/expansao-missionaria.md:56 | lógica da espada | que se opuseram à lógica da espada com a força da Cruz e defenderam os povos originários. | Francisco, Santa Cruz de la Sierra 09/07/2015 |
| content/lessons/fundamentos-da-fe-crista.md:31 | um elo na grande cadeia dos crentes | Cada crente é, nessa imagem, como um elo de uma grande corrente formada por todos os que creem (CIC §166). | CIC §166 |
| content/lessons/jesus-e-os-apostolos.md:49 | como que por testamento | eles deixaram a missão a seus colaboradores mais próximos, como uma espécie de testamento (CIC §861). | CIC §861 |
| content/lessons/matrimonio.md:26 | não é bom que o homem esteja só; serão uma só carne | O Gênesis diz que não é bom o ser humano ficar sozinho (Gn 2,18) e que os dois se tornam uma só carne (Gn 2,24), textos citados em CIC §1605. | CIC §1605 (Gn 2,18.24) |
| content/lessons/matrimonio.md:28 | Não separe, pois, o homem o que Deus uniu | é indissolúvel, e o ser humano não deve separar o que Deus uniu (Mt 19,6, citado em CIC §1614). | CIC §1614 (Mt 19,6) |
| content/lessons/matrimonio.md:34 | quer ser definitivo | que, por sua natureza, busca ser definitivo (CIC §1646). | CIC §1646 |
| content/lessons/o-magisterio.md:32 | não está acima da palavra de Deus, mas sim ao seu serviço | o Magistério não está acima da Palavra de Deus, mas a serviço dela (Dei Verbum 10; CIC §86). | DV 10; CIC §86 |
| content/lessons/o-magisterio.md:34 | arautos da fé; doutores autênticos | descreve os bispos como anunciadores da fé, que levam novos discípulos a Cristo, e como mestres autênticos da fé apostólica, isto é, mestres que falam com a autoridade … | CIC §888; LG 25 |
| content/lessons/o-magisterio.md:40 | luzes no caminho da nossa fé | eles são como luzes no caminho da nossa fé, que o iluminam e o tornam seguro (CIC §89). | CIC §89 |
| content/lessons/o-magisterio.md:49 | assentimento religioso do seu espírito | os fiéis devem acolhê-lo com uma adesão religiosa do espírito (o chamado assentimento religioso), que é distinta do assentimento de fé, embora seja seu prolongamento … | CIC §892 |
| content/lessons/o-magisterio.md:53 | desde os bispos até ao último dos fiéis leigos | quando todos, dos bispos até o último dos fiéis leigos, manifestam consenso universal | CIC §92 |
| content/lessons/o-que-e-a-igreja.md:32 | A luz dos povos é Cristo | Ele começa afirmando que Cristo é a luz dos povos (Lumen Gentium 1). | LG 1 |
| content/lessons/o-que-sao-sacramentos.md:27 | sinais eficazes da graça, instituídos por Cristo e confiados à Igreja | os sacramentos são sinais que comunicam de fato a graça, instituídos por Cristo e confiados à Igreja (CIC §1131). | CIC §1131 |
| content/lessons/o-que-sao-sacramentos.md:30 | significam e realizam | O Catecismo diz que os ritos visíveis ao mesmo tempo indicam e produzem a graça própria de cada sacramento (CIC §1131). | CIC §1131 |
| content/lessons/o-que-sao-sacramentos.md:43 | Fazei discípulos de todas as nações, baptizai-os… | o envio dos Apóstolos depois da ressurreição, quando Jesus os mandou fazer discípulos em todas as nações e batizá-los em nome do Pai, do Filho e do Espírito Santo (Mt … | CIC §1122 (Mt 28,19) |
| content/lessons/o-que-sao-sacramentos.md:48 | pela Igreja; para a Igreja | o Catecismo diz que eles existem por meio da Igreja e em favor da Igreja — celebrados por ela e, ao mesmo tempo, edificando-a (CIC §1118). | CIC §1118 |
| content/lessons/o-que-sao-sacramentos.md:53 | pelo próprio fato de a ação ser realizada | que, ao pé da letra, indica que algo acontece pela simples realização da ação. | CIC §1128 |
| content/lessons/ordem.md:37 | único mediador entre Deus e os homens | Ele é o único mediador entre Deus e a humanidade (1 Tm 2,5, citado em CIC §1544). | CIC §1544 (1Tm 2,5) |
| content/lessons/ordem.md:38 | pela imposição das minhas mãos | a reavivar o dom de Deus que recebeu quando o próprio Paulo lhe impôs as mãos (2 Tm 1,6, citado em CIC §1590). | CIC §1590 (2Tm 1,6) |
| content/lessons/ordem.md:45 | não em vista do sacerdócio, mas do serviço | recebem a imposição das mãos não para o sacerdócio, mas para o serviço. | CIC §1569 |
| content/lessons/ordem.md:60 | por amor do Reino dos céus | querem viver o celibato por causa do Reino dos céus (CIC §1579). | CIC §1579 (Mt 19,12) |
| content/lessons/penitencia-e-reconciliacao.md:35 | Os teus pecados são-te perdoados | exerceu esse poder, dizendo a um paralítico que os pecados dele estavam perdoados (Mc 2,5, citado em CIC §1441). | CIC §1441 (Mc 2,5) |
| content/lessons/penitencia-e-reconciliacao.md:43 | ressurreição espiritual | o Catecismo fala ainda em paz de consciência e numa verdadeira ressurreição espiritual, que devolve a dignidade de filho de Deus (CIC §1468). | CIC §1468 |
| content/lessons/perseguicoes.md:31 | uma sangrenta perseguição | que sofreram uma perseguição violenta e sangrenta. | João Paulo II, AG 04/07/1979 |
| content/lessons/perseguicoes.md:33 | a primeira perseguição e não a última | João Paulo II acrescenta que essa foi a primeira perseguição, mas não a última: | João Paulo II, AG 04/07/1979 |
| content/lessons/primeiras-comunidades.md:31 | eram assíduos … à fracção do pão e às orações | O Catecismo cita o texto: os discípulos se dedicavam com constância ao ensino dos Apóstolos, à comunhão fraterna, à fração do pão e às orações (At 2,42; CIC §949). | CIC §949 (At 2,42) |
| content/lessons/primeiras-comunidades.md:34 | punham tudo em comum | Os Atos dizem também que os fiéis partilhavam tudo o que tinham (At 4,32; CIC §952). | CIC §952 (At 4,32) |
| content/lessons/primeiras-comunidades.md:48 | Decidimos, o Espírito Santo e nós… | Os Atos apresentam a decisão como obra do Espírito Santo: a carta dos apóstolos diz que a decisão foi tomada pelo Espírito Santo junto com eles (At 15,28). | Bento XVI, AG 01/10/2008 (At 15,28) |
| content/lessons/primeiros-concilios.md:46 | Pedro falou pela boca de Leão | Bento XVI conta que os bispos aclamaram a carta dizendo, todos juntos, que **Pedro tinha falado pela boca de Leão**. | Bento XVI, AG 05/03/2008 |
| content/lessons/primeiros-concilios.md:48 | verdadeiramente Deus e verdadeiramente homem; sem confusão, sem mudança, sem divisão, sem … | que Cristo é **verdadeiro Deus e verdadeiro homem**, uma só pessoa em **duas naturezas**, que não se confundem nem se transformam uma na outra, e não se dividem nem se … | CIC §467 |
| content/lessons/quem-e-jesus-cristo.md:35 | o Verbo fez-Se carne | A palavra retoma o Evangelho de São João, que diz que o Verbo se fez carne (Jo 1,14, citado em CIC §461). | CIC §461 (Jo 1,14) |
| content/lessons/quem-e-jesus-cristo.md:37 | inseparavelmente verdadeiro Deus e verdadeiro homem | A Igreja confessa que Jesus é, ao mesmo tempo e sem separação, verdadeiro Deus e verdadeiro homem (CIC §469). | CIC §469 |
| content/lessons/quem-e-jesus-cristo.md:49 | a verdade culminante | A ressurreição é apresentada como a verdade mais alta da fé em Cristo (CIC §638). | CIC §638 |
| content/lessons/reforma-protestante.md:36 | Como posso ter um Deus misericordioso? | lembrou a pergunta que, segundo ele, inquietava Lutero: como encontrar um Deus misericordioso. | Francisco, Lund 31/10/2016 |
| content/lessons/reforma-protestante.md:52 | laceração… comummente conhecidos com o nome de Reforma | fala do rompimento profundo (uma laceração) causado pelos acontecimentos que costumam ser chamados de Reforma, retomando o Concílio Vaticano II. | MR 5.2 (UR 13) |
| content/lessons/reforma-protestante.md:53 | homens de poder deste mundo | perpetuada mais pelos poderosos deste mundo do que pela vontade do povo fiel; | Francisco, Lund 31/10/2016 |
| content/lessons/uncao-dos-enfermos.md:30 | ungiam com óleo numerosos doentes, e curavam-nos | eles ungiam com óleo muitos doentes e os curavam (Mc 6,13, citado em CIC §1506). | CIC §1506 (Mc 6,13) |
| content/lessons/uncao-dos-enfermos.md:59 | não é sacramento só dos que estão prestes a morrer | a Unção não é um sacramento reservado apenas a quem está prestes a morrer. | CIC §1514 |
| content/library/simbolos/cordeiro-de-deus.md:35 | Cordeiro que tira o pecado do mundo | por meio de Jesus, o Cordeiro que tira o pecado do mundo (CIC §613). | CIC §613 |
| content/library/simbolos/cordeiro-de-deus.md:39 | imolado e de pé | O Catecismo explica que esse Cordeiro, sacrificado e ao mesmo tempo de pé, é Cristo crucificado e ressuscitado (CIC §1137) | CIC §1137 |
| content/library/simbolos/cruz.md:35 | Avé, ó cruz, esperança única! | A Igreja venera a cruz com um canto que a saúda como a nossa única esperança (CIC §617). | CIC §617 |
| content/library/simbolos/pomba.md:20 | é tradicional na iconografia cristã | O Catecismo da Igreja Católica diz que usar a pomba para indicar o Espírito Santo é uma tradição da iconografia cristã (CIC §701). | CIC §701 |
| content/library/simbolos/rosario.md:27 | resumo de todo o Evangelho | e o descreve como um resumo de todo o Evangelho (CIC §971). | CIC §971 |
| content/library/simbolos/sagrado-coracao.md:21 | amou a todos com um coração humano | e que amou a todos nós com um coração de homem (CIC §478). | CIC §478 |
| content/quizzes/a-biblia.yaml:29 | como verdadeiros autores (explicação) | escreveram, eles mesmos, como autores de verdade (CIC §105–106; Dei Verbum 11). | CIC §106; DV 11 |
| content/quizzes/a-biblia.yaml:32 | coração de todas as Escrituras (prompt) | prompt: Que parte da Bíblia a lição apresenta como o centro de todas as Escrituras? | CIC §125 |
| content/quizzes/o-que-sao-sacramentos.yaml:15 | Sinais eficazes da graça… (opção a, sem aspas) | text: Sinais que comunicam de fato a graça, instituídos por Cristo e confiados à Igreja. | CIC §1131 |
| content/quizzes/o-que-sao-sacramentos.yaml:21 | sinais eficazes da graça… (explicação, sem aspas) | definição do Catecismo — sinais que comunicam de fato a graça, instituídos por Cristo e confiados à Igreja — e lembra | CIC §1131 |
| content/quizzes/perseguicoes.yaml:33 | a primeira perseguição e não a última (explicação) | como a primeira perseguição, mas não a última (Audiência Geral de 04/07/1979). | João Paulo II, AG 04/07/1979 |
| content/quizzes/primeiros-concilios.yaml:47 | verdadeiramente Deus e verdadeiramente homem (explicação) | confessou Cristo como verdadeiro Deus e verdadeiro homem, em duas naturezas | CIC §467 |
| content/timeline/concilio-de-calcedonia.md:21 | sem confusão e sem separação | das duas naturezas, humana e divina, que não se confundem nem se separam. | Bento XVI, AG 05/03/2008 |
| content/timeline/concilio-de-calcedonia.md:25 | Pedro falou pela boca de Leão | Os bispos responderam, segundo o relato lembrado por Bento XVI, aclamando em uníssono que Pedro tinha falado pela boca de Leão. | Bento XVI, AG 05/03/2008 |
| content/timeline/reforma-protestante.md:21 | comemoração comum da Reforma de 1517; Como posso ter um Deus misericordioso? | o papa Francisco falou da comemoração da Reforma de 1517 feita em conjunto por católicos e luteranos. Ele lembrou a pergunta que atormentava Martinho Lutero: como … | Francisco, Lund 31/10/2016 |

## Mantidos de propósito (não são citação de prosa do CIC ou de texto em pt-PT)

- **Glosas de palavra e termos técnicos** entre aspas: "ungido", "Deus salva", "Kyrios", "convocação", "chamar para fora", "aquela que pertence ao Senhor", "universal"/"segundo a totalidade"/"segundo a integridade" (CIC §830, também nas opções do quiz `o-que-e-o-catolicismo`), "enviados", "colégio", "vigários", "federação", "pilares", "tradições", "obra pública" (CIC §1069), "graça sacramental", "sacramento dos sacramentos", "idade da discrição", "segunda tábua", "ligar e desligar", "Extrema-Unção", "hierarquia das verdades", "obediência da fé", "outro Paráclito", "da mesma substância", "Mãe de Deus", "318 Padres", "Tomo a Flaviano", "sementes do Verbo", "édito de tolerância" (Leão XIV), "colunas", "impiedade"/"ateísmo", "ad extra"/"ad intra", "na pessoa de Cristo Cabeça" (tradução do latim).
- **Fórmulas litúrgicas e do Credo**, iguais no uso brasileiro: "em nome do Pai e do Filho e do Espírito Santo" (trindade, batismo, fundamentos, cruz), "em nome"/"nos nomes", "gerado, não criado" (lição, linha do tempo e quiz de Niceia), "Senhor que dá a vida"/"que é Senhor e dá a vida", "una, santa, católica e apostólica", "Eu creio"/"Nós cremos"/"Creio em Deus", a saudação de 2Cor 13,13 "retomada na Missa", "Fazei isto em memória de Mim" (palavras da consagração), "Cordeiro de Deus", "dai-nos a paz".
- **Fontes que não são pt-PT**: discurso de abertura de João XXIII (pt-BR: "profetas da desventura", "o remédio da misericórdia", "o depósito sagrado…"), *Fidei Depositum* ("uma norma segura para o ensino da fé"), Compêndio da Doutrina Social ("questão social"), traduções do redator a partir de originais em inglês, italiano, espanhol ou francês (versículos do Apocalipse e de Jo 1,29 pela NAB, "pescadores de homens", IGMR, "dramático", "Alma Mater"), e a tradução do latim *Sine dominico non possumus*.
- **Títulos de documento**: "do conflito à comunhão" (Lund).

## Validação

`go test -count=1 ./backend/...` na raiz: passou (contentruntime, db, httpapi `ok`).

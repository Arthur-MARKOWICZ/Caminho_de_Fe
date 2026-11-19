# Registro de fontes — fatia C (Os sete sacramentos)

Itens: `o-que-sao-sacramentos`, `classificacao-dos-sacramentos`, `batismo`, `confirmacao`, `eucaristia`, `eucaristia-na-missa`, `penitencia-e-reconciliacao`, `uncao-dos-enfermos`, `ordem`, `matrimonio` (lição + quiz com o mesmo id).

## Plano e fontes usadas

- Fonte principal: Catecismo da Igreja Católica em português no vatican.va (Nível 1), Parte II:
  - §1076–1134 (sacramentos em geral): `p2s1cap1_1076-1134_po.html`
  - §1210–1419 (iniciação cristã): `p2s2cap1_1210-1419_po.html`
  - §1420–1532 (sacramentos de cura): `p2s2cap1_1420-1532_po.html`
  - §1533–1666 (serviço da comunhão): `p2s2cap3_1533-1666_po.html`
- Bíblia: o vatican.va **não tem** a Bíblia em português (o índice `bible/index_po.htm` só remete a chinês, espanhol, inglês, italiano e latim). As passagens usadas nas lições foram tiradas do texto em português **citado dentro do Catecismo** (linha com o § correspondente) e conferidas na **Nova Vulgata (latim)** no vatican.va (URL nas linhas do registro); no conteúdo, as referências `biblia` têm só a citação (D-01). Frases bíblicas curtas e conhecidas (até uma linha) podem ficar entre aspas com a referência ao lado (decisão da rodada 2).
- Código de Direito Canônico (versão portuguesa em PDF no vatican.va, `codex-iuris-canonici_po.pdf`): na correção G3 passou a sustentar o cân. 912 (Eucaristia) e o cân. 1004 §1 (Unção), tipados como `outra`. O CIC §1601 cita o cân. 1055 §1 (nota 93), conferido na página.
- Todas as afirmações são ensino do Catecismo (`doutrinaria`). Os poucos dados históricos (São Justino c. 155, Extrema-Unção, Constituição Apostólica de 1972, separação Batismo/Confirmação no Ocidente) entram atribuídos ao Catecismo ("o Catecismo registra…").
- Nível de todas as linhas: 1 (vatican.va).

## Verificação

Não foi lançado subagente. Cada URL foi **baixada de novo** ao final da redação e um script conferiu que cada trecho de apoio aparece literalmente na página e, para o Catecismo, dentro do parágrafo (§) indicado; também conferiu o limite de 15 palavras. Resultado: 199/199 linhas encontradas (coluna Verificação = `auto ✅`). A adequação de sentido (afirmação × trecho) foi revista pelo redator lendo o parágrafo inteiro; a revisão independente ainda deve ser feita.

## Afirmações retiradas por falta de fonte

- Glosa "idade da discrição = uso da razão" (confirmacao): não está no texto do CIC lido; ficou só "idade da discrição".
- Glosa "viático = alimento para a passagem" (uncao-dos-enfermos): trocada por "comunhão recebida nesse momento de passagem para o Pai" (CIC §1524).
- "O Matrimônio não tem um elemento material como água ou óleo" (matrimonio): interpretação do redator, removida.

## Pendências

- Nenhuma linha ⚠️ ou ❌.
- Referências `biblia` apontam para o texto latino (Nova Vulgata); se o projeto aprovar uma tradução portuguesa oficial (ex.: site de conferência episcopal), trocar as URLs.
- D-02 (2026-11-18): as citações literais do CIC em grafia de Portugal viraram paráfrase em pt-BR na coluna Afirmação e no conteúdo; o trecho de apoio continua literal da fonte. Ver `revisao/correcoes-d02.md`.

## o-que-sao-sacramentos

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | Sacramentos são sinais eficazes da graça, isto é, que comunicam de fato a graça, instituídos por Cristo e confiados à Igreja (paráfrase D-02; "eficazes" restituído em R2-g3-008, também no quiz opção a) | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1131 | "sinais eficazes da graça, instituídos por Cristo e confiados à Igreja" | 1 | doutrinaria | auto ✅ |
| 2 | Os ritos visíveis indicam e produzem a graça própria de cada sacramento (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1131 | "significam e realizam as graças próprias de cada sacramento" | 1 | doutrinaria | auto ✅ |
| 3 | "Graça sacramental" é a graça do Espírito Santo própria de cada sacramento | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1129 | "é a graça do Espírito Santo dada por Cristo e própria de cada sacramento" | 1 | doutrinaria | auto ✅ |
| 4 | Há sete sacramentos (lista) | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1113 | "Há na Igreja sete sacramentos: Baptismo, Confirmação ou Crisma, Eucaristia" | 1 | doutrinaria | auto ✅ |
| 5 | Tocam as etapas da vida: nascimento, crescimento, cura e missão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1210 | "outorgam nascimento e crescimento, cura e missão à vida de fé" | 1 | doutrinaria | auto ✅ |
| 6 | A Igreja discerniu ao longo dos séculos que sete celebrações são sacramentos | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1117 | "Assim, a Igreja discerniu, no decorrer dos séculos" | 1 | doutrinaria | auto ✅ |
| 7 | Todos foram instituídos por Jesus Cristo | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1114 | "foram todos instituídos por nosso Senhor Jesus Cristo" | 1 | doutrinaria | auto ✅ |
| 8 | Os mistérios da vida de Cristo fundamentam o que Ele dispensa nos sacramentos | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1115 | "Os mistérios da vida de Cristo são os fundamentos do que" | 1 | doutrinaria | auto ✅ |
| 9 | Mt 28,19 citado; missão de batizar ligada à de evangelizar | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1122 | "A missão de baptizar, portanto a missão sacramental, está implicada na missão de evangelizar" | 1 | doutrinaria | auto ✅ |
| 10 | Mt 28,19 (texto bíblico) | https://www.vatican.va/archive/bible/nova_vulgata/documents/nova-vulgata_nt_evang-matthaeum_lt.html Mt 28,19 | "baptizantes eos in nomine Patris et Filii et Spiritus Sancti" | 1 | doutrinaria | auto ✅ |
| 11 | Supõem a fé e a alimentam, fortificam e exprimem | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1123 | "Não só supõem a fé, mas também a alimentam, fortificam e exprimem" | 1 | doutrinaria | auto ✅ |
| 12 | Existem por meio da Igreja e em favor da Igreja (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1118 | "no duplo sentido de que são «por ela» e «para ela»" | 1 | doutrinaria | auto ✅ |
| 13 | Nenhum rito pode ser modificado ao arbítrio do ministro ou da comunidade | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1125 | "nenhum rito sacramental pode ser modificado ou manipulado ao arbítrio do ministro" | 1 | doutrinaria | auto ✅ |
| 14 | Ex opere operato: Cristo age independentemente da santidade do ministro | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1128 | "independentemente da santidade pessoal do ministro" | 1 | doutrinaria | auto ✅ |
| 15 | Os frutos dependem das disposições de quem recebe | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1128 | "os frutos dos sacramentos dependem também das disposições de quem os recebe" | 1 | doutrinaria | auto ✅ |
| 16 | Batismo, Confirmação e Ordem conferem caráter e não se repetem | https://www.vatican.va/archive/cathechism_po/index_new/p2s1cap1_1076-1134_po.html §1121 | "Por isso, estes sacramentos nunca podem ser repetidos" | 1 | doutrinaria | auto ✅ |

## classificacao-dos-sacramentos

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | Semelhança entre etapas da vida natural e espiritual | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1210 | "Há aqui uma certa semelhança entre as etapas da vida natural" | 1 | doutrinaria | auto ✅ |
| 2 | Três grupos: iniciação, cura, serviço da comunhão e missão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1211 | "os sacramentos de cura (capítulo segundo) e finalmente os que estão ao serviço da comunhão" | 1 | doutrinaria | auto ✅ |
| 3 | A ordem não é a única possível; formam um organismo | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1211 | "Esta ordem não é, certamente, a única possível" | 1 | doutrinaria | auto ✅ |
| 4 | Eucaristia como "sacramento dos sacramentos" | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1211 | "a Eucaristia ocupa um lugar único, como «sacramento dos sacramentos»" | 1 | doutrinaria | auto ✅ |
| 5 | Iniciação lança os alicerces da vida cristã | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1212 | "são lançados os alicerces de toda a vida cristã" | 1 | doutrinaria | auto ✅ |
| 6 | Nascidos pelo Batismo, fortalecidos pela Confirmação, alimentados pela Eucaristia | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1212 | "os fiéis são efectivamente fortalecidos pelo sacramento da Confirmação" | 1 | doutrinaria | auto ✅ |
| 7 | Unidade da iniciação deve ser salvaguardada | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1285 | "cuja unidade deve ser salvaguardada" | 1 | doutrinaria | auto ✅ |
| 8 | Vida nova carregada como num recipiente frágil, de barro, sujeita a doença e pecado (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1420 | "A vida nova de filhos de Deus pode ser enfraquecida e até perdida pelo pecado" | 1 | doutrinaria | auto ✅ |
| 9 | Cristo médico; Penitência e Unção são os sacramentos de cura | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1421 | "É esta a finalidade dos dois sacramentos de cura" | 1 | doutrinaria | auto ✅ |
| 10 | Ordem e Matrimônio ordenados à salvação de outrem, pelo serviço | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1534 | "são ordenados para a salvação de outrem" | 1 | doutrinaria | auto ✅ |
| 11 | Ordem: pastores; esposos fortalecidos por sacramento especial | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1535 | "os esposos cristãos são fortalecidos e como que consagrados" | 1 | doutrinaria | auto ✅ |
| 12 | Penitência, Unção e Eucaristia-viático: sacramentos que preparam a entrada na Pátria | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1525 | "«os sacramentos que preparam a entrada na Pátria»" | 1 | doutrinaria | auto ✅ |

## batismo

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | Batismo: fundamento da vida cristã e porta dos outros sacramentos | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1213 | "a porta que dá acesso aos outros sacramentos" | 1 | doutrinaria | auto ✅ |
| 2 | Liberta do pecado, regenera como filhos de Deus, incorpora à Igreja | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1213 | "somos libertos do pecado e regenerados como filhos de Deus" | 1 | doutrinaria | auto ✅ |
| 3 | Batizar = mergulhar, imergir; imersão simboliza sepultura e ressurreição | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1214 | "significa «mergulhar», «imergir»" | 1 | doutrinaria | auto ✅ |
| 4 | Jesus batizado por João no Jordão no início da vida pública | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1223 | "depois de Se ter feito baptizar por São João Baptista no Jordão" | 1 | doutrinaria | auto ✅ |
| 5 | Mandato de Mt 28,19 | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1223 | "baptizai-os em nome do Pai e do Filho e do Espírito Santo" | 1 | doutrinaria | auto ✅ |
| 6 | Desde Pentecostes a Igreja batiza; At 2,38 | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1226 | "Desde o dia de Pentecostes que a Igreja vem celebrando e administrando o santo Baptismo" | 1 | doutrinaria | auto ✅ |
| 7 | Perdoa pecado original e pecados pessoais | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1263 | "o pecado original e todos os pecados pessoais" | 1 | doutrinaria | auto ✅ |
| 8 | Filho adotivo, membro de Cristo, templo do Espírito; participa do sacerdócio | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1279 | "filho adoptivo do Pai, membro de Cristo, templo do Espírito Santo" | 1 | doutrinaria | auto ✅ |
| 9 | Selo indelével; não se repete | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1272 | "Ministrado uma vez por todas, o Baptismo não pode ser repetido" | 1 | doutrinaria | auto ✅ |
| 10 | Necessidade do Batismo; Deus não fica preso aos sacramentos (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1257 | "mas Ele próprio não está prisioneiro dos seus sacramentos" | 1 | doutrinaria | auto ✅ |
| 11 | Água consagrada por epiclese | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1238 | "A água baptismal é então consagrada por uma oração de epiclese" | 1 | doutrinaria | auto ✅ |
| 12 | Óleo dos catecúmenos ou imposição da mão; renúncia a Satanás; profissão de fé | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1237 | "ele renuncia expressamente a Satanás" | 1 | doutrinaria | auto ✅ |
| 13 | Unção com o santo crisma consagrado pelo bispo | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1241 | "óleo perfumado que foi consagrado pelo bispo" | 1 | doutrinaria | auto ✅ |
| 14 | Veste branca e vela | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1243 | "A veste branca simboliza que o baptizado «se revestiu de Cristo»" | 1 | doutrinaria | auto ✅ |
| 15 | Ritos manifestam o sentido do sacramento | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1234 | "aparecem claramente nos ritos da sua celebração" | 1 | doutrinaria | auto ✅ |
| 16 | Sinal da cruz no início | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1235 | "O sinal da cruz, no princípio da celebração" | 1 | doutrinaria | auto ✅ |
| 17 | Palavra de Deus suscita a resposta da fé | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1236 | "suscita a resposta da fé, inseparável do Baptismo" | 1 | doutrinaria | auto ✅ |
| 18 | Rito essencial: tríplice imersão ou infusão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1239 | "derramando por três vezes água sobre a cabeça do candidato" | 1 | doutrinaria | auto ✅ |
| 19 | Invocação trinitária pelo ministro | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1240 | "acompanhada pelas palavras do ministro" | 1 | doutrinaria | auto ✅ |
| 20 | Todo ser humano não batizado pode receber | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1246 | "Todo o ser humano ainda não baptizado – e só ele" | 1 | doutrinaria | auto ✅ |
| 21 | Catecumenato de adultos | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1247 | "O catecumenato (preparação para o Baptismo)" | 1 | doutrinaria | auto ✅ |
| 22 | Batismo de crianças; gratuidade da graça | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1250 | "A pura gratuidade da graça da salvação é particularmente manifesta no Baptismo das crianças" | 1 | doutrinaria | auto ✅ |
| 23 | Ministros ordinários: bispo, presbítero, diácono; necessidade: qualquer pessoa | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1256 | "São ministros ordinários do Baptismo o bispo e o presbítero" | 1 | doutrinaria | auto ✅ |
| 24 | Em necessidade qualquer pessoa, com a intenção da Igreja e fórmula trinitária | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1256 | "qualquer pessoa, mesmo não baptizada, desde que tenha a intenção requerida" | 1 | doutrinaria | auto ✅ |

## confirmacao

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | Um dos sacramentos da iniciação; necessária para a plenitude da graça batismal | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1285 | "é necessária para a plenitude da graça baptismal" | 1 | doutrinaria | auto ✅ |
| 2 | Vínculo mais perfeito com a Igreja, força especial, testemunho | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1285 | "enriquecidos com uma força especial do Espírito Santo" | 1 | doutrinaria | auto ✅ |
| 3 | Efeito: efusão especial do Espírito como em Pentecostes | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1302 | "é uma efusão especial do Espírito Santo" | 1 | doutrinaria | auto ✅ |
| 4 | Profetas anunciam o Espírito sobre o Messias; desce sobre Jesus no batismo | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1286 | "o Espírito do Senhor repousaria sobre o Messias esperado" | 1 | doutrinaria | auto ✅ |
| 5 | Pentecostes; Apóstolos proclamam as maravilhas de Deus | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1287 | "Cheios do Espírito Santo, os Apóstolos começaram a proclamar" | 1 | doutrinaria | auto ✅ |
| 6 | At 8,14-17: Pedro e João impõem as mãos na Samaria | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1315 | "Então impunham-lhes as mãos e eles recebiam o Espírito Santo" | 1 | doutrinaria | auto ✅ |
| 7 | At 8,17 (texto bíblico) | https://www.vatican.va/archive/bible/nova_vulgata/documents/nova-vulgata_nt_actus-apostolorum_lt.html At 8,17 | "Tunc imposuerunt manus super illos, et accipiebant Spiritum Sanctum" | 1 | doutrinaria | auto ✅ |
| 8 | Imposição das mãos reconhecida como origem da Confirmação | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1288 | "como a origem do sacramento da Confirmação" | 1 | doutrinaria | auto ✅ |
| 9 | Cedo se acrescentou unção com crisma; cristão = ungido | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1289 | "se acrescentou à imposição das mãos uma unção com óleo perfumado (crisma)" | 1 | doutrinaria | auto ✅ |
| 10 | Separação no tempo no Ocidente; unidos no Oriente | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1290 | "instaurou-se a separação, no tempo, dos dois sacramentos" | 1 | doutrinaria | auto ✅ |
| 11 | Efeitos: une a Cristo, aumenta os dons, laço com a Igreja, força | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1303 | "aumenta em nós os dons do Espírito Santo" | 1 | doutrinaria | auto ✅ |
| 12 | Caráter indelével; dada uma só vez | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1304 | "a Confirmação é dada uma só vez" | 1 | doutrinaria | auto ✅ |
| 13 | Crisma consagrado pelo bispo na Quinta-Feira Santa, missa crismal | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1297 | "em Quinta-Feira Santa, no decorrer da missa crismal" | 1 | doutrinaria | auto ✅ |
| 14 | Bispo estende as mãos; sinal do dom do Espírito | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1299 | "o bispo estende as mãos sobre o grupo dos confirmandos" | 1 | doutrinaria | auto ✅ |
| 15 | Rito essencial: unção na fronte com imposição da mão e palavras | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1300 | "pela unção do santo crisma sobre a fronte, feita com a imposição da mão" | 1 | doutrinaria | auto ✅ |
| 16 | Todo batizado não confirmado pode receber | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1306 | "Todo o baptizado ainda não confirmado pode e deve receber" | 1 | doutrinaria | auto ✅ |
| 17 | Idade da discrição; em perigo de morte, crianças | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1307 | "aponta «a idade da discrição» como ponta de referência" | 1 | doutrinaria | auto ✅ |
| 18 | Preparação: união com Cristo, pertença à Igreja e paróquia | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1309 | "despertar o sentido de pertença à Igreja de Jesus Cristo" | 1 | doutrinaria | auto ✅ |
| 19 | Estado de graça | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1310 | "Para receber a Confirmação é preciso estar em estado de graça" | 1 | doutrinaria | auto ✅ |
| 20 | Ministro ordinário no rito latino: bispo; faculdade a presbíteros | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1313 | "No rito latino, o ministro ordinário da Confirmação é o bispo" | 1 | doutrinaria | auto ✅ |
| 20a | No Oriente, o sacerdote que batiza confirma na mesma celebração; na Igreja latina, o padre confirma no batismo de adultos e na admissão à plena comunhão de um batizado de outra comunidade cristã que não tenha recebido validamente a Confirmação | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1312 | "um baptizado de outra comunidade cristã, que não tenha recebido validamente o sacramento da Confirmação" | 1 | doutrinaria | auto ✅ (R2-g3-004; trecho trocado para a condição do §1312) |
| 20b | Em perigo de morte, qualquer sacerdote pode confirmar | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1314 | "Se um cristão estiver em perigo de morte, qualquer sacerdote pode conferir-lhe a Confirmação" | 1 | doutrinaria | auto ✅ (correção G3) |
| 21 | Bispos sucessores dos Apóstolos; liga às origens apostólicas | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1313 | "Os bispos são os sucessores dos Apóstolos" | 1 | doutrinaria | auto ✅ |

## eucaristia

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | Completa a iniciação cristã | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1322 | "A sagrada Eucaristia completa a iniciação cristã" | 1 | doutrinaria | auto ✅ |
| 2 | Fonte e ponto mais alto de toda a vida cristã (LG 11) (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1324 | "«fonte e cume de toda a vida cristã»" | 1 | doutrinaria | auto ✅ |
| 3 | Nome Eucaristia = ação de graças | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1328 | "Eucaristia, porque é acção de graças a Deus" | 1 | doutrinaria | auto ✅ |
| 4 | Ceia do Senhor | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1329 | "Ceia do Senhor (150), porque se trata da ceia que o Senhor comeu" | 1 | doutrinaria | auto ✅ |
| 5 | Comunhão: unidos a Cristo, um só corpo | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1331 | "Comunhão, pois é por este sacramento que nos unimos a Cristo" | 1 | doutrinaria | auto ✅ |
| 6 | Santa Missa: envio (missio) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1332 | "termina com o envio dos fiéis («missio»)" | 1 | doutrinaria | auto ✅ |
| 7 | Instituída na Última Ceia, na noite em que ia ser entregue (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1323 | "O nosso Salvador instituiu na última ceia, na noite em que foi entregue" | 1 | doutrinaria | auto ✅ |
| 8 | Memorial da morte e ressurreição | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1337 | "instituiu a Eucaristia como memorial da sua morte e da sua ressurreição" | 1 | doutrinaria | auto ✅ |
| 9 | Lc 22,19-20 citado; "Fazei isto em memória de mim" entre aspas com a referência (frase curta, decisão rodada 2; "mim" minúsculo em R2-g3-001) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1339 | "Fazei isto em memória de Mim" | 1 | doutrinaria | auto ✅ |
| 10 | Lc 22,19 (texto bíblico) | https://www.vatican.va/archive/bible/nova_vulgata/documents/nova-vulgata_nt_evang-lucam_lt.html Lc 22,19 | "Hoc est corpus meum, quod pro vobis datur" | 1 | doutrinaria | auto ✅ |
| 11 | Sentido definitivo da Páscoa judaica | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1340 | "Jesus deu o seu sentido definitivo à Páscoa judaica" | 1 | doutrinaria | auto ✅ |
| 12 | Sacrifício: torna presente, memorial, aplica o fruto | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1366 | "porque representa (torna presente) o sacrifício da cruz" | 1 | doutrinaria | auto ✅ |
| 13 | Presença verdadeira, real e substancial | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1374 | "verdadeira, real e substancialmente" | 1 | doutrinaria | auto ✅ |
| 14 | Transubstanciação (Trento) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1376 | "a Igreja católica chama, de modo conveniente e apropriado, transubstanciação" | 1 | doutrinaria | auto ✅ |
| 15 | Presença desde a consagração; fração não divide Cristo | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1377 | "a fracção do pão não divide Cristo" | 1 | doutrinaria | auto ✅ |
| 16 | Comunhão aumenta união e reforça unidade da Igreja | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1416 | "reforça a unidade da Igreja" | 1 | doutrinaria | auto ✅ |
| 17 | Pão de trigo e vinho da videira; palavras da consagração | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1412 | "são o pão de trigo e o vinho da videira" | 1 | doutrinaria | auto ✅ |
| 18 | Fruto da terra e também do trabalho humano; ação de graças ao Criador (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1333 | "nós damos graças ao Criador pelo pão e pelo vinho" | 1 | doutrinaria | auto ✅ |
| 19 | Só sacerdotes validamente ordenados presidem | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1411 | "Só os sacerdotes validamente ordenados podem presidir à Eucaristia" | 1 | doutrinaria | auto ✅ |
| 19a | Podem comungar os batizados não impedidos pelo direito (CDC cân. 912) | https://www.vatican.va/archive/cod-iuris-canonici/portuguese/codex-iuris-canonici_po.pdf cân. 912 | "Qualquer baptizado, que não esteja proibido pelo direito, pode e deve ser admitido" | 1 | doutrinaria | auto ✅ (correção G3; R2-g3-007: o cân. 912 cobre só a admissão; a preparação fica com §1385–1389) |
| 19b | Os cânones do CDC dizem respeito à Igreja latina | https://www.vatican.va/archive/cod-iuris-canonici/portuguese/codex-iuris-canonici_po.pdf cân. 1 | "Os cânones deste Código dizem respeito unicamente à Igreja latina." | 1 | doutrinaria | auto ✅ (correção G3) |
| 20 | "Sacerdos" designa bispos e presbíteros | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1554 | "o termo «sacerdos» designa, no uso actual, os bispos e os presbíteros" | 1 | doutrinaria | auto ✅ |
| 21 | Pecado grave: Reconciliação antes da Comunhão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1385 | "deve receber o sacramento da Reconciliação antes de se aproximar da Comunhão" | 1 | doutrinaria | auto ✅ |
| 22 | Jejum prescrito | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1387 | "os fiéis devem observar o jejum prescrito na sua Igreja" | 1 | doutrinaria | auto ✅ |
| 23 | Crianças: Penitência antes da primeira Comunhão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1457 | "As crianças devem aceder ao sacramento da Penitência antes de receberem" | 1 | doutrinaria | auto ✅ |
| 24 | Obrigação: Missa dominical e de festa; comunhão anual, preparados pela Reconciliação; recomenda frequência | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1389 | "A Igreja impõe aos fiéis a obrigação de «participar na divina liturgia" | 1 | doutrinaria | auto ✅ (correção G3) |
| 24a | A comunhão anual é feita preparados pelo sacramento da Reconciliação | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1389 | "se possível no tempo pascal (227) preparados pelo sacramento da Reconciliação" | 1 | doutrinaria | auto ✅ (correção G3) |
| 25 | Comunhão só sob o pão dá todo o fruto; duas espécies sinal mais pleno | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1390 | "a comunhão apenas sob a espécie de pão permite receber todo o fruto" | 1 | doutrinaria | auto ✅ |

## eucaristia-na-missa

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | São Justino, c. 155, a Antonino Pio; linhas permanecem | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1345 | "cerca do ano 155, para explicar ao imperador pagão Antonino Pio" | 1 | doutrinaria | auto ✅ |
| 2 | Celebram ligados à ordem "Fazei isto em memória de mim" (1 Cor 11,24-25 citado no §1356; ref. `biblia` 1 Cor 11,24-25 acrescentada em R2-g3-009; "mim" minúsculo em R2-g3-001) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1356 | "«Fazei isto em memória de Mim» (1 Cor 11, 24-25)" | 1 | doutrinaria | auto ✅ (correção G3) |
| 2a | Lc 22,19 aparece na narrativa citada no §1339 | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1339 | "Lc 22, 7-20) (173)." | 1 | doutrinaria | auto ✅ (correção G3) |
| 3 | Dois grandes momentos que formam unidade | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1346 | "Desdobra-se em dois grandes momentos, que formam basicamente uma unidade" | 1 | doutrinaria | auto ✅ |
| 4 | Liturgia da Palavra: leituras, homilia, oração universal | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1346 | "a reunião, a liturgia da Palavra, com as leituras, a homilia e a oração universal" | 1 | doutrinaria | auto ✅ |
| 5 | Liturgia eucarística: apresentação, ação de graças consecratória, comunhão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1346 | "a acção de graças consecratória e a comunhão" | 1 | doutrinaria | auto ✅ |
| 6 | Mesa da Palavra e do Corpo do Senhor | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1346 | "a da Palavra de Deus e a do corpo do Senhor" | 1 | doutrinaria | auto ✅ |
| 7 | Reunião; Cristo preside invisivelmente; todos participam; Amém | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1348 | "É Ele próprio que preside invisivelmente a toda a celebração eucarística" | 1 | doutrinaria | auto ✅ |
| 8 | Leituras AT e NT, homilia, preces | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1349 | "Depois da homilia, que é uma exortação a acolher esta Palavra" | 1 | doutrinaria | auto ✅ |
| 9 | Apresentação das oferendas, por vezes em procissão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1350 | "traz-se então para o altar, por vezes processionalmente, o pão e o vinho" | 1 | doutrinaria | auto ✅ |
| 10 | Coleta para os necessitados | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1351 | "Este costume, sempre actual, da colecta" | 1 | doutrinaria | auto ✅ |
| 11 | Anáfora: coração e cume; prefácio | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1352 | "chegamos ao coração e cume da celebração" | 1 | doutrinaria | auto ✅ |
| 12 | Epiclese sobre pão e vinho | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1353 | "pede ao Pai que envie o seu Espírito Santo" | 1 | doutrinaria | auto ✅ |
| 12a | Narração da instituição: pela força das palavras e da ação de Cristo e pelo poder do Espírito Santo, Cristo se torna presente sob as espécies do pão e do vinho | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1353 | "na narração da instituição, a força das palavras e da acção de Cristo" | 1 | doutrinaria | auto ✅ (correção G3) |
| 13 | Anamnese | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1354 | "na anamnese que se segue, a Igreja faz memória da paixão" | 1 | doutrinaria | auto ✅ |
| 14 | Comunhão precedida pelo Pai-Nosso e fração do pão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1355 | "precedida da Oração do Senhor e da fracção do pão" | 1 | doutrinaria | auto ✅ |
| 15 | Elementos sempre presentes | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1408 | "A celebração eucarística inclui sempre: a proclamação da Palavra de Deus" | 1 | doutrinaria | auto ✅ |
| 16 | Nome Missa: envio | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html §1332 | "termina com o envio dos fiéis («missio»)" | 1 | doutrinaria | auto ✅ |

## penitencia-e-reconciliacao

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | Perdão de Deus e reconciliação com a Igreja | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1422 | "são reconciliados com a Igreja, que tinham ferido com o seu pecado" | 1 | doutrinaria | auto ✅ |
| 2 | Sacramento da conversão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1423 | "É chamado sacramento da conversão" | 1 | doutrinaria | auto ✅ |
| 3 | Sacramento da confissão; confissão ao sacerdote é essencial | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1424 | "É chamado sacramento da confissão" | 1 | doutrinaria | auto ✅ |
| 4 | Vida nova pode ser perdida pelo pecado | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1420 | "pode ser enfraquecida e até perdida pelo pecado" | 1 | doutrinaria | auto ✅ |
| 5 | Instituído sobretudo para pecado grave após Batismo; "segunda tábua" | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1446 | "«a segunda tábua (de salvação), depois do naufrágio que é a perda da graça»" | 1 | doutrinaria | auto ✅ |
| 6 | Só Deus perdoa; Mc 2,5 | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1441 | "Só Deus perdoa os pecados" | 1 | doutrinaria | auto ✅ |
| 7 | Jo 20,22-23 citado | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1485 | "Recebei o Espírito Santo: àqueles a quem perdoardes os pecados" | 1 | doutrinaria | auto ✅ |
| 8 | Jo 20,22-23 (texto bíblico, inclui "soprou") | https://www.vatican.va/archive/bible/nova_vulgata/documents/nova-vulgata_nt_evang-ioannem_lt.html Jo 20,22-23 | "insufflavit et dicit eis" | 1 | doutrinaria | auto ✅ |
| 9 | Ligar e desligar (Mt 16,19; 18,18); reconciliar com a Igreja | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1444 | "dá-lhes também autoridade para reconciliar os pecadores com a Igreja" | 1 | doutrinaria | auto ✅ |
| 10 | Pecado: ofensa a Deus e atentado à comunhão com a Igreja | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1440 | "é um atentado contra a comunhão com a Igreja" | 1 | doutrinaria | auto ✅ |
| 11 | Efeito: reconciliação com Deus; verdadeira ressurreição espiritual, que devolve a dignidade de filho de Deus (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1468 | "O fim e o efeito deste sacramento são, pois, a reconciliação com Deus" | 1 | doutrinaria | auto ✅ |
| 12 | Estrutura: contrição, confissão, satisfação + ação de Deus pela Igreja | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1448 | "a saber, a contrição, a confissão e a satisfação" | 1 | doutrinaria | auto ✅ |
| 13 | Contrição: dor e detestação, propósito de não pecar | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1451 | "com o propósito de não mais pecar no futuro" | 1 | doutrinaria | auto ✅ |
| 14 | Confissão: encarar os pecados | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1455 | "Pela confissão, o homem encara de frente os pecados" | 1 | doutrinaria | auto ✅ |
| 15 | Confissão ao sacerdote parte essencial | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1456 | "A confissão ao sacerdote constitui uma parte essencial" | 1 | doutrinaria | auto ✅ |
| 16 | Satisfação ou penitência, reparar danos | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1459 | "A esta satisfação também se chama «penitência»" | 1 | doutrinaria | auto ✅ |
| 17 | Elementos da celebração | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1480 | "saudação e bênção do sacerdote, leitura da Palavra de Deus" | 1 | doutrinaria | auto ✅ |
| 18 | Confissão individual e íntegra: único modo ordinário | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1484 | "A confissão individual e íntegra e a absolvição constituem o único modo ordinário" | 1 | doutrinaria | auto ✅ (correção G3) |
| 18a | Só a impossibilidade física ou moral dispensa dessa forma | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1484 | "somente a impossibilidade física ou moral o escusa desta forma de confissão" | 1 | doutrinaria | auto ✅ (correção G3) |
| 19 | Obrigação anual após a idade da discrição | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1457 | "ao menos uma vez ao ano" | 1 | doutrinaria | auto ✅ |
| 20 | Ministros: bispos e presbíteros | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1461 | "os bispos e os presbíteros é que têm, em virtude do sacramento da Ordem" | 1 | doutrinaria | auto ✅ |
| 20a | Os presbíteros exercem o ministério na medida do encargo (faculdade) recebido do bispo ou do Papa pelo direito | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1462 | "exercem-no na medida em que receberam o respectivo encargo, quer do seu bispo" | 1 | doutrinaria | auto ✅ (correção G3) |
| 21 | Sigilo sacramental sem exceções | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1467 | "Este segredo, que não admite excepções" | 1 | doutrinaria | auto ✅ |

## uncao-dos-enfermos

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | Graça especial a quem enfrenta doença grave ou velhice | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1527 | "conferir uma graça especial ao cristão que enfrenta as dificuldades" | 1 | doutrinaria | auto ✅ |
| 2 | Igreja encomenda os doentes ao Senhor para que os alivie e salve | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1499 | "toda a Igreja encomenda os doentes ao Senhor" | 1 | doutrinaria | auto ✅ |
| 3 | Cristo médico de alma e corpo; compaixão pelos doentes | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1503 | "veio curar o homem na sua totalidade, alma e corpo" | 1 | doutrinaria | auto ✅ |
| 4 | Mc 6,13: discípulos ungiam doentes | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1506 | "ungiam com óleo numerosos doentes, e curavam-nos" | 1 | doutrinaria | auto ✅ |
| 5 | Tg 5,14-15; Tradição reconhece um dos sete sacramentos | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1510 | "A Tradição reconheceu neste rito um dos sete sacramentos" | 1 | doutrinaria | auto ✅ |
| 6 | Tg 5,14 (texto bíblico) | https://www.vatican.va/archive/bible/nova_vulgata/documents/nova-vulgata_nt_epist-iacobi_lt.html Tg 5,14 | "Advocet presbyteros ecclesiae, et orent super eum" | 1 | doutrinaria | auto ✅ |
| 7 | Testemunhos antigos; "Extrema-Unção" | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1512 | "fora-lhe dado o nome de «Extrema-Unção»" | 1 | doutrinaria | auto ✅ |
| 8 | Constituição Apostólica de 30/11/1972, após Vaticano II | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1513 | "de 30 de Novembro de 1972, na sequência do II Concílio do Vaticano" | 1 | doutrinaria | auto ✅ |
| 9 | Graça de reconforto, paz e coragem; cura se for vontade de Deus; perdão | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1520 | "uma graça de reconforto, de paz e de coragem" | 1 | doutrinaria | auto ✅ |
| 10 | União à paixão de Cristo | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1521 | "o enfermo recebe a força e o dom de se unir mais intimamente à paixão" | 1 | doutrinaria | auto ✅ |
| 11 | Graça eclesial | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1522 | "concorrem para o bem do povo de Deus" | 1 | doutrinaria | auto ✅ |
| 12 | Preparação para a última passagem | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1523 | "Uma preparação para a última passagem" | 1 | doutrinaria | auto ✅ |
| 13 | Óleo benzido se possível pelo bispo; imposição das mãos em silêncio; oração | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1519 | "impõem em silêncio - as mãos sobre os enfermos" | 1 | doutrinaria | auto ✅ |
| 14 | Óleo pode ser benzido pelo presbítero em necessidade | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1530 | "em caso de necessidade, pelo próprio presbítero celebrante" | 1 | doutrinaria | auto ✅ |
| 15 | Celebração litúrgica e comunitária; casa, hospital, igreja; Penitência antes, Eucaristia depois | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1517 | "quer tenha lugar no seio da família, quer no hospital ou na igreja" | 1 | doutrinaria | auto ✅ |
| 16 | Unção na fronte e nas mãos (rito romano) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1531 | "consiste na unção na fronte e nas mãos do doente" | 1 | doutrinaria | auto ✅ |
| 17 | Não é sacramento reservado só a quem está prestes a morrer; perigo de morte por doença ou velhice (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1514 | "«não é sacramento só dos que estão prestes a morrer" | 1 | doutrinaria | auto ✅ |
| 17a | Quem recebe deve ter atingido o uso da razão (CDC cân. 1004 §1) | https://www.vatican.va/archive/cod-iuris-canonici/portuguese/codex-iuris-canonici_po.pdf cân. 1004 §1 | "A unção dos doentes pode administrar-se ao fiel que, tendo atingido o uso da razão" | 1 | doutrinaria | auto ✅ (correção G3) |
| 18 | Repetição; antes de cirurgia; idosos | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1515 | "É conveniente receber a Unção dos Enfermos antes duma operação cirúrgica importante" | 1 | doutrinaria | auto ✅ |
| 19 | Só sacerdotes (bispos e presbíteros) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1516 | "Só os sacerdotes (bispos e presbíteros) são ministros da Unção dos Enfermos" | 1 | doutrinaria | auto ✅ |
| 20 | Eucaristia como viático | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1420-1532_po.html §1524 | "a Eucaristia como viático" | 1 | doutrinaria | auto ✅ |

## ordem

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | Ordem: sacramento do ministério apostólico; três graus | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1536 | "é, portanto, o sacramento do ministério apostólico" | 1 | doutrinaria | auto ✅ |
| 2 | Origem da palavra ordo; ordinatio | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1537 | "A palavra Ordem, na antiguidade romana, designava corpos constituídos no sentido civil" | 1 | doutrinaria | auto ✅ |
| 3 | Ordenação integra na ordem dos bispos, presbíteros, diáconos | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1538 | "a palavra ordinatio é reservada ao acto sacramental que integra na ordem dos bispos" | 1 | doutrinaria | auto ✅ |
| 4 | Tribo de Levi para o serviço litúrgico | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1539 | "Deus escolheu uma das doze tribos, a de Levi" | 1 | doutrinaria | auto ✅ |
| 5 | Cristo único mediador (1 Tm 2,5) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1544 | "«único mediador entre Deus e os homens» (1 Tm 2, 5)" | 1 | doutrinaria | auto ✅ |
| 6 | 2 Tm 1,6 citado | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1590 | "pela imposição das minhas mãos» (2 Tm 1, 6)" | 1 | doutrinaria | auto ✅ |
| 7 | 2 Tm 1,6 (texto bíblico) | https://www.vatican.va/archive/bible/nova_vulgata/documents/nova-vulgata_nt_epist-ii-timotheum_lt.html 2 Tm 1,6 | "per impositionem manuum mearum" | 1 | doutrinaria | auto ✅ |
| 8 | In persona Christi Capitis | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1548 | "age in persona Christi Capitis" | 1 | doutrinaria | auto ✅ |
| 9 | Sacerdócio ministerial a serviço do sacerdócio comum | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1547 | "o sacerdócio ministerial está ao serviço do sacerdócio comum" | 1 | doutrinaria | auto ✅ |
| 10 | Ensino, culto, governo | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1592 | "pelo ensino (munus docendi), pelo culto divino (munus liturgicum) e pelo governo pastoral" | 1 | doutrinaria | auto ✅ |
| 11 | Diáconos: não para o sacerdócio, mas para o serviço | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1569 | "não em vista do sacerdócio, mas do serviço" | 1 | doutrinaria | auto ✅ |
| 12 | Funções dos diáconos | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1570 | "presidir aos funerais e consagrar-se aos diversos serviços da caridade" | 1 | doutrinaria | auto ✅ |
| 13 | Caráter indelével; não se repete nem é temporário | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1582 | "não pode ser repetido nem conferido para um tempo limitado" | 1 | doutrinaria | auto ✅ |
| 14 | Rito essencial: imposição das mãos do bispo e oração consecratória | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1573 | "pela imposição das mãos, por parte do bispo, sobre a cabeça do ordinando" | 1 | doutrinaria | auto ✅ |
| 15 | Bispos conferem os três graus | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1576 | "conferem validamente os três graus do sacramento da Ordem" | 1 | doutrinaria | auto ✅ |
| 16 | Direito dos bispos de conferir a Ordem | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1600 | "Pertence aos bispos o direito de conferir o sacramento da Ordem" | 1 | doutrinaria | auto ✅ |
| 17 | Só varão batizado; escolha dos Doze | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1577 | "Só o varão (vir) baptizado pode receber validamente a sagrada ordenação" | 1 | doutrinaria | auto ✅ |
| 18 | Ninguém tem direito; chamado pela autoridade da Igreja | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1578 | "Ninguém tem direito a receber o sacramento da Ordem" | 1 | doutrinaria | auto ✅ |
| 19 | Celibato na Igreja latina, exceto diáconos permanentes | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1579 | "à excepção dos diáconos permanentes" | 1 | doutrinaria | auto ✅ |
| 20 | Igrejas orientais: casados podem ser diáconos e presbíteros; bispos celibatários | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1580 | "homens casados podem ser ordenados diáconos e presbíteros" | 1 | doutrinaria | auto ✅ |
| 21 | Ordenado não pode casar-se | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1580 | "aquele que recebeu o sacramento da Ordem já não pode casar-se" | 1 | doutrinaria | auto ✅ |
| 22 | Dispensa das obrigações, mas não volta a ser leigo | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1583 | "já não pode voltar a ser leigo, no sentido estrito" | 1 | doutrinaria | auto ✅ |

## matrimonio

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |
|---|---|---|---|---|---|---|
| 1 | Ordem e Matrimônio: serviço (salvação de outrem) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1534 | "Dois outros sacramentos, a Ordem e o Matrimónio, são ordenados para a salvação de outrem" | 1 | doutrinaria | auto ✅ |
| 2 | Definição do pacto matrimonial; elevado a sacramento (CDC cân. 1055 §1) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1601 | "entre os baptizados foi elevado por Cristo Senhor à dignidade de sacramento" | 1 | doutrinaria | auto ✅ |
| 3 | Deus é o autor do matrimônio; vocação inscrita na natureza | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1603 | "O próprio Deus é o autor do matrimónio" | 1 | doutrinaria | auto ✅ |
| 4 | Gn 2,18 e Gn 2,24 citados | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1605 | "«Não é bom que o homem esteja só» (Gn 2, 18)" | 1 | doutrinaria | auto ✅ |
| 5 | Caná: confirmação da bondade do matrimônio | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1613 | "a confirmação da bondade do matrimónio" | 1 | doutrinaria | auto ✅ |
| 6 | Mt 19,6: indissolubilidade | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1614 | "«Não separe, pois, o homem o que Deus uniu» (Mt 19, 6)" | 1 | doutrinaria | auto ✅ |
| 7 | Mt 19,6 (texto bíblico) | https://www.vatican.va/archive/bible/nova_vulgata/documents/nova-vulgata_nt_evang-matthaeum_lt.html Mt 19,6 | "Quod ergo Deus coniunxit, homo non separet" | 1 | doutrinaria | auto ✅ |
| 8 | Sinal eficaz da aliança de Cristo com a Igreja; verdadeiro sacramento | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1617 | "O Matrimónio cristão, por sua vez, torna-se sinal eficaz" | 1 | doutrinaria | auto ✅ |
| 9 | Graça de amar como Cristo amou a Igreja | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1661 | "a graça de se amarem com o amor com que Cristo amou a sua Igreja" | 1 | doutrinaria | auto ✅ |
| 10 | Unidade, indissolubilidade, abertura à fecundidade essenciais | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1664 | "A unidade, a indissolubilidade e a abertura à fecundidade são essenciais ao Matrimónio" | 1 | doutrinaria | auto ✅ |
| 11 | Fidelidade; o amor, por sua natureza, busca ser definitivo (paráfrase D-02) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1646 | "O amor quer ser definitivo" | 1 | doutrinaria | auto ✅ |
| 12 | Matrimônio ratificado e consumado não pode ser dissolvido | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1640 | "não pode jamais ser dissolvido" | 1 | doutrinaria | auto ✅ |
| 13 | Troca de consentimentos indispensável | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1626 | "Se faltar o consentimento, não há Matrimónio" | 1 | doutrinaria | auto ✅ |
| 14 | Consentimento: os esposos se dão e se recebem | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1627 | "pelo qual os esposos se dão e se recebem mutuamente" | 1 | doutrinaria | auto ✅ |
| 15 | Celebrado normalmente na Missa (rito latino) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1621 | "tem lugar normalmente no decorrer da santa Missa" | 1 | doutrinaria | auto ✅ |
| 16 | Esposos ministros (latino); bênção necessária no Oriente | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1623 | "são os esposos quem, como ministros da graça de Cristo" | 1 | doutrinaria | auto ✅ |
| 17 | Sacerdote/diácono recebe o consentimento; testemunhas | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1630 | "recebe o consentimento dos esposos em nome da Igreja e dá a bênção da Igreja" | 1 | doutrinaria | auto ✅ |
| 18 | Homem e mulher batizados, livres | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1625 | "um homem e uma mulher baptizados, livres para contrair Matrimónio" | 1 | doutrinaria | auto ✅ |
| 18a | "Ser livre": não ser forçado e não ter impedimento de lei natural ou eclesiástica | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1625 | "não ser constrangido; – não estar impedido por nenhuma lei natural nem eclesiástica" | 1 | doutrinaria | auto ✅ (correção G3) |
| 19 | Consentimento livre de violência; senão inválido | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1628 | "livre de violência ou de grave temor externo" | 1 | doutrinaria | auto ✅ |
| 20 | Importância da preparação | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1632 | "é de primordial importância a preparação para o matrimónio" | 1 | doutrinaria | auto ✅ |
| 21 | Penitência antes da celebração | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1622 | "recebendo o sacramento da Penitência" | 1 | doutrinaria | auto ✅ |
| 22 | Celebração pública, integrada numa celebração litúrgica (pergunta da seção Dúvidas reformulada: não fala do edifício) | https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap3_1533-1666_po.html §1663 | "é conveniente que a sua celebração seja pública, integrada numa celebração litúrgica" | 1 | doutrinaria | auto ✅ (correção G3) |

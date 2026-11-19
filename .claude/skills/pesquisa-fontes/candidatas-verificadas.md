# Candidatas a fontes — resultado da verificação (2026-11-15)

Processo: 2 subagentes pesquisadores (Nível 2 e Nível 3) → 2 subagentes verificadores
céticos (partiam do pressuposto de que cada afirmação estava errada e só aceitavam
o que provassem abrindo a página, conferindo contra o vatican.va).

**Nada aqui está aprovado.** Esta é a proposta; só entra em `fontes-aprovadas.md`
o que o usuário aprovar.

Regra geral encontrada: **nenhuma** candidata permite copiar texto. Todas servem
só para checar fatos e parafrasear com link. Nenhuma substitui o vatican.va em doutrina.

## Nível 2 — Institucionais católicas

| Fonte | Veredito | Prova de vínculo (aberta pelo verificador) | Pode sustentar | Não pode |
|---|---|---|---|---|
| `vaticannews.va` | ✅ Aprovar | Home do vatican.va liga para Vatican News (https://www.vatican.va/content/vatican/pt.html); © Dicasterium pro Communicatione | Datas de santos, contexto de eventos e atos do Papa | Doutrina; reprodução (avisos proíbem) |
| `conferenciaepiscopal.pt` | ✅ Aprovar | Discurso ad limina 2015 no vatican.va; decreto *recognitio* do Dicastério para os Bispos (30/03/2023) | Estrutura e história da Igreja em Portugal | Doutrina; reprodução |
| `cnbb.org.br` | ⚠️ Condicional (só falta licença de reuso) | Carta de João Paulo II pelos 50 anos (2002) e videomensagem de Francisco (2021) no vatican.va; data 14/10/1952 bate | História da Igreja no Brasil, datas institucionais | Doutrina; cópia; notícias/opinião sociopolítica |
| `agencia.ecclesia.pt` | ⚠️ Condicional | Editada pelo Secretariado de Comunicações Sociais da CEP (página da CEP + Livro de Estilo) | Notícias recentes da Igreja em Portugal | Doutrina |
| `ucp.pt` | ⚠️ Condicional | Estatutos (2006): instituição da CEP; JP II 1987 §7 cita a UCP | Artigos acadêmicos, item a item | Doutrina; repositório e licença não verificados |
| `puc-rio.br` | ⚠️ Condicional (fraco) | Videomensagem de Leão XIV (2025) cita a PUC-Rio; decreto de 1947 só autodeclarado | Artigos acadêmicos, item a item | Doutrina; fatos sem confirmação cruzada |
| `liturgia.pt` | ⚠️ Condicional | Listado pela CEP como Secretariado Nacional de Liturgia | Nada até o site abrir (HTTP 403) | — |
| `edicoescnbb.com.br` | ❌ Rejeitar como fonte | Editora oficial da CNBB (cnbb.org.br) — mas é loja | Só referência bibliográfica | Conteúdo |

## Nível 3 — Referência histórica/teológica

| Fonte | Veredito | Pode sustentar | Não pode |
|---|---|---|---|
| Perspectiva Teológica (FAJE) — `faje.edu.br`, `scielo.br/j/pteo` | ✅ Aprovar | História e interpretação (ex.: número de 2025 sobre os 1700 anos de Niceia, coerente com CIC 465), atribuídas ao autor. CC BY 4.0 (um link aponta BY-NC: tratar como BY-NC) | Doutrina; leitura política apresentada como fato |
| `newadvent.org` (Catholic Encyclopedia 1907–14, Padres, Suma) | ⚠️ Condicional | Fatos históricos (Niceia, ΙΧΘΥΣ, ritos), textos dos Padres e da Suma para conferir. Verbetes com Nihil Obstat/Imprimatur | Doutrina. **Divergência:** verbete Batismo trata limbo/exclusão da visão de Deus, contra CIC 1261 — nunca usar para escatologia. Copiar transcrição (© New Advent) |
| Teocomunicação (PUCRS) — `revistaseletronicas.pucrs.br/teo` | ⚠️ Condicional | Interpretação parafraseada (ex.: Hackmann 2008 sobre crianças sem Batismo, coerente com CIC 1261) | Reprodução (licença CC BY vs BY-NC-ND conflitante) |
| `ccel.org` | ⚠️ Condicional | Conferir textos primários (NPNF: cânones, Credo de Niceia) | Interpretação (curadoria protestante); uso comercial |
| `sourcebooks.web.fordham.edu` | ⚠️ Condicional | Conferir texto primário com atribuição | Uso comercial; datas (pouco rigor nas referências) |
| `corpusthomisticum.org` | ⚠️ Condicional | Conferir o latim de Santo Tomás | Reprodução (todos os direitos reservados) |
| REB — `revistaeclesiasticabrasileira.itf.edu.br` | ⚠️ Condicional (não usar ainda) | Paráfrase atribuída, sem fins comerciais | Tudo até provar ISSN, editora e versão da licença |
| `encyclopedia.com` (New Catholic Encyclopedia) | ❌ Rejeitar | Só pista bibliográfica | Citação (edição/aprovação não provadas) |
| `britannica.com` | ❌ Rejeitar | — | Inacessível (HTTP 403) |
| `catholic.com/encyclopedia` | ❌ Rejeitar | — | Não verificável; duplicata da CE 1913 coberta pelo New Advent |

## Correções que os verificadores fizeram nos pesquisadores
- CNBB: Dom Helder foi "secretário-geral", a página não diz "primeiro".
- Vatican News: as URLs citadas pelo pesquisador não provavam o vínculo; a prova é a home do vatican.va.
- CCEL: não é "mantida pela Calvin University", só hospedada lá (copyright de Harry Plantinga).
- Fordham: licença proíbe uso comercial (não é só "atribuição").
- Niceia: "318 bispos" é tradição de Atanásio, não está no CIC — escrever "segundo a tradição, 318".
- O latim do CIC 1213 na página do vatican.va tem erros de transcrição; não citar o latim dali.

## Ainda não verificado
- Domínio público das obras originais do New Advent (plausível pela data, nenhuma página afirma).
- Licenças de cnbb.org.br, conferenciaepiscopal.pt, ucp.pt, puc-rio.br, agencia.ecclesia.pt.
- liturgia.pt (403), britannica.com (403), catholic.com (acesso bloqueado pelas permissões da sessão).

## Bíblia e Catecismo em pt-BR (2026-11-18)

Processo: um pesquisador abriu as páginas (WebFetch, curl e navegador para os sites SPA).
Depois, um subagente verificador cético reabriu cada URL, partindo do pressuposto de que
cada afirmação estava errada. O verificador **refutou em parte** a conclusão sobre o CIC
(achou o texto em clerus.org), e o pesquisador reabriu e confirmou esse achado.

**Nada aqui está aprovado.** Só entra em `fontes-aprovadas.md` o que o autor aprovar.
Nenhuma candidata traz termos que **autorizem** citação. "Citação curta" abaixo significa
trecho breve, com crédito e link, sob o direito de citação da lei. Nenhuma página concede
essa citação. É uma decisão do autor, e não é parecer jurídico.

### D-01 — Bíblia em pt-BR

| Fonte | Veredito | Prova de vínculo (aberta) | Pode sustentar | Não pode |
|---|---|---|---|---|
| `clerus.org/bibliaclerusonline/PT/` — **Bíblia Sagrada CNBB (2002)**, no site da Congregação para o Clero | ⚠️ Condicional (melhor vínculo) | Documento da Congregação para o Clero no vatican.va (19/03/1999) chama www.clerus.org de "electronic library ... set up by the Congregation for the Clergy" (https://www.vatican.va/roman_curia/congregations/cclergy/documents/rc_con_cclergy_doc_19031999_priest_en.html). Página de João: "João - Bíblia Sagrada CNBB (2002)", crédito "®Edições CNBB" (https://www.clerus.org/bibliaclerusonline/PT/0b.htm). Tradução da CNBB: a loja oficial vende a "Bíblia Sagrada CNBB" | Link por capítulo e citação curta com crédito "Bíblia Sagrada CNBB / Edições CNBB". URLs opacas, por âncora: `PT/<arquivo>.htm#<âncora>` (ex.: Jo 3 = https://www.clerus.org/bibliaclerusonline/PT/hun.htm#fe). Não há âncora por versículo | Reproduzir trechos longos. Nenhuma página traz licença. Riscos: domínio legado (o vatican.va hoje lista o Dicastério em clerus.va), site em frames e iso-8859-1, texto de 2002, que pode diferir da edição impressa atual |
| `biblia.paulus.com.br` — **Bíblia Sagrada – Edição Pastoral** (Paulus) | ⚠️ Condicional (melhor URL) | Imprimatur da Presidência da CNBB, Brasília, 26/11/1991, assinado por D. Luciano Mendes de Almeida (https://www.paulus.com.br/biblia-pastoral/_P1.HTM). Editora da Pia Sociedade de São Paulo (rodapé). A igualdade com a Società San Paolo é **inferida**: a Paulus cita a fundação por Alberione em 1914, e o vatican.va tem o discurso de Francisco à Família Paulina (2014) | Link por versículo e citação curta com crédito. Padrão legível: `https://biblia.paulus.com.br/biblia-pastoral/<testamento>/<grupo>/<livro>/<cap>/<vers>`, ex.: `.../novo-testamento/evangelhos/evangelho-segundo-sao-joao/3/16` | Reproduzir: "Reprodução proibida. PAULUS é detentora exclusiva dos direitos autorais" (https://www.paulus.com.br/biblia-pastoral/_INDEX.HTM). Não há página de termos de uso. A SPA não mostra o imprimatur (ele está na edição IntraText de 2002). Notas e títulos da edição são interpretativos: não usar como doutrina |
| `a12.com/biblia` (Editora Santuário / Portal A12) | ⚠️ Fraco | A página diz só "Bíblia online Editora Santuário". Tradução e imprimatur não aparecem, e o vínculo eclesial não foi provado no vatican.va | Nada até identificar a tradução. URL legível existe: `/biblia/novo-testamento/sao-joao/3/16` | A política de direitos autorais proíbe reproduzir "sem autorização" escrita |
| `claretianos.com.br/biblia-ave-maria-online/` (Província Claretiana, Bíblia Ave-Maria) | ❌ Rejeitar | Instituto religioso (autodeclarado). Não verificado no vatican.va | — | Não há URL por capítulo (a URL não muda) nem termos de uso |
| `cnbb.org.br` / `edicoescnbb.com.br` | ❌ Não hospedam a Bíblia | cnbb.org.br/biblia/ é uma resenha de livro. Edições CNBB é loja | Só referência bibliográfica da edição impressa | Leitura online: não existe |
| `bibliacatolica.com.br`, `bibliaonline.com.br`, apps de loja | ❌ Rejeitar | Agregadores sem editora provada (bibliacatolica: HTTP 403) | — | Tudo |
| `vatican.va` | — | https://www.vatican.va/archive/bible/index_po.htm só tem chinês, espanhol, inglês, italiano e latim, e remete às Conferências Episcopais | — | Bíblia em português: não existe lá |

### D-02 — Catecismo (CIC) em pt-BR

| Fonte | Veredito | Prova de vínculo (aberta) | Pode sustentar | Não pode |
|---|---|---|---|---|
| `clerus.org/clerus/dati/2007-11/20-13/` — CIC em grafia brasileira (5 arquivos: `01PrologoCIC_.html`, `02Part1_CIC_.html`, `03Part2_CIC_.html`, `04Part3_CIC_.html`, `05Part4_CIC_.html`) | ⚠️ Não usar para citar | Mesmo domínio da Congregação para o Clero (ver acima). Os metadados dizem "Congregazione per il Clero", 2007. Grafia: "Batismo" e "fato", sem nenhum "Baptismo" | No máximo, conferir a redação brasileira de um trecho já localizado no vatican.va | Citar § ou linkar parágrafo: o texto **não tem números de parágrafo**. Não traz crédito de edição (CNBB/Loyola) nem licença. Texto **anterior a 2018** (o §2267 sobre pena de morte está na redação antiga). Há erros de digitalização ("c de tutelar", "com provadas") |
| `clerus.org/bibliaclerusonline/PT/on.htm` | ❌ Não é pt-BR | Copia o vatican.va (link para cathechism_po, "Copyright © Libreria Editrice Vaticana", grafia "Baptismo") | — | — |
| Compêndio do CIC no vatican.va (`archive_2005_compendium-ccc_po.html`) | ❌ Não é pt-BR | Grafia de Portugal ("Baptismo", "facto", "acção") | — | — |
| CNBB / Edições CNBB / Loyola | ❌ Não há texto online | A edição brasileira (CNBB/Loyola) só aparece à venda, em lojas | Só referência bibliográfica | — |

Conclusão D-02: **não há CIC pt-BR online confiável para citação**. O texto citável segue sendo o
do vatican.va (pt-PT). Se o autor quiser a grafia brasileira, a saída é a edição impressa CNBB/Loyola
como referência bibliográfica, com link para o § no vatican.va.

### Correções do verificador
- A igualdade Pia Sociedade de São Paulo = Società San Paolo é inferida: nenhuma página a declara.
- "clerus.org é legado" é inferência: o vatican.va lista clerus.va, mas não declara clerus.org desativado.
- A ausência da Bíblia CNBB em cnbb.org.br não foi provada de forma exaustiva: só não se achou nenhum leitor.
- O CIC pt-BR em clerus.org existe (refutou a conclusão inicial "não há"), mas sem § nem crédito.

## Bíblia reproduzível em português (2026-11-18)

Pergunta do autor: qual tradução católica (73 livros) pode ser **reproduzida inteira** num app
online? Processo: um pesquisador abriu as páginas (WebFetch, curl, `pdftotext` e `grep` nos
OCR do archive.org). Depois, um subagente verificador cético reabriu cada URL. Ele confirmou
todos os pontos, com três correções (ver abaixo). A busca aberta serviu só para **descobrir**
candidatas. Nada disto vira conteúdo do app.

**Nada aqui está aprovado.** Só entra em `fontes-aprovadas.md` o que o autor aprovar.
**Isto não é parecer jurídico.** As datas de domínio público são cálculos nossos, feitos sobre a
Lei 9.610/98 (https://www.planalto.gov.br/ccivil_03/leis/l9610.htm):
- art. 41: o prazo é de 70 anos, contados a partir de "1° de janeiro do ano subseqüente" ao da morte;
- art. 42: numa coautoria indivisível, o prazo conta da morte do último coautor;
- art. 14: quem traduz ou adapta uma obra em domínio público tem direitos sobre **a sua versão**. Isso alcança revisões, notas e atualizações modernas.

| Tradução | Católica/aprovação | Situação de direitos (com prova) | Texto digital de onde extrair | Legibilidade | Veredito |
|---|---|---|---|---|---|
| **Pe. Manuel de Matos Soares** (Vulgata; ed. de 1956 "segundo os textos originais") | Católica, com 73 livros. Foi feita a pedido do bispo do Porto. Segundo Herculano Alves (OFMCap, UCP), foi "a única Bíblia católica completa" em Portugal entre as décadas de 30 e 60 (https://recil.ulusofona.pt/bitstream/10437/7982/1/panorama_traducoes_biblia_portugues_seculo_xx.pdf). Há imprimatur nas edições impressas, mas **não o vimos** | Morreu em **1957** ("o Pe. Matos Soares falecia em 1957", mesmo artigo). Pelo art. 41, ainda está **protegida** e entra em domínio público no Brasil em **1º/01/2028** (cálculo). Riscos: (1) Luiz Gonzaga da Fonseca, do PIB, "revisto cuidadosamente". Se contar como coautor, vale o art. 42. Um "da Fonseca, Aloisius" SJ português morreu em Roma em 21/05/1963 (https://jesuitonlinenecrology.bc.edu/catalog/96398). Se for ele, o prazo iria a **1º/01/2034**. A identidade é **inferência**. (2) As edições brasileiras foram "revista[s] pelas edições Paulinas do Brasil" a partir de 1975. Essas revisões têm direitos próprios (art. 14). Use só a edição portuguesa de 1956 ou anterior. (3) A reedição da Ecclesiae (2022) tem projeto editorial próprio, não use | https://github.com/Avelentis/biblia (fork idêntico: https://github.com/hjalves/biblia): ed. de 1956, 73 livros, JSON/Markdown, CC BY 4.0. **Mas** o README afirma que o original "não pertence a ninguém", o que é falso hoje no Brasil. A licença só passa a valer de verdade quando a obra cair em domínio público. A fonte do scan não é nomeada. As digitalizações no archive.org foram enviadas por anônimos | Português do século XX, legível. O texto do repositório está em **pt-PT** com AO90 ("connosco", "Génesis"). Para pt-BR seria preciso adaptar, e a adaptação seria obra nossa | ⚠️ **Melhor candidata para o módulo futuro**, não antes de 2028. Antes de usar, é preciso confirmar o papel de Fonseca e conferir o texto digital contra um scan de 1956 de procedência clara |
| **Pe. António Pereira de Figueiredo** (Vulgata, 1778–1790) | Tradução católica completa da Vulgata. Herculano Alves (mesmo artigo) diz que, depois que os protestantes a editaram, "praticamente não foi mais utilizada pela Igreja Católica". Aprovação eclesiástica **não verificada** | Morreu em **1797** (https://pt.wikisource.org/wiki/Autor:Ant%C3%B3nio_Pereira_de_Figueiredo), então a tradução está em **domínio público**. Notas, revisões e grafia de edições posteriores podem ter direitos próprios (art. 14). Exemplos: as notas de Delaunay na Garnier de 1864 e a edição "Ano Santo" de 1950 | **Não há transcrição confiável com os 73 livros.** No Wikisource só há scans em projeto de transcrição, com links vermelhos (https://pt.wikisource.org/wiki/B%C3%ADblia). As edições de Londres de 1821 e de 1866 (Harrison), feitas por sociedade bíblica, **não têm os deuterocanônicos**: o OCR dá 0 ocorrências de Machab, Ecclesiastico, TOBIAS e JUDITH (https://archive.org/details/bibliasagradacon00figu). O iterfidei.com/pt/biblia tem 73 livros da ed. de 1950, mas é da Havlen Works LLC e diz "Todos os direitos reservados". Não serve como fonte de extração | Português de Portugal do século XVIII, **arcaico** ("erão", "hum"). Difícil para iniciantes | ⚠️ Possível hoje, mas caro: seria preciso transcrever por conta própria um scan **católico** de 73 livros, de procedência clara (por exemplo, a edição de Lisboa de 1790 numa biblioteca nacional). Também seria preciso confirmar a aprovação eclesiástica |
| **Bíblia Livre** (BLIVRE) | ❌ Não é católica. Tem 66 livros, sem deuterocanônicos (https://ebible.org/porbr2018/index.htm). Vem de Almeida, de 1819 | CC BY 4.0 Brasil, "copyright © 2018 Diego Santos, Mario Sérgio, e Marco Teles" (https://ebible.org/porbr2018/copyright.htm). Uso comercial permitido, com atribuição | eBible.org (USFM, HTML) | pt-BR atual | ❌ Rejeitar. Falta o cânon católico |
| **Bíblia Portuguesa Mundial** (eBible `porbrbsl`) | ❌ Não é católica e não tem aprovação. Inclui os deuterocanônicos, mas também 3–4 Macabeus, Oração de Manassés, Salmo 151 e 1–2 Esdras. Ester e Daniel gregos vêm como livros separados (https://ebible.org/porbrbsl/index.htm) | "Public Domain" (https://ebible.org/find/details.php?id=porbrbsl) | eBible.org. É um "rascunho de tradução... ainda em revisão", **sem tradutor nomeado**, e tem nomes não traduzidos ("Zephaniah", "Haggai") | pt-BR atual | ❌ Rejeitar. A licença é aberta, mas a tradução não é católica e a procedência não é confiável |
| **Nova Vulgata** (latim, Santa Sé) | ✅ É o texto latino oficial da Igreja | Não tem licença aberta. A página do vatican.va não traz licença (https://www.vatican.va/archive/bible/nova_vulgata/documents/nova-vulgata_index_lt.html). Os avisos legais permitem só uso "personal and non-profit" e pedem autorização escrita do DPC (spc@spc.va) para outros usos (https://www.vatican.va/content/vatican/en/legal-notes.html). A LEV detém os direitos dos atos da Santa Sé (https://www.vatican.va/roman_curia/institutions_connected/lev/docs_lev/copyright_en.htm). A página não cita a Bíblia de forma expressa | vatican.va | Latim. Não serve para iniciantes | ❌ Não serve para o módulo. No máximo, uma referência com link |
| **Traduções modernas** (CNBB, Paulus/Bíblia Pastoral, Ave-Maria, Vozes, Loyola) | ✅ Católicas e aprovadas (ver a seção anterior) | Protegidas. A Paulus diz: "Reprodução proibida". Nenhum site tem página pública de licenciamento para apps (só os sites abertos foram conferidos, não cada site inteiro) | Só por contrato com a editora | pt-BR atual, a melhor legibilidade | ⚠️ **Caminho alternativo**: pedir licença. Contatos oficiais: CNBB pelo formulário https://www.cnbb.org.br/fale-conosco/ (assunto "Edições CNBB"); Paulus em https://loja.paulus.com.br/fale-conosco (a matéria da PublishNews cita o Centro Bíblico Paulus); Ave-Maria em sac@avemaria.com.br; Vozes em faleconosco@vozes.com.br; Loyola em sac@loyola.com.br. Nada foi negociado |

### Correções do verificador
- A Bíblia Livre usa CC BY 4.0 **Brasil** e se declara "um trabalho em andamento".
- Nas edições de Figueiredo de 1821 e 1866, "Tobias" e "Baruch" são pessoas de Esdras, Neemias e Zacarias. Não estão em Jeremias.
- O iterfidei.com nomeia um operador nos metadados: Havlen Works LLC (salve@iterfidei.com).

### Conclusão
Hoje **não existe** uma Bíblia católica em português, com 73 livros, que ao mesmo tempo esteja comprovadamente
em domínio público ou sob licença aberta **e** tenha transcrição digital confiável. A Bíblia Portuguesa Mundial
é aberta e digital, mas não é católica nem confiável. A de Matos Soares é católica e digital, mas ainda está
protegida até o fim de 2027 (talvez até 2033). A de Figueiredo é católica e livre, mas não tem transcrição
confiável e é arcaica.

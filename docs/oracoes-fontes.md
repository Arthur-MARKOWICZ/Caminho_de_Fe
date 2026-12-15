# Orações: fontes e trilha de auditoria

Registro de onde vem o texto das sete orações de `content/prayers/`, como cada uma foi classificada e o que ficou de fora. Pertence à change `lista-oracoes`. O PDF do manual **não** está no repositório e não deve ser versionado nem copiado para cá.

**Estado da transcrição: pendente de revisão palavra por palavra pelo autor (Arthur Markowicz).** O texto foi transcrito das imagens das páginas e conferido contra a extração de texto do mesmo PDF. Enquanto o autor não revisar cada oração contra o PDF, os arquivos trazem `responsavelEditorial` como exigem as verificações do pacote, mas a revisão humana ainda não aconteceu.

## Livro de origem

- Título: *Manual de Orações e da Vida Cristã*.
- Editora: Arquidiocese de São Paulo; primeira publicação pela ACN (Aid to the Church in Need), 2019.
- ISBN: 978-85-61995-04-1.
- A página de créditos diz "Copyright Arquidiocese de São Paulo". O livreto é marcado "venda proibida" (distribuição gratuita).
- A numeração de páginas do PDF é igual à impressa.

| Oração | id | Página |
|---|---|---|
| Pai Nosso | `pai-nosso` | 12 |
| Ave Maria | `ave-maria` | 13 |
| Glória (Louvor à Santíssima Trindade) | `gloria` | 13 |
| Profissão de Fé (Símbolo dos Apóstolos) | `credo` | 14 |
| Ato de Contrição | `ato-de-contricao` | 18 |
| Oração ao Anjo da Guarda (título no site: "Anjo da Guarda") | `anjo-da-guarda` | 23 |
| Salve Rainha (Salve Regina) | `salve-rainha` | 68 |

Regras da transcrição: texto como impresso, sem notas de rodapé, sem introduções e sem os títulos do livreto. Pai Nosso, Ave Maria, Glória e Anjo da Guarda são impressos em versos e mantêm uma linha por verso. Símbolo dos Apóstolos, Ato de Contrição e Salve Rainha são impressos como parágrafo corrido (as quebras de linha da página são só de diagramação, com hifenização no fim de linha), então ficam em um parágrafo. Foi usado só o Símbolo dos Apóstolos (p. 14), não o Niceno-Constantinopolitano.

## Resposta das Edições CNBB ao autor

Resumo, com palavras próprias, da resposta escrita recebida pelo autor (não é parecer jurídico):

- Orações tradicionais, nas formulações de domínio público, podem ser reproduzidas sem autorização das Edições CNBB.
- Isso não se estende automaticamente a traduções, adaptações ou formulações tiradas de obras protegidas, em especial livros litúrgicos oficiais.
- As Edições CNBB não licenciam textos do Missal Romano.
- As Edições CNBB não licenciam a tradução da Bíblia da CNBB para sites de terceiros.
- O licenciamento para aplicativos está temporariamente suspenso.

Data da resposta: a preencher pelo autor.

A resposta é uma declaração da editora; não fala pela Arquidiocese de São Paulo, titular do copyright do manual. Uma confirmação de cortesia da Arquidiocese ou da ACN continua como acompanhamento opcional.

## Lista de exclusão

Ficam de fora por virem de livros litúrgicos ou da Bíblia da CNBB: o Credo Niceno-Constantinopolitano, o "Glória a Deus nas alturas", o Magnificat, qualquer texto de Escritura (a Bíblia entra só como referência, nunca copiada) e o Angelus. O Angelus saiu do escopo porque a oração final difere entre o manual e o Compêndio do `vatican.va`, e não foi possível ligá-la a uma fonte não litúrgica.

## Fontes verificadas e descartadas

- `vatican.va`: textos em português europeu e termos do site limitam o uso a fins pessoais e sem fins lucrativos. Usado só para citar parágrafos do Catecismo como referência e para o latim.
- Vatican News: não usado.
- Opus Dei: reprodução proibida sem autorização.
- Edição Ave-Maria da Bíblia: reprodução total ou parcial reservada.
- Portal A12: página de direitos autorais ilegível.
- Portal Kairos: só hospeda o PDF do manual.

## Classificação editorial (tarefa 6.2)

Tema (`classificacaoTematica`): `oracoes`, o mesmo padrão dos demais (nome da seção). Datas de publicação e de última revisão: 2026-12-15. Responsável editorial: Arthur Markowicz.

| Oração | Natureza | Referências | Por quê |
|---|---|---|---|
| Pai-Nosso | doutrinária | Mt 6,9-13 (bíblia); CIC §2759-2767 | fonte primária para a oração e para a origem |
| Ave-Maria | doutrinária | Lc 1,28 e Lc 1,42 (bíblia); CIC §2676 | fonte primária para as duas partes |
| Credo | doutrinária | CIC §194 | o Catecismo trata o Símbolo e a sua origem |
| Glória | interpretativa | CIC §232 | sem fonte aprovada para a fórmula; a referência trata da Trindade |
| Salve Rainha | interpretativa | CIC §969 | sem fonte aprovada para o texto; a referência trata da invocação de Maria |
| Ato de Contrição | interpretativa | CIC §1451 | sem fonte aprovada para a fórmula; a referência trata da contrição |
| Anjo da Guarda | interpretativa | CIC §336 | sem fonte aprovada para a fórmula; a referência trata dos anjos |

Todas as referências do Catecismo foram abertas em `vatican.va` e conferidas. As referências bíblicas são só citação, sem o texto. Para as quatro orações interpretativas, a referência sustenta o tema, não a redação da fórmula; se uma fonte aprovada para a fórmula aparecer, a natureza pode mudar.

`origem` existe só para Pai-Nosso (CIC §2759-2767) e Credo (CIC §194-196), em paráfrase: os discípulos pediram "Senhor, ensina-nos a orar"; a tradição litúrgica conservou o texto de Mateus; as primeiras comunidades rezavam o Pai-Nosso três vezes ao dia. O Símbolo dos Apóstolos é chamado assim por ser considerado resumo fiel da fé dos Apóstolos e é o antigo símbolo batismal da Igreja de Roma; o Catecismo não afirma que os Apóstolos o escreveram.

`latim` existe só para Pai-Nosso (Catecismo em latim, `https://www.vatican.va/archive/catechism_lt/p4s2_lt.htm`, §2759) e Credo (`https://www.vatican.va/archive/catechism_lt/p1s1c3a2_lt.htm`, só as linhas do Símbolo dos Apóstolos, sem as do Niceno). O latim foi lido por uma ferramenta de leitura de páginas que resume o texto: o autor deve conferi-lo letra por letra contra a página. O latim das outras cinco orações não tem fonte verificada e foi omitido.

Os arquivos guardam `origem` e `latim` como texto entre aspas com `\n`, porque o leitor de YAML do formulário do admin não lê blocos `|`.

## Nota de revisão por oração (tarefa 6.4)

Cada texto foi comparado com a lista de exclusão: nenhum é o Credo Niceno-Constantinopolitano, o "Glória a Deus nas alturas", o Magnificat, o Angelus ou a sua oração final, nem contém texto de Escritura; as notas de rodapé e as introduções do manual ficaram de fora. Em cada linha, "revisão do autor" fica a preencher.

| Oração | Página | Conferido contra a lista de exclusão | Revisão do autor |
|---|---|---|---|
| Pai-Nosso | 12 | sim | pendente |
| Ave-Maria | 13 | sim | pendente |
| Glória | 13 | sim | pendente |
| Credo (Símbolo dos Apóstolos) | 14 | sim; é o Símbolo dos Apóstolos, não o Niceno | pendente |
| Ato de Contrição | 18 | sim | pendente |
| Anjo da Guarda | 23 | sim | pendente |
| Salve Rainha | 68 | sim | pendente |

A fórmula do Credo e a do Ato de Contrição podem coincidir com a de algum livro litúrgico; se o autor ou a Arquidiocese apontar dúvida, a oração espera, não o texto é alterado.

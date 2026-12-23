# search Specification

## Purpose
Permite ao leitor encontrar lições, entradas da biblioteca, termos do glossário e eventos da linha do tempo digitando uma palavra, sem precisar saber onde o conteúdo está nem como é acentuado.

## Requirements

### Requirement: Search covers all published content kinds
O sistema SHALL buscar no pacote carregado em lições, entradas da biblioteca, termos do glossário, eventos da linha do tempo, orações, santos e pecados capitais, comparando o termo com título, resumo e corpo (o termo do glossário e a definição, no caso do glossário). Cada resultado SHALL informar o tipo (`lesson`, `library`, `glossary`, `timeline`, `prayer`, `saint` ou `sin`), o identificador, o título, um trecho de contexto e o caminho da página do conteúdo.

#### Scenario: Match across kinds
- **WHEN** o leitor busca uma palavra presente numa lição e num termo do glossário
- **THEN** a resposta traz um resultado de cada tipo, com o caminho de cada página

#### Scenario: Lesson path
- **WHEN** uma lição aparece no catálogo
- **THEN** o resultado usa o caminho completo da primeira posição dela no catálogo

#### Scenario: Prayer is found
- **GIVEN** a oração `Salve Rainha` no pacote
- **WHEN** o leitor busca `salve rainha`
- **THEN** a resposta traz um resultado do tipo `prayer` com o caminho `/oracoes/salve-rainha`

#### Scenario: Saint is found by name
- **GIVEN** o santo `Santo Agostinho` no pacote
- **WHEN** o leitor busca `agostinho`
- **THEN** a resposta traz um resultado do tipo `saint` com o caminho `/santos/santo-agostinho`

#### Scenario: Capital sin is found
- **GIVEN** o pecado capital `Inveja` no pacote
- **WHEN** o leitor busca `inveja`
- **THEN** a resposta traz um resultado do tipo `sin` com o caminho `/pecados-capitais/inveja`

### Requirement: Matching ignores accents and letter case
O casamento SHALL ser por substring do texto, ignorando acentos do português e maiúsculas e minúsculas, tanto no termo quanto no conteúdo.

#### Scenario: Unaccented query finds accented text
- **WHEN** o leitor busca `espirito`
- **THEN** o conteúdo que contém "Espírito" é encontrado

#### Scenario: Partial word
- **WHEN** o leitor busca `espir`
- **THEN** o conteúdo que contém "Espírito" é encontrado

### Requirement: Results are ordered by where the term matched
O sistema SHALL ordenar os resultados pelo melhor campo que casou (título, depois resumo, depois corpo). Em empate, SHALL ordenar por tipo (lição, biblioteca, glossário, linha do tempo, oração, santo, pecado capital) e depois pelo título ignorando acento e caixa. A ordem SHALL ser a mesma para a mesma busca.

#### Scenario: Title beats body
- **WHEN** um item tem o termo no título e outro só no corpo
- **THEN** o item do título vem antes

#### Scenario: Prayer comes after other kinds on a tie
- **GIVEN** uma lição e uma oração com o termo no título
- **WHEN** o leitor faz a busca
- **THEN** a lição vem antes da oração

#### Scenario: Saint comes last on a tie
- **GIVEN** uma oração e um santo com o termo no título
- **WHEN** o leitor faz a busca
- **THEN** a oração vem antes do santo

### Requirement: Results carry a context snippet
Cada resultado SHALL trazer um trecho de texto do primeiro campo em que o termo casou, tirado do texto original (com acento e caixa), contendo o termo. Quando o termo casou só no título, o trecho SHALL vir do resumo.

#### Scenario: Snippet keeps original text
- **WHEN** a busca `espirito` casa um corpo com "Espírito Santo"
- **THEN** o trecho mostra "Espírito Santo" com a grafia original

### Requirement: Query and result limits
O sistema SHALL recusar com erro de requisição inválida uma busca cujo termo, depois de aparado e dobrado, tenha menos de 2 caracteres. A resposta SHALL trazer no máximo 50 resultados e o total de itens que casaram.

#### Scenario: Query too short
- **WHEN** o termo tem menos de 2 caracteres úteis
- **THEN** o sistema responde `400` e não busca

#### Scenario: More matches than the limit
- **WHEN** mais de 50 itens casam
- **THEN** a resposta traz 50 resultados e o `total` real

### Requirement: Search reflects the loaded package
O índice SHALL ser construído a partir do pacote carregado e SHALL ser refeito quando o pacote é recarregado, sem reiniciar o servidor.

#### Scenario: Reload updates results
- **WHEN** o pacote é recarregado com um título novo
- **THEN** a busca por esse título o encontra e deixa de achar o título antigo

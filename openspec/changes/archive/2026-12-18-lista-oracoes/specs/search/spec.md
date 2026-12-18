# Spec Delta

## MODIFIED Requirements

### Requirement: Search covers all published content kinds
O sistema SHALL buscar no pacote carregado em lições, entradas da biblioteca, termos do glossário, eventos da linha do tempo e orações, comparando o termo com título, resumo e corpo (o termo do glossário e a definição, no caso do glossário). Cada resultado SHALL informar o tipo (`lesson`, `library`, `glossary`, `timeline` ou `prayer`), o identificador, o título, um trecho de contexto e o caminho da página do conteúdo.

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

### Requirement: Results are ordered by where the term matched
O sistema SHALL ordenar os resultados pelo melhor campo que casou (título, depois resumo, depois corpo). Em empate, SHALL ordenar por tipo (lição, biblioteca, glossário, linha do tempo, oração) e depois pelo título ignorando acento e caixa. A ordem SHALL ser a mesma para a mesma busca.

#### Scenario: Title beats body
- **WHEN** um item tem o termo no título e outro só no corpo
- **THEN** o item do título vem antes

#### Scenario: Prayer comes after other kinds on a tie
- **GIVEN** uma lição e uma oração com o termo no título
- **WHEN** o leitor faz a busca
- **THEN** a lição vem antes da oração

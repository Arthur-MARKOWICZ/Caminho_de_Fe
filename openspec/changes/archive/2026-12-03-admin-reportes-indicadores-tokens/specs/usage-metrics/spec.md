## ADDED Requirements

### Requirement: Admin reads usage metrics through the API and panel
`GET /api/v1/admin/metrics/active`, `/completion` e `/quiz` SHALL devolver os mesmos agregados de `server metrics active|completion|quiz`, com os mesmos parâmetros (`days`, `limit`), as mesmas regras de janela e ordenação, e a mesma máscara `<5`. O painel SHALL ter uma tela "Indicadores" que os exibe. A consulta SHALL ser a mesma da CLI, sem cópia. Somente admins SHALL acessar as rotas, e elas MUST NOT escrever no banco.

#### Scenario: API matches the CLI
- **GIVEN** os mesmos dados no banco
- **WHEN** a rota `completion` e `server metrics completion --json` são consultadas
- **THEN** os números coincidem

#### Scenario: Only aggregates are returned
- **WHEN** qualquer rota de métricas é chamada
- **THEN** a resposta não contém id, e-mail nem qualquer campo de conta

#### Scenario: Small group is masked in the API
- **GIVEN** uma questão com 3 respostas
- **WHEN** o admin consulta `quiz`
- **THEN** o total vem como `<5` e a fração errada não vem

#### Scenario: Access control
- **WHEN** um aprendiz, um visitante ou um token de agente chama a rota
- **THEN** a resposta é 403, 401 e 403, respectivamente

#### Scenario: Empty database
- **GIVEN** nenhuma atividade
- **WHEN** o admin abre a tela "Indicadores"
- **THEN** ela informa que não há dados, sem erro

#### Scenario: Invalid window
- **WHEN** `days` ou `limit` não é um inteiro positivo, ou `days` passa de 36500 (na API e na CLI)
- **THEN** a resposta é 400

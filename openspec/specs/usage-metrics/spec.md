# usage-metrics Specification

## Purpose
Dar ao autor agregados anônimos de uso (aprendizes ativos, conclusão por trilha e erro por questão) por CLI, sem rastrear pessoas nem expor dados de contas.

## Requirements

### Requirement: Author reads usage metrics through the CLI
`server metrics` SHALL ler o PostgreSQL e imprimir agregados de uso para o autor, com subcomandos `active`, `completion` e `quiz`, e a flag `--json` para emitir JSON em vez de texto. Os subcomandos MUST NOT exigir rede nem sessão, e MUST NOT escrever no banco.

#### Scenario: Unknown subcommand
- **WHEN** `server metrics` é chamado sem subcomando ou com um desconhecido
- **THEN** o uso é impresso e o código de saída é 2

#### Scenario: Empty database
- **GIVEN** nenhuma conclusão nem tentativa de quiz
- **WHEN** qualquer subcomando roda
- **THEN** ele informa que não há dados e sai com código 0

### Requirement: Active learners per day
`server metrics active` SHALL contar, por dia (UTC), os aprendizes distintos com ao menos uma conclusão de lição ou tentativa de quiz naquele dia, na janela de `--days` (padrão 30), do dia mais recente para o mais antigo.

#### Scenario: Two events, one learner
- **GIVEN** um aprendiz que conclui uma lição e envia um quiz no mesmo dia
- **WHEN** `active` roda
- **THEN** o dia conta esse aprendiz uma vez

#### Scenario: Window
- **GIVEN** atividade há 40 dias
- **WHEN** `active` roda com o padrão de 30 dias
- **THEN** esse dia não aparece

### Requirement: Completion per trail
`server metrics completion` SHALL listar, por trilha, quantos aprendizes concluíram ao menos uma lição, quantos concluíram todas, a taxa entre os dois, e a contagem de conclusões por lição. A ligação lição-trilha SHALL vir do pacote de conteúdo carregado.

#### Scenario: Completed a trail
- **GIVEN** 20 aprendizes com ao menos uma lição da trilha e 5 com todas
- **WHEN** `completion` roda
- **THEN** a trilha mostra 20 iniciaram, 5 concluíram e taxa de 25%

#### Scenario: Small trail is masked
- **GIVEN** 4 aprendizes com ao menos uma lição da trilha e 1 com todas
- **WHEN** `completion` roda
- **THEN** iniciaram e concluíram aparecem como `<5` e a taxa não é exibida

#### Scenario: Orphan lesson id
- **GIVEN** uma conclusão de lição que não existe mais no pacote
- **WHEN** `completion` roda
- **THEN** ela é ignorada nos totais por trilha e o comando não falha

### Requirement: Quiz error rate
`server metrics quiz` SHALL listar, por questão, o total de respostas e a fração errada, ordenado do maior para o menor erro, usando `quiz_attempt_answer`, com `--limit` (padrão 20).

#### Scenario: Hardest question first
- **GIVEN** uma questão errada em 3 de 4 respostas e outra em 1 de 4
- **WHEN** `quiz` roda
- **THEN** a primeira aparece antes da segunda

### Requirement: Metrics never identify people
Nenhuma saída de `server metrics` SHALL conter id, e-mail ou qualquer dado de uma conta. Qualquer contagem menor que 5 SHALL ser exibida como `<5`, em texto e em JSON.

#### Scenario: Small group is hidden
- **GIVEN** uma questão com 3 respostas
- **WHEN** `quiz` roda
- **THEN** o total aparece como `<5` e a fração errada não é exibida

#### Scenario: No account data
- **WHEN** qualquer subcomando roda com `--json`
- **THEN** a saída não contém campos de aprendiz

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

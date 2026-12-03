# admin-reports Specification

## Purpose
Permitir que o admin leia e triague os reportes de erro de conteúdo enviados pelos leitores, pela API e pela área administrativa, com auditoria de cada mudança de estado.

## Requirements

### Requirement: Admin lists content reports
`GET /api/v1/admin/reports` SHALL listar os reportes de erro, do mais recente para o mais antigo, paginados, com filtro por estado (`open`, `resolved`, `dismissed`) e por tipo de conteúdo. Cada item SHALL trazer data, alvo (tipo e id), tipo do problema, texto, estado, nota e, quando existirem, e-mail de retorno e conta. Somente admins SHALL acessar a rota.

#### Scenario: Default list shows open reports first
- **GIVEN** reportes abertos e resolvidos
- **WHEN** o admin lista sem filtro de estado
- **THEN** a resposta traz todos, mais recentes primeiro, cada um com seu estado

#### Scenario: Filter by state and content type
- **GIVEN** reportes de lição e de glossário em estados diferentes
- **WHEN** o admin filtra por estado `open` e tipo `lesson`
- **THEN** só os reportes abertos de lição voltam

#### Scenario: Learner and visitor are refused
- **WHEN** um aprendiz ou um visitante chama a rota
- **THEN** a resposta é 403 `forbidden` ou 401 `auth_required`, respectivamente

#### Scenario: Token is refused
- **WHEN** um token de agente chama a rota
- **THEN** a resposta é 403

### Requirement: Admin changes a report's state
`POST /api/v1/admin/reports/{id}/state` SHALL mudar o estado de um reporte para `open`, `resolved` ou `dismissed`, com nota opcional de até 1000 caracteres. A mudança e o registro de auditoria SHALL ser gravados na mesma transação, com a conta autora e o canal `session`.

#### Scenario: Resolve with a note
- **GIVEN** um reporte aberto
- **WHEN** o admin o marca como `resolved` com uma nota
- **THEN** o reporte passa a `resolved` com a nota
- **AND** existe exatamente um novo registro de auditoria da ação

#### Scenario: Reopen
- **GIVEN** um reporte descartado
- **WHEN** o admin o muda para `open`
- **THEN** o estado volta a `open` e a auditoria registra a mudança

#### Scenario: Unknown state or report
- **WHEN** o estado não está na lista ou o reporte não existe
- **THEN** a resposta é 400 para o estado e 404 para o reporte, e nada muda

#### Scenario: Note too long
- **WHEN** a nota passa de 1000 caracteres
- **THEN** a resposta é 400 e nada muda

### Requirement: Reports screen in the admin panel
O painel SHALL ter uma tela "Reportes" com a lista, os filtros por estado e tipo, a ação de mudar o estado com nota opcional e, em cada reporte, um link para o item reportado: a página pública do item ou, se ele existir no CMS, o editor.

#### Scenario: Admin triages from the screen
- **GIVEN** um reporte aberto
- **WHEN** o admin o marca como resolvido pela tela
- **THEN** a lista reflete o novo estado sem recarregar a página

#### Scenario: Link to the item
- **WHEN** o admin abre o link de um reporte de lição
- **THEN** ele chega ao item reportado

#### Scenario: Failure is reported
- **WHEN** a mudança de estado falha
- **THEN** a tela mostra o erro e mantém o estado anterior

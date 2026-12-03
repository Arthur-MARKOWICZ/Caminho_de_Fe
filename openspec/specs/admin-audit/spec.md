# admin-audit Specification

## Purpose
Garantir que toda ação administrativa deixe um registro verificável de quem fez o quê, quando e por qual canal, e que esse registro possa ser consultado pelo admin.

## Requirements

### Requirement: Every admin action is audited
Toda ação administrativa que altera estado SHALL gravar exatamente um registro com a conta autora, o canal (`session` para a sessão humana ou `token <id>` para um token de agente), a ação, o tipo e o id do alvo, um resumo e a data. O registro SHALL ser gravado na mesma transação da ação.

#### Scenario: One record per action
- **WHEN** um admin promove uma conta
- **THEN** existe exatamente um novo registro de auditoria com canal `session`

#### Scenario: Action and record are atomic
- **GIVEN** uma ação administrativa cuja gravação falha no meio
- **WHEN** a transação é desfeita
- **THEN** nem a ação nem o registro persistem

#### Scenario: Token write names the token
- **WHEN** um token de agente cria um rascunho
- **THEN** o registro de auditoria tem a conta dona do token como autora e o canal `token <id>`

### Requirement: Admin reads the audit log
`GET /api/v1/admin/audit` SHALL listar os registros, mais recentes primeiro, paginados, com filtro por ação e por conta. Somente admins SHALL acessar a rota, e os registros MUST NOT poder ser editados nem apagados pela API.

#### Scenario: Filter by action
- **GIVEN** registros de ações diferentes
- **WHEN** o admin filtra por uma ação
- **THEN** só os registros dessa ação voltam

#### Scenario: Log is read-only
- **WHEN** qualquer método de escrita é chamado na rota de auditoria
- **THEN** a resposta é 405 ou 404 e nada muda

### Requirement: Audit retention is documented
O período de retenção do registro de auditoria SHALL estar documentado junto à política de privacidade.

#### Scenario: Retention is stated
- **WHEN** a política de privacidade é lida
- **THEN** ela informa por quanto tempo a auditoria é mantida

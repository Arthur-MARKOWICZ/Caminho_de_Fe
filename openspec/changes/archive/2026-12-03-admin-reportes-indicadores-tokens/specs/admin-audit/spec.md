## MODIFIED Requirements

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

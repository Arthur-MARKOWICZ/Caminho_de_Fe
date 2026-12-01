# admin-accounts Specification

## Purpose
Permitir que o admin consulte e administre contas de aprendizes e de outros admins pela tela, com proteções contra perder o acesso administrativo e sem expor dados de progresso.

## Requirements

### Requirement: Admin lists and searches accounts
`GET /api/v1/admin/accounts` SHALL devolver contas paginadas com e-mail, papel, data de cadastro e último acesso, com busca por e-mail. A resposta MUST NOT conter dados de progresso, favoritos nem XP.

#### Scenario: Search by email
- **GIVEN** várias contas
- **WHEN** o admin busca por parte de um e-mail
- **THEN** só as contas correspondentes voltam, paginadas

#### Scenario: No learning data
- **WHEN** a listagem é lida
- **THEN** nenhum campo de progresso, favorito ou XP está presente

### Requirement: Admin changes an account's role
O admin SHALL poder promover um aprendiz a admin e rebaixar um admin a aprendiz. O último admin MUST NOT ser rebaixado, e ninguém pode rebaixar a si mesmo pela tela.

#### Scenario: Promote
- **WHEN** o admin promove um aprendiz
- **THEN** a conta passa a admin e a mudança vale na requisição seguinte

#### Scenario: Last admin refused
- **GIVEN** exatamente um admin
- **WHEN** alguém tenta rebaixá-lo pela API
- **THEN** a resposta é um erro e a conta continua admin

#### Scenario: Self demotion refused
- **GIVEN** dois admins
- **WHEN** um deles tenta rebaixar a si mesmo pela API
- **THEN** a resposta é um erro e o papel não muda

### Requirement: Admin revokes an account's sessions
O admin SHALL poder revogar todas as sessões de uma conta; a conta precisa entrar de novo.

#### Scenario: Revoke all
- **GIVEN** uma conta com duas sessões ativas
- **WHEN** o admin revoga as sessões da conta
- **THEN** as duas sessões deixam de ser válidas

### Requirement: Admin deletes an account
O admin SHALL poder excluir uma conta com todos os seus dados, pela mesma regra de exclusão da própria conta. A exclusão do último admin e a auto-exclusão pela tela MUST ser recusadas.

#### Scenario: Delete removes data
- **WHEN** o admin exclui uma conta de aprendiz
- **THEN** a conta, o progresso, os favoritos e as sessões dela deixam de existir

#### Scenario: Self deletion refused
- **WHEN** um admin tenta excluir a si mesmo pela API
- **THEN** a resposta é um erro e a conta permanece

#### Scenario: Last admin deletion refused
- **GIVEN** exatamente um admin
- **WHEN** a exclusão dele é pedida por outra via administrativa
- **THEN** a resposta é um erro e a conta permanece

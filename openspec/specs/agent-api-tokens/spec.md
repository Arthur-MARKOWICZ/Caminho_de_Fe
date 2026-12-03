# agent-api-tokens Specification

## Purpose
Dar a agentes de IA uma credencial própria, revogável e de escopo mínimo (só rascunhos), emitida e gerenciada por admins, sem nunca permitir publicar.

## Requirements

### Requirement: Admin creates agent tokens
Um admin com sessão SHALL poder criar tokens de API, informando um nome (ex.: "Claude no notebook") e uma validade em dias (padrão 90, máximo 365). O token SHALL ter o prefixo `cdf_` e entropia de ao menos 256 bits, SHALL ser devolvido uma única vez, na resposta da criação, e o banco SHALL guardar só o hash SHA-256, o prefixo de exibição de 8 caracteres (`cdf_` + 4, usado pela lista), nome, dono, escopo, criação, validade, último uso e revogação. Token MUST NOT criar tokens.

#### Scenario: Token is shown once
- **WHEN** o admin cria um token
- **THEN** a resposta traz o token em texto puro
- **AND** nenhuma listagem posterior o devolve de novo

#### Scenario: Database never holds the plain token
- **WHEN** um token é criado
- **THEN** nenhuma coluna do banco contém o token em texto puro

#### Scenario: Invalid creation
- **WHEN** o nome é vazio, passa de 80 caracteres, ou a validade é maior que 365 dias ou não positiva
- **THEN** a resposta é 400 e nada é criado

#### Scenario: Token cannot create tokens
- **WHEN** um token de agente chama a criação de tokens
- **THEN** a resposta é 403

### Requirement: Admin lists, renames and revokes tokens
O admin SHALL listar os próprios tokens (nome, prefixo visível, criação, validade, último uso, estado), renomeá-los e revogá-los. A revogação SHALL valer na requisição seguinte. Um admin MUST NOT ver nem alterar tokens de outro admin.

#### Scenario: Revoked token stops at once
- **GIVEN** um token válido que acabou de funcionar
- **WHEN** o admin o revoga
- **THEN** a próxima requisição com ele responde 401

#### Scenario: Another admin's token is invisible
- **WHEN** um admin lista ou tenta revogar o token de outro admin
- **THEN** o token não aparece na lista e a revogação responde 404

#### Scenario: Create, rename and revoke are audited
- **WHEN** o admin cria, renomeia ou revoga um token
- **THEN** cada ação gera um registro de auditoria com canal `session`

### Requirement: Bearer authentication of agent tokens
O pacote `auth` SHALL autenticar `Authorization: Bearer cdf_...`, comparando o hash, e entregar ao handler a mesma conta (`LearnerID`) do dono mais o canal `token <id>` no `context`. Tokens vencidos, revogados ou desconhecidos SHALL responder 401 `auth_required`. O último uso SHALL ser atualizado ao autenticar. O papel do dono SHALL ser lido a cada requisição: se o dono deixar de ser admin ou for excluído, o token MUST parar de funcionar na hora.

#### Scenario: Valid token authenticates as the owner
- **WHEN** uma escrita de rascunho chega com um token válido
- **THEN** o autor registrado é o dono e o canal é `token <id>`

#### Scenario: Expired token
- **GIVEN** um token vencido
- **WHEN** ele é usado
- **THEN** a resposta é 401

#### Scenario: Owner demoted
- **GIVEN** um token válido de um admin
- **WHEN** o admin é rebaixado e o token é usado
- **THEN** a resposta é 401

#### Scenario: Owner deleted
- **WHEN** a conta dona é excluída
- **THEN** seus tokens deixam de existir e qualquer uso responde 401

#### Scenario: Session tokens keep working
- **WHEN** um token de sessão (sem prefixo `cdf_`) é enviado por Bearer ou cookie
- **THEN** ele é autenticado como antes

#### Scenario: Last use is recorded
- **WHEN** um token autentica com sucesso
- **THEN** o último uso do token é atualizado

### Requirement: Token scope is limited to drafts
O escopo único do token SHALL permitir, em `/api/v1/admin/content/*`, ler (listar, item, histórico, comparação, versão) e escrever rascunhos: criar item, editar rascunho e enviar para revisão. Todo o resto SHALL responder 403 para token: publicar, despublicar, devolver ao rascunho, restaurar versão, contas, reportes, indicadores, auditoria e tokens. O escopo MUST ser aplicado por uma lista de rotas permitidas, de modo que uma rota admin nova nasça negada para token.

#### Scenario: Token creates, edits and submits a draft
- **WHEN** um token cria um item, edita o rascunho e o envia para revisão
- **THEN** as três chamadas têm sucesso e o item fica `in_review`

#### Scenario: Token cannot publish
- **WHEN** um token chama publicar ou despublicar
- **THEN** a resposta é 403 e nada muda

#### Scenario: Token outside content
- **WHEN** um token chama qualquer rota admin fora de conteúdo
- **THEN** a resposta é 403

#### Scenario: New admin route is denied
- **WHEN** uma rota nova é registrada sob `/api/v1/admin` sem entrar na lista do escopo
- **THEN** um token recebe 403 nela

#### Scenario: Token writes are audited
- **WHEN** um token faz qualquer escrita de conteúdo
- **THEN** existe um registro de auditoria com o canal `token <id>`

### Requirement: Token management screen and agent guide
O painel SHALL ter uma tela "Tokens" para criar (exibindo o token uma vez, com aviso de que não será mostrado de novo), listar, renomear e revogar. O repositório SHALL ter um guia curto para agentes: como configurar o token, onde está o OpenAPI e o que o escopo permite.

#### Scenario: Token shown once in the screen
- **WHEN** o admin cria um token pela tela
- **THEN** o token aparece com o aviso e pode ser copiado
- **AND** depois de fechar o aviso ele não pode ser visto de novo

#### Scenario: Revoke from the screen
- **WHEN** o admin revoga um token pela tela
- **THEN** a lista o mostra como revogado

#### Scenario: Guide exists
- **WHEN** um agente procura como usar a API
- **THEN** o guia aponta o cabeçalho, o OpenAPI e os limites do escopo

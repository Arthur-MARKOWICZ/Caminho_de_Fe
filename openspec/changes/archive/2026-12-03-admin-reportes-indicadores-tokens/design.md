# Design

## Context

Motivação e requisitos: ver `proposal.md` e `specs/`. Estado atual relevante:

- O grupo `/api/v1/admin` é montado por `mountAdmin` com `a.RequireAdmin` e `withActor`. `withActor` fixa o canal `audit.ChannelSession`; `handler_admin_content.go` já recusa publicar/despublicar quando o canal não é `session`.
- `auth.Token` já lê `Authorization: Bearer` ou o cookie e entrega ao `Identify`, que só conhece sessões (`SessionManager.Authenticate`). Tokens de sessão são opacos, em base64, guardados como SHA-256.
- A consulta de métricas e a máscara `<5` vivem em `backend/cmd/server/metrics.go` (pacote `main`), sobre as queries sqlc de `metrics.sql`. Reportes: `reports.sql` e `cmd/server/reports.go`; a CLI não passa pela API.
- A última migração é `00006_content_reports.sql`.

## Goals / Non-Goals

**Goals:**
- Uma única consulta de métricas e um único ponto de decisão de escopo, sem cópias.
- Um token nunca ganha, por esquecimento, poder que não foi listado.

**Non-Goals:**
- Servidor MCP, escopos além do único, rotação automática de tokens, limite de taxa por token.

## Decisions

**1. Pacote `internal/metrics` com a consulta e a máscara, usado pela CLI e pela API.** Move-se de `cmd/server/metrics.go` o que não é de entrada/saída (`count`, `buildTrails`, `buildQuestions`, `shown`, o cálculo de atividade) para um pacote que devolve structs com `MarshalJSON` mascarado. A CLI só formata; os handlers só serializam. Alternativa: a API chamar a CLI ou duplicar a lógica. Descartada: duas máscaras divergiriam, e a privacidade é o requisito central da 02d. O teste "API coincide com a CLI" passa a ser teste do pacote.

**2. Estado do reporte em colunas de `content_report` (`state`, `note`, `state_changed_at`, `state_changed_by`).** `state` com `CHECK` nos três valores e padrão `open`; a migração preenche os existentes como `open`. A mudança roda em transação junto com `audit.Record`, no mesmo padrão das contas. Alternativa: tabela de eventos de triagem. Descartada: a auditoria já guarda o histórico (quem, quando, nota no resumo), e o estado atual é o que a tela precisa. A CLI de reportes é removida inteira (`reports.go`, o texto de `usage` e o desvio em `main.go`).

**3. Token de agente em tabela `agent_token`, separada de `session`.** Colunas: `id` (uuid), `owner_id` (FK para `learner` com `ON DELETE CASCADE`), `name`, `token_hash` (único), `scope` (`content_draft`), `created_at`, `expires_at`, `last_used_at`, `revoked_at`. Sessões têm ciclo de vida diferente (renovação, revogação em massa, cookie) e misturar as duas obrigaria `session` a ter nulos e ramos. `ON DELETE CASCADE` cumpre "dono excluído, token some" sem código. O token é `cdf_` + 32 bytes aleatórios em base64url; o prefixo faz o roteamento sem consulta e ajuda scanners de segredos.

**4. Autenticação: `Identify` bifurca pelo prefixo.** Se o Bearer começa com `cdf_`, chama um `TokenAuthenticator` (interface em `auth`, como `SessionManager`) que devolve dono, id do token e escopo; senão segue o caminho de sessão. Cookie nunca é aceito para token (token só por cabeçalho), o que fecha o caminho de CSRF por navegador. O `context` ganha `auth.WithCredential(ctx, Credential{Kind, TokenID, Scope})`; `LearnerFrom` continua devolvendo o dono, então os handlers existentes não mudam. `last_used_at` é atualizado no mesmo `UPDATE ... WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now() RETURNING owner_id, id, scope`, uma ida ao banco, atualizada no máximo uma vez por minuto para não escrever a cada chamada. Alternativa: JWT assinado. Descartada: não revoga na hora e o contrato exige revogação imediata.

**5. O papel do dono é lido a cada requisição, sem mudar `RequireAdmin`.** `RequireAdmin` já consulta o papel no banco por pedido; como o token entrega o `LearnerID` do dono, um dono rebaixado recebe 403 pelo mesmo caminho. A spec pede 401 para dono rebaixado, então a autenticação por token faz a checagem de papel ela mesma e responde 401 se o dono não for admin ou não existir. O custo é uma leitura a mais por requisição de token, aceitável nesse volume.

**6. Escopo por lista de permissão, aplicado num middleware do grupo admin.** Um `withScope` roda depois de `RequireAdmin`: para credencial de sessão não faz nada; para token, só deixa passar pares método + padrão de rota de uma tabela única em `httpapi` (leituras de `/admin/content/*`, mais criar item, editar rascunho e `submit`), e responde 403 `forbidden` ao resto. O padrão é o de rota do chi (`RoutePattern`), não o caminho cru, para que `{id}` não seja contornável. Uma rota admin nova nasce negada para token. Um teste percorre `chi.Walk` do roteador e falha se uma rota admin fora da lista deixar um token passar. Alternativa: marcar rota a rota com um middleware `RequireSession`. Descartada: esquecer uma rota abriria a brecha, que é o risco que a lista de permissão elimina.

**7. Canal de auditoria.** `withActor` passa a ler a credencial: sessão grava `session`; token grava `token <id>`. `audit.Channel` ganha a construção `ChannelToken(id)`. O requisito de publicar já compara com `ChannelSession`, então token cai no 403 também por essa defesa em profundidade, além do escopo.

**8. Rotas novas e telas.** `/admin/reports` (GET), `/admin/reports/{id}/state` (POST), `/admin/metrics/{active,completion,quiz}` (GET), `/admin/tokens` (GET, POST) e `/admin/tokens/{id}` (PATCH renomear, DELETE revogar, que marca `revoked_at`). A criação de token e o gerenciamento exigem sessão: ficam fora da lista de escopo, então token recebe 403 ali sem código extra. Telas no chunk `web/src/admin/`, seguindo as telas de contas, em `/admin/reportes`, `/admin/indicadores` e `/admin/tokens`. O token recém-criado vive só em estado de componente, nunca em `localStorage` nem na URL.

**9. Contrato primeiro.** Todas as rotas entram em `openapi/openapi.yaml`, com tipos regenerados (oapi-codegen e sqlc), conforme o fluxo do projeto. O OpenAPI declara o esquema `bearerAuth` para tokens, e o guia de agentes aponta para ele.

## Risks / Trade-offs

- [Token vazado dá poder de escrita de rascunho] → Escopo mínimo sem publicar, validade padrão de 90 dias, revogação imediata, hash no banco, prefixo para detecção, auditoria por token.
- [Lista de escopo fica desatualizada e bloqueia uso legítimo] → Falha fechada é intencional; o teste de `chi.Walk` e a spec descrevem a lista, e adicionar uma rota é uma linha.
- [Pacote de métricas vaza dado individual por regressão] → Os testes de máscara e de "sem campo de conta" passam a rodar no pacote e na API.
- [Remover a CLI de reportes tira um caminho que funciona sem o servidor HTTP] → Aceito por decisão da issue; a leitura direta do banco continua possível por SQL.
- [`last_used_at` limitado a uma escrita por minuto engana quem olha o horário exato] → Documentado na tela como "último uso (aproximado)".

## Migration Plan

1. Migração `00007`: colunas de estado em `content_report` (padrão `open`) e tabela `agent_token`. Ambas aditivas, sem lock longo.
2. Deploy do backend; só depois o front (rotas novas são aditivas, a SPA antiga as ignora).
3. Rollback: reverter o deploy; a migração `down` remove a tabela e as colunas. Tokens criados se perdem, o que é aceitável.

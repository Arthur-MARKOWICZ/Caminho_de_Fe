# Tasks

## 1. Contrato e migração

- [x] 1.1 Migração `00007` com `state`/`note`/`state_changed_at`/`state_changed_by` em `content_report` (padrão `open`, `CHECK` nos três estados) e a tabela `agent_token` (FK `ON DELETE CASCADE` para `learner`); verificar que `goose up` e `down` rodam num banco limpo e que reportes antigos viram `open`
- [x] 1.2 Queries sqlc para listar/filtrar reportes, mudar estado, e para criar/listar/renomear/revogar/autenticar token; verificar que `sqlc generate` não deixa diferença
- [x] 1.3 Rotas de reportes, métricas e tokens, mais o esquema `bearerAuth`, em `openapi/openapi.yaml`; verificar que o oapi-codegen e a geração de tipos do front rodam sem diferença pendente

## 2. Reportes no admin (02c)

- [x] 2.1 Handlers `GET /admin/reports` (filtros, paginação) e `POST /admin/reports/{id}/state` com auditoria na mesma transação; verificar testes: filtro por estado e tipo, 400 para estado e nota inválidos, 404 para reporte inexistente, um registro de auditoria por mudança, 401/403 para visitante, aprendiz e token
- [x] 2.2 Remover `cmd/server/reports.go`, o desvio em `main.go` e as linhas de `usage`; verificar que `go build ./...` e os testes da CLI passam e que `server reports` cai no uso
- [x] 2.3 Tela "Reportes" em `/admin/reportes` (lista, filtros, mudar estado com nota, link para o item, erro mantendo o estado anterior); verificar com teste de componente e no navegador com um reporte real

## 3. Indicadores no admin (02d)

- [x] 3.1 Extrair de `cmd/server/metrics.go` o pacote `internal/metrics` (consulta, `count` mascarado, agregações) e deixar a CLI só com formatação; verificar que os testes atuais de `metrics_test.go` passam sem mudança de saída
- [x] 3.2 Handlers `GET /admin/metrics/{active,completion,quiz}` com `days`/`limit` validados; verificar testes: igualdade com a CLI para os mesmos dados, máscara `<5`, ausência de campos de conta, 400 para parâmetro inválido, 401/403 para visitante, aprendiz e token
- [x] 3.3 Tela "Indicadores" em `/admin/indicadores` com estado vazio; verificar com teste de componente e no navegador

## 4. Tokens de agente (02g)

- [x] 4.1 Geração do token (`cdf_` + 32 bytes), hash SHA-256 e `TokenAuthenticator` no pacote `auth` (validade, revogação, dono admin lido por requisição, `last_used_at` no máximo uma vez por minuto); verificar testes: válido, vencido, revogado, dono rebaixado, dono excluído, o banco nunca guarda o texto puro
- [x] 4.2 `Identify` bifurca pelo prefixo `cdf_`, só por cabeçalho (nunca cookie), com `Credential` no `context`; verificar que os testes de sessão por cookie e por Bearer continuam passando e que `cdf_` no cookie não autentica
- [x] 4.3 `ChannelToken(id)` em `audit` e `withActor` lendo a credencial; verificar que uma escrita por token grava o canal `token <id>` e uma por sessão grava `session`
- [x] 4.4 Middleware `withScope` com a lista de permissão (leituras de conteúdo, criar item, editar rascunho, `submit`) no grupo admin; verificar testes: token cria, edita e envia; recebe 403 em publicar, despublicar, devolver, restaurar, contas, reportes, indicadores, auditoria e tokens; e o teste com `chi.Walk` que falha se uma rota admin fora da lista deixar um token passar
- [x] 4.5 Handlers `GET/POST /admin/tokens` e `PATCH/DELETE /admin/tokens/{id}` só para sessão, escopados ao dono, com auditoria; verificar testes: token mostrado só na criação, validade padrão 90 e máxima 365, nome inválido dá 400, token de outro admin dá 404, revogação vale na requisição seguinte
- [x] 4.6 Tela "Tokens" em `/admin/tokens` (criar com aviso de uma vez só, listar com último uso aproximado, renomear, revogar); verificar com teste de componente que o token não é relido depois de fechar o aviso, e no navegador
- [x] 4.7 Guia curto para agentes em `docs/` (cabeçalho, onde está o OpenAPI, limites do escopo) e menção na política de privacidade se couber; verificar que o guia cita só rotas e limites que existem no OpenAPI

## 5. Integração

- [x] 5.1 Rodar a suíte completa do backend e do front, e o lint; verificar que tudo passa e que `openspec validate admin-reportes-indicadores-tokens --strict` continua válido
- [x] 5.2 Passar pelo fluxo ponta a ponta no navegador: criar token, usá-lo por `curl` para criar e enviar um rascunho, ver 403 ao publicar, revogar e ver 401; verificar a auditoria com canal `token <id>`

## Workflow follow-up

- Fechar as issues #15, #16, #17 (já entregue), #19 e o pai #12 no GitHub depois do merge.
- Arquivar a change depois da revisão.

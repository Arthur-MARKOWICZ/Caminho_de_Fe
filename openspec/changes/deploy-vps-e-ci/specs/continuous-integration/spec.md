# Spec Delta

## Purpose

Garante que cada mudança no repositório remoto passe por verificações automáticas de testes, lint, build, artefatos gerados, imagem e pacote de conteúdo antes de ser considerada pronta para integração.

## ADDED Requirements

### Requirement: CI runs on every relevant push and pull request
O repositório SHALL executar um pipeline de integração contínua em cada push e em cada pull request que altere o código relevante, e o pipeline SHALL falhar se qualquer etapa obrigatória falhar.

#### Scenario: Pull request with failing tests blocks merge signal
- **WHEN** um pull request dispara o pipeline e os testes do backend ou da SPA falham
- **THEN** o pipeline conclui como falha e a verificação de CI do PR não fica verde

#### Scenario: Push to the default branch runs the same checks
- **WHEN** um push chega à branch padrão do repositório
- **THEN** o mesmo conjunto de verificações obrigatórias do CI é executado

### Requirement: Backend and frontend quality gates
O CI SHALL executar `go vet` e os testes Go do backend contra um PostgreSQL real, e SHALL executar lint, testes e build da SPA.

#### Scenario: Backend tests need a database
- **WHEN** o job de testes Go roda
- **THEN** ele usa um PostgreSQL disponível no ambiente de CI e falha se os testes que dependem do banco não passarem

#### Scenario: SPA lint test and build
- **WHEN** o job da SPA roda
- **THEN** lint, suite de testes e build de produção concluem com sucesso

### Requirement: Generated artifacts stay in sync
O CI SHALL falhar se regenerar os tipos da API a partir do OpenAPI ou o código sqlc a partir das queries/migrations produzir diff em relação aos arquivos versionados.

#### Scenario: Stale OpenAPI TypeScript types fail CI
- **WHEN** `openapi.yaml` mudou e `schema.d.ts` versionado não foi regenerado
- **THEN** o CI falha indicando divergência nos artefatos gerados

#### Scenario: Stale sqlc output fails CI
- **WHEN** queries ou migrations mudaram e o código sqlc versionado não foi regenerado
- **THEN** o CI falha indicando divergência nos artefatos gerados

### Requirement: Docker image builds in CI
O CI SHALL construir a imagem Docker de produção do monólito (sem exigir publicação em registry como condição de sucesso).

#### Scenario: Dockerfile builds successfully
- **WHEN** o job de imagem roda
- **THEN** o build multi-stage da imagem conclui sem erro

### Requirement: Content package is validated in CI
O CI SHALL validar o pacote em `content/` de forma que um pacote inconsistente faça o pipeline falhar (seed/runtime ou equivalente).

#### Scenario: Inconsistent content package fails CI
- **WHEN** o pacote de conteúdo está inconsistente
- **THEN** a etapa de validação de conteúdo falha e o pipeline não fica verde

### Requirement: Dependency update automation is enabled
O repositório SHALL ter automação de atualização de dependências para ecossistemas Go, npm e imagens base usadas no projeto.

#### Scenario: Dependency update PRs can be opened
- **WHEN** há atualizações disponíveis nos ecossistemas cobertos
- **THEN** a automação consegue abrir propostas de atualização no repositório remoto

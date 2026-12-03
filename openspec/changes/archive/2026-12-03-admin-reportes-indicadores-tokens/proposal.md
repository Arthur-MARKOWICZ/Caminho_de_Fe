# Proposal

## Why

Com a área admin, as contas e o CMS prontos (change `admin-e-cms`), sobram três lacunas da issue 02: o admin ainda lê reportes de erro só por CLI, os indicadores de uso só saem por CLI, e agentes de IA não têm credencial própria para escrever rascunhos. Os bloqueios caíram: os reportes (issue 12) e as métricas (issue 15) já foram entregues.

## What Changes

Cobre as subissues 02c, 02d e 02g de `.scratch/producao-web-inicial/issues/` numa única change:

- **Reportes no admin (02c):** `GET /api/v1/admin/reports` com filtro por estado e tipo de conteúdo, mudança de estado (aberto, resolvido, descartado) com nota opcional, link para o item, tela no painel. Cada mudança gera auditoria. **BREAKING (interno):** o comando de CLI de listar/exportar reportes é removido; a tela o substitui. Os reportes ganham estado e nota por migração.
- **Indicadores no admin (02d):** `GET /api/v1/admin/metrics/*` e painel com os mesmos três agregados do `server metrics` (ativos por dia, conclusão por trilha, erro por questão), com a mesma máscara `<5`. A consulta passa a ser compartilhada entre CLI e API; a CLI continua existindo.
- **Tokens de agente (02g):** tabela de tokens por admin (hash SHA-256, escopo, validade, último uso, revogação), autenticação por `Authorization: Bearer` no pacote `auth` com o canal `token <id>`, escopo único de rascunho e envio para revisão em `/api/v1/admin/content/*`, tela para criar, listar, renomear e revogar, e guia curto para agentes.

Decisões desta proposta:

- Validade padrão do token: 90 dias, máximo 365, escolhida na criação.
- Token lê todo o conteúdo admin (listas, item, histórico, comparação) e escreve só rascunho: criar, editar e enviar para revisão. Devolver, restaurar versão, publicar e despublicar ficam fora do escopo e dão 403.
- O token é distinguível da sessão por um prefixo fixo (`cdf_`), porque `Authorization: Bearer` já aceita o token de sessão hoje.

Fora desta change: servidor MCP, upload de mídia, papel `editor`, escopos além do único.

## Capabilities

### New Capabilities

- `admin-reports`: leitura e triagem dos reportes de erro de conteúdo pelo admin (API e tela).
- `agent-api-tokens`: ciclo de vida dos tokens de agente (criação, hash, escopo, validade, revogação, último uso), autenticação por Bearer, limites do escopo e telas.

### Modified Capabilities

- `content-reports`: remove o requisito do comando de CLI para o autor; os reportes passam a ter estado e nota.
- `usage-metrics`: acrescenta a leitura dos agregados pela API admin e pelo painel, com as mesmas regras de privacidade.
- `admin-audit`: o canal de auditoria passa a admitir `token <id>`, além de `session`.

## Impact

- **Backend:** migrações goose (estado e nota em `content_report`; tabela `agent_token`); queries sqlc; pacote `auth` (autenticação por token, canal no `context`); handlers `httpapi` para reportes, métricas e tokens; refatoração da consulta de `cmd/server/metrics.go` para um pacote reutilizável; remoção do subcomando de reportes da CLI; OpenAPI em `openapi/` com tipos regenerados.
- **Frontend:** novas páginas em `web/src/admin/*` (reportes, indicadores, tokens), no chunk admin; tipos regenerados.
- **Segurança:** o token nunca é gravado em texto puro nem logado; o papel do dono é relido a cada requisição.
- **Documentação:** guia de uso para agentes; retenção e conteúdo de tokens citados na política de privacidade se aplicável.

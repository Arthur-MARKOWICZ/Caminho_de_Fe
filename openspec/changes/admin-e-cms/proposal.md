# Proposal

## Why

Hoje o conteúdo educacional só muda editando arquivos em `content/` e fazendo deploy, e as contas só se administram pela CLI. Com o conteúdo já no PostgreSQL (issue 02e) e o papel `admin` pronto (issue 01a), falta a camada que deixa admins escreverem e publicarem conteúdo com revisão, sem tocar em arquivos nem em deploy.

## What Changes

Cobre as subissues 02a, 02b, 02f e 02h de `.scratch/producao-web-inicial/issues/` numa única change, em ordem de entrega:

- **Área administrativa (02a):** rotas `/admin/*` na SPA, carregadas sob demanda, com guarda por papel; grupo `/api/v1/admin/*` montado com `RequireAdmin` no grupo inteiro.
- **Contas e auditoria (02b):** listar/buscar contas, promover, rebaixar, revogar sessões e excluir pela tela; tabela `admin_audit` gravada na mesma transação de cada ação administrativa, com tela de leitura.
- **API admin de conteúdo (02f):** única porta de escrita do conteúdo. Rascunho, revisão, publicar, despublicar, histórico, comparação, restauração, controle de concorrência (409) e erros de validação por campo. **BREAKING (interno):** `content_version.origin` e o modelo "um item = uma versão publicada" são ampliados por migração (estados, autor, canal); o conteúdo público continua idêntico.
- **Telas do CMS (02h):** listas por tipo, fila de revisão, editor Markdown com pré-visualização, formulários por tipo, diff, histórico e tela de conflito.

Fora desta change:

- **02g (tokens de agente)** fica em aberto por enquanto: a API de conteúdo já nasce com a regra "publicar exige sessão humana", e os tokens entram numa change própria depois.
- **02c (reportes)** depende da issue 12, ainda não feita.
- **02d (indicadores)** depende da issue 15, ainda `needs-decision`.
- **02e** já foi entregue (change `conteudo-no-postgresql`).
- Upload de mídia, papel `editor` e servidor MCP.

## Capabilities

### New Capabilities

- `admin-area`: shell `/admin` na SPA (guarda, layout, navegação, carregamento sob demanda) e o grupo `/api/v1/admin/*` protegido por `RequireAdmin`.
- `admin-accounts`: listagem/busca de contas e ações de promover, rebaixar, revogar sessões e excluir, com as proteções do último admin e de auto-lockout.
- `admin-audit`: registro de auditoria transacional das ações administrativas (quem, canal, ação, alvo, quando) e sua leitura filtrada.
- `content-authoring`: ciclo de vida editorial do conteúdo (rascunho, em revisão, publicado, despublicado), versões, histórico, restauração, concorrência otimista, validação na publicação e recarga do runtime.
- `admin-cms-ui`: telas de edição, revisão e histórico no painel.

### Modified Capabilities

Nenhuma. Os requisitos de `content-runtime`, `content-package` e `editorial-metadata` continuam valendo; as novas capacidades os usam (validação do boot, critérios editoriais) sem alterá-los. As capacidades `admin-role` e `learner-accounts` ainda estão só como delta na change `contas-de-aprendiz` (não arquivada) e por isso não são modificadas aqui.

## Impact

- **Backend:** novas migrações goose (`admin_audit`, estados/autoria/canal de versões); novo pacote para o fluxo de autoria sobre `contentstore`; handlers em `httpapi`; OpenAPI em `openapi/` com tipos regenerados (oapi-codegen, sqlc).
- **Frontend:** `web/src/pages/admin/*` em chunk próprio; tipos regenerados da API.
- **Dados:** o backup do PostgreSQL (issue 05) passa a proteger o conteúdo e a auditoria; retenção da auditoria entra na política de privacidade (issue 08).
- **Dependências de ordem:** a publicação "de verdade" de conteúdo ainda depende da revisão editorial humana (issue 07); construir o CMS não.

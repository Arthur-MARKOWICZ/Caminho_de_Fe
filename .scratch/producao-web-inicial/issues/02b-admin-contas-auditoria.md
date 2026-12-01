# 02b: Administração de contas e auditoria

**What to build:** O admin lista e busca contas e pode promover, rebaixar, revogar sessões e excluir uma conta pela tela. Toda ação administrativa fica num registro de auditoria que as próximas subissues (conteúdo, tokens) também usam.

**Parent:** 02 — Telas de administração, gestão de conteúdo e CMS

**Blocked by:** 02a — Shell da área administrativa

**Status:** concluída (change OpenSpec `admin-e-cms`)

## Contas
- [x] `GET /api/v1/admin/accounts` com busca por e-mail e paginação: e-mail, papel, data de cadastro, último acesso. Sem dados de progresso (LGPD, issue 08)
- [x] Promover e rebaixar admin, com a mesma regra da CLI: não dá para rebaixar o último admin
- [x] Revogar todas as sessões de uma conta (`SessionManager.RevokeAll`)
- [x] Excluir uma conta e todos os seus dados (mesma regra da exclusão pelo próprio aprendiz, se existir); recusar excluir o último admin
- [x] Um admin não pode rebaixar nem excluir a si mesmo pela tela (evita trancar-se fora); continua possível pela CLI

## Auditoria
- [x] Tabela genérica `admin_audit`: quem (conta), canal (`session` ou id do token de agente, ver 02g), ação, tipo e id do alvo, resumo, data
- [x] Gravar na mesma transação da ação, para não existir ação sem registro
- [x] Tela de leitura da auditoria com filtro por ação e por conta
- [x] Retenção definida e documentada junto com a política de privacidade (issue 08)

## Testes
- [x] Cada ação gera exatamente um registro de auditoria
- [x] Rebaixar/excluir o último admin é recusado; o admin não consegue rebaixar a si mesmo pela API
- [x] A listagem não devolve dados de progresso

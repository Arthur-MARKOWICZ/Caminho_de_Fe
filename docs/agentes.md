# Guia para agentes de IA

Um agente de IA escreve **rascunhos** de conteúdo no Caminhos da Fé com um token de API. Quem publica é sempre uma pessoa, pela área admin.

## Configurar o token

1. Um admin entra em `/admin/tokens`, informa um nome (ex.: "Claude no notebook") e a validade (padrão 90 dias, máximo 365) e cria o token. Ele começa com `cdf_` e aparece **uma única vez**; guarde-o como segredo (variável de ambiente ou cofre), nunca no repositório.
2. O agente envia o token em todo pedido:

```bash
export CDF_TOKEN=cdf_...
curl -H "Authorization: Bearer $CDF_TOKEN" "https://SEU-HOST/api/v1/admin/content/items?state=in_review"
```

Só o cabeçalho `Authorization: Bearer` vale; token em cookie não é aceito. O token pertence ao admin que o criou: se ele deixar de ser admin ou a conta for excluída, o token para de funcionar na hora, e o admin pode revogá-lo em `/admin/tokens` (vale na requisição seguinte). Token vencido, revogado ou desconhecido responde `401 auth_required`.

## Contrato

O contrato completo está em [`openapi/openapi.yaml`](../openapi/openapi.yaml) (esquema `bearerAuth`, rotas `/api/v1/admin/content/*`). Os documentos são os arquivos do pacote de conteúdo (`lessons/a-biblia.md`, `quizzes/a-biblia.yaml`, …), identificados pelo parâmetro `path`.

## O que o escopo permite

Escopo único, `content_draft`:

| Pode | Rota |
|---|---|
| Listar itens | `GET /api/v1/admin/content/items` |
| Ler um item | `GET /api/v1/admin/content/item?path=…` |
| Histórico, versão e comparação | `GET /api/v1/admin/content/item/history`, `…/item/version`, `…/item/compare` |
| Criar item ou editar o rascunho | `PUT /api/v1/admin/content/item?path=…` com `{ "body": "...", "baseVersionId": N }` (omita `baseVersionId` para criar) |
| Enviar para revisão | `POST /api/v1/admin/content/item/submit?path=…` |

Todo o resto responde `403 forbidden` para token: publicar, despublicar, devolver ao rascunho, restaurar versão, contas, reportes, indicadores, auditoria e a criação ou revogação de tokens. Uma rota admin nova nasce negada para token até entrar na lista de permissão.

Cada escrita fica na auditoria (`/admin/auditoria`) com a conta do dono e o canal `token <id>`, e a versão guarda o mesmo canal.

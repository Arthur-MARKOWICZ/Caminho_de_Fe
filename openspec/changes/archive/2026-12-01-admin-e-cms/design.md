# Design

## Context

- O conteúdo mora em `content_item` (chave = caminho do documento no pacote, ex.: `lessons/a-biblia.md`) e `content_version` (texto exato do arquivo, `origin` `seed`/`replace`). O item aponta para a versão publicada (`published_version_id`, nulo = despublicado). O Content Runtime lê via `contentstore.Published` e recarrega a quente com troca atômica de ponteiro, validando antes.
- `auth.RequireAdmin` já existe e lê o papel do banco a cada pedido. O router monta `/api/v1` com `CheckOrigin` e `Identify`.
- Não existe estado de rascunho/revisão, autoria nem canal em `content_version`, nem tabela de auditoria. A 02e deixou isso de propósito para esta change.
- Motivação e escopo em `proposal.md`. Fora desta change: reportes (02c), indicadores (02d), mídia e papel `editor`.

## Goals / Non-Goals

**Goals:**
- Uma única porta de escrita, pensada para tela e, depois, agentes, com o público intocado até a publicação.
- Nenhuma ação administrativa sem registro, e publicação só por sessão humana.
- Entregar em fatias que mantêm o sistema funcionando a cada passo (shell → contas/auditoria → API → telas).

**Non-Goals:**
- Importação contínua de arquivos para o banco (a direção segue banco → arquivo).
- Edição colaborativa em tempo real; só detecção de conflito.
- Aviso de recarga entre várias instâncias (continua um processo só).

## Decisions

**1. O item continua sendo o documento; o rascunho é uma versão.** Em vez de criar um modelo por tipo de conteúdo (tabelas de lição, quiz, ...), mantemos `content_item`/`content_version` e acrescentamos a `content_version` os campos `state` (`draft`, `in_review`, `published`, `superseded`), `author_id`, `channel`, `base_version_id` e `note`. O item só pode ter uma versão em `draft`/`in_review` (índice único parcial). Os formulários da tela montam e leem o mesmo texto/YAML do arquivo.
- *Alternativa:* tabelas relacionais por tipo. Descartada: reescreveria o runtime, que já valida o formato de arquivo, e quebraria a ida e volta do `content export`.
- O estado `unpublished` é do item (`published_version_id` nulo), não da versão.

**2. Concorrência otimista pela versão-base.** Cada `PUT` envia `baseVersionId`; o servidor compara com a versão mais recente do item dentro da transação (`SELECT ... FOR UPDATE` no item) e responde 409 se divergir. Simples e suficiente para poucos admins e agentes.
- *Alternativa:* ETag/`If-Match`. Equivalente; o campo no corpo é mais fácil de documentar no OpenAPI para futuros agentes.

**3. Publicar valida o pacote inteiro numa cópia e só então troca o ponteiro.** O fluxo: montar o `fs.FS` com todas as versões publicadas trocando a do item em questão, rodar a validação do boot e os critérios editoriais, e, se tudo passar, atualizar `published_version_id` e auditar na mesma transação; depois sinalizar o runtime para recarregar. Falha em qualquer ponto mantém o público como estava. A validação do boot é reaproveitada como função, como previsto na 02e.

**4. Transições como máquina de estados explícita em Go**, com uma tabela de transições permitidas e teste de tabela, em vez de validar condições espalhadas pelos handlers. Erros devolvem código estável (`invalid_transition`) e erros de validação trazem `field`, `code` e `message`.

**5. Auditoria como função chamada dentro da transação da ação.** `audit.Record(ctx, tx, entry)` recebe o `Actor` do `context` (conta + canal). Não usamos middleware pós-resposta, porque não garantiria atomicidade. A tela de contas e o fluxo de conteúdo usam a mesma função.

**6. Publicar e despublicar exigem sessão humana, desde já.** O `Actor` no `context` carrega a conta e o `Channel` (hoje só `session`). Um middleware `RequireSession` protege publicar/despublicar, de modo que, quando tokens de agente forem planejados (02g, fora desta change), basta aceitá-los nas rotas de rascunho sem reabrir esta regra.

**7. Código administrativo da SPA em `lazy` por rota**, num chunk separado, sem esperar a issue 11 (que cuida do resto do bundle). A guarda lê o `role` de `GET /auth/me`; a proteção real continua no servidor.

**8. Recarga do runtime por chamada direta no mesmo processo** após a transação de publicação, reaproveitando o mecanismo de recarga da 02e. Falha na recarga não desfaz a publicação (já está no banco e será refletida no próximo boot/`SIGHUP`), mas é registrada em log e devolvida como aviso na resposta.

**9. Ordem de entrega e uma migração por fatia.** `00004_admin_audit`, `00005_content_authoring` (colunas e índices). Cada migração tem `Down` e é aplicada antes do código que a usa.

## Risks / Trade-offs

- [Migrar `content_version` com dados existentes] → as versões atuais viram `published` (a apontada pelo item) ou `superseded`; teste de migração sobre um banco semeado.
- [Publicação pode deixar o runtime desatualizado se a recarga falhar] → aviso na resposta, log e `SIGHUP` documentado; limite declarado de um processo.
- [Auditoria cresce sem limite] → retenção definida na política de privacidade (issue 08); a decisão do prazo fica lá.
- [Pacote grande validado a cada publicação] → o conteúdo atual é pequeno; medir e, se preciso, validar só o que depende do item.
- [A mudança é grande] → entrega em grupos independentes com testes próprios; cada grupo deixa o sistema funcionando.

## Migration Plan

1. Migrações em ordem; nenhuma remove colunas existentes.
2. Deploy do backend antes da SPA (a SPA nova depende das rotas novas).
3. Rollback: reverter o código; as migrações `Down` removem tabelas/colunas novas (a 05 de backup cobre o caso de dados).
4. Depois de entregue, rodar `content export` periodicamente e commitar para backup legível.

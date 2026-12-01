# 02f: API admin de conteúdo e fluxo de publicação

**What to build:** A API `/api/v1/admin/content/*` é a única porta de escrita do conteúdo, usada igualmente pela tela e pelos agentes de IA. Ela cria e edita rascunhos, envia para revisão, devolve, publica, despublica, mostra o histórico e restaura versões.

**Parent:** 02 — Telas de administração, gestão de conteúdo e CMS

**Blocked by:** 02e — Conteúdo no PostgreSQL; 02b — Administração de contas e auditoria (tabela de auditoria)

**Status:** concluída (change OpenSpec `admin-e-cms`)

## Fluxo
```
  rascunho --enviar--> em revisão --publicar--> publicado
     ^                    |                        |
     +----- devolver -----+                        |
     ^                                             |
     +----------------- despublicar ---------------+
```
- [x] Criar e editar rascunho de qualquer tipo de conteúdo (catálogo, lição em Markdown, quiz com perguntas/opções/gabarito/explicação, glossário, biblioteca, linha do tempo), com referências e metadados editoriais (`responsavelEditorial`, `classificacaoTematica`, natureza)
- [x] Editar um item publicado cria um rascunho novo; o público continua vendo a versão publicada até a próxima publicação
- [x] Enviar para revisão, devolver para rascunho (com nota), publicar e despublicar
- [x] Publicar exige sessão humana; um token de agente receberia 403 nessas ações (regra já aplicada, testada com canal diferente de sessão)
- [x] Publicar valida o item e o conteúdo inteiro com a validação do boot (02e) e os critérios editoriais; erros voltam por campo
- [x] Publicar avisa o Content Runtime para recarregar
- [x] Histórico de versões por item (autor, canal, data), comparação entre duas versões e restaurar uma versão antiga como novo rascunho
- [x] Controle de concorrência: cada edição envia a versão em que se baseou e recebe 409 se outra pessoa ou agente salvou antes
- [x] Toda escrita grava auditoria (02b) com o canal

## Contrato
- [x] OpenAPI completo e bem descrito (os agentes de IA vão ler essa especificação), com tipos regenerados
- [x] Erros de validação estruturados e explicativos, para um agente conseguir corrigir sozinho

## Testes
- [x] Ciclo completo rascunho → revisão → publicado → despublicado, e o reflexo nas rotas públicas sem reiniciar
- [x] Publicação inválida é recusada e o público continua vendo a versão anterior
- [x] Conflito de edição devolve 409
- [x] Restaurar cria um rascunho, não publica

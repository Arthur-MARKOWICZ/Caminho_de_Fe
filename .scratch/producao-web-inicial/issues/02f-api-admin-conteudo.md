# 02f: API admin de conteúdo e fluxo de publicação

**What to build:** A API `/api/v1/admin/content/*` é a única porta de escrita do conteúdo, usada igualmente pela tela e pelos agentes de IA. Ela cria e edita rascunhos, envia para revisão, devolve, publica, despublica, mostra o histórico e restaura versões.

**Parent:** 02 — Telas de administração, gestão de conteúdo e CMS

**Blocked by:** 02e — Conteúdo no PostgreSQL; 02b — Administração de contas e auditoria (tabela de auditoria)

**Status:** ready-for-agent (depois da 02e e da 02b)

## Fluxo
```
  rascunho --enviar--> em revisão --publicar--> publicado
     ^                    |                        |
     +----- devolver -----+                        |
     ^                                             |
     +----------------- despublicar ---------------+
```
- [ ] Criar e editar rascunho de qualquer tipo de conteúdo (catálogo, lição em Markdown, quiz com perguntas/opções/gabarito/explicação, glossário, biblioteca, linha do tempo), com referências e metadados editoriais (`responsavelEditorial`, `classificacaoTematica`, natureza)
- [ ] Editar um item publicado cria um rascunho novo; o público continua vendo a versão publicada até a próxima publicação
- [ ] Enviar para revisão, devolver para rascunho (com nota), publicar e despublicar
- [ ] Publicar exige sessão humana; um token de agente recebe 403 nessas ações (a regra vale aqui, mesmo antes da 02g existir)
- [ ] Publicar valida o item e o conteúdo inteiro com a validação do boot (02e) e os critérios editoriais; erros voltam por campo
- [ ] Publicar avisa o Content Runtime para recarregar
- [ ] Histórico de versões por item (autor, canal, data), comparação entre duas versões e restaurar uma versão antiga como novo rascunho
- [ ] Controle de concorrência: cada edição envia a versão em que se baseou e recebe 409 se outra pessoa ou agente salvou antes
- [ ] Toda escrita grava auditoria (02b) com o canal

## Contrato
- [ ] OpenAPI completo e bem descrito (os agentes de IA vão ler essa especificação), com tipos regenerados
- [ ] Erros de validação estruturados e explicativos, para um agente conseguir corrigir sozinho

## Testes
- [ ] Ciclo completo rascunho → revisão → publicado → despublicado, e o reflexo nas rotas públicas sem reiniciar
- [ ] Publicação inválida é recusada e o público continua vendo a versão anterior
- [ ] Conflito de edição devolve 409
- [ ] Restaurar cria um rascunho, não publica

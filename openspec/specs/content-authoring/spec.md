# content-authoring Specification

## Purpose
Definir a única porta de escrita do conteúdo educacional e o seu ciclo editorial, de rascunho a publicado, com histórico de versões, controle de concorrência e garantia de que o público só vê o que foi publicado.

## Requirements

### Requirement: Content is written only through the admin content API
Todo conteúdo (catálogo, lições, quizzes, glossário, biblioteca, linha do tempo) SHALL ser criado e editado somente por `/api/v1/admin/content/*`, usado pela tela (e, no futuro, por agentes). Cada item SHALL aceitar referências e metadados editoriais (responsável, classificação temática, natureza).

#### Scenario: Create a draft
- **WHEN** um admin cria uma lição pela API
- **THEN** o item nasce em `draft` e não aparece nas rotas públicas

### Requirement: Items follow an explicit editorial state
Cada item SHALL estar em `draft`, `in_review`, `published` ou `unpublished`. As transições permitidas SHALL ser: rascunho→em revisão, em revisão→rascunho (devolver, com nota), em revisão→publicado, publicado→despublicado. Qualquer outra transição MUST ser recusada.

#### Scenario: Full cycle
- **WHEN** um rascunho é enviado, publicado e depois despublicado
- **THEN** o item passa por `in_review`, `published` e `unpublished`, nessa ordem

#### Scenario: Invalid transition
- **GIVEN** um item em `draft`
- **WHEN** alguém tenta publicá-lo sem enviá-lo para revisão
- **THEN** a resposta é um erro de transição inválida e o estado não muda

#### Scenario: Return with a note
- **GIVEN** um item em `in_review`
- **WHEN** é devolvido com uma nota
- **THEN** o item volta a `draft` e a nota fica no histórico

### Requirement: Public routes show only published content
As rotas públicas SHALL devolver somente a versão publicada de cada item. Rascunhos, itens em revisão e itens despublicados MUST NOT aparecer, e publicar ou despublicar SHALL valer sem reiniciar o servidor.

#### Scenario: Publish makes content visible
- **GIVEN** um item em revisão
- **WHEN** um admin o publica
- **THEN** a rota pública passa a devolvê-lo sem reinício

#### Scenario: Unpublish hides content
- **WHEN** um item publicado é despublicado
- **THEN** a rota pública deixa de devolvê-lo

### Requirement: Editing a published item creates a new draft
Editar um item publicado SHALL criar um rascunho novo, sem alterar o que o público vê até a próxima publicação. Cada item SHALL ter no máximo um rascunho em andamento.

#### Scenario: Public keeps old version
- **GIVEN** um item publicado
- **WHEN** um admin salva uma edição
- **THEN** o público continua vendo a versão publicada anterior

### Requirement: Publishing validates the whole content
Publicar SHALL validar o item e o pacote inteiro com a validação do boot (ids únicos, referências cruzadas, quiz ligado à lição) e com os critérios editoriais (classificação, datas, ao menos uma referência). Erros SHALL voltar estruturados por campo, e, se a validação falhar, o público MUST continuar vendo a versão anterior.

#### Scenario: Missing reference blocks publish
- **GIVEN** uma lição em revisão sem nenhuma referência
- **WHEN** um admin tenta publicá-la
- **THEN** a resposta lista o campo de referências com o motivo e nada é publicado

#### Scenario: Broken cross reference
- **GIVEN** um quiz que aponta para uma lição inexistente
- **WHEN** a publicação é pedida
- **THEN** a resposta é recusada com o erro por campo e o conteúdo público não muda

### Requirement: Publishing and unpublishing require a human session
Publicar e despublicar SHALL exigir sessão de admin. Credenciais que não sejam sessão humana, como tokens de agente que venham a existir, MUST receber 403 nessas ações.

#### Scenario: No session, no publish
- **WHEN** a publicação é chamada sem sessão de admin
- **THEN** a resposta é 401 `auth_required` ou 403 `forbidden` e o item não muda

### Requirement: Version history and restore
Cada item SHALL guardar suas versões com autor, canal e data. O admin SHALL poder comparar duas versões e restaurar uma antiga, o que cria um novo rascunho e MUST NOT publicar.

#### Scenario: Restore creates a draft
- **WHEN** o admin restaura uma versão antiga
- **THEN** um rascunho novo com aquele conteúdo existe e o público vê o mesmo de antes

#### Scenario: Compare two versions
- **WHEN** o admin pede a comparação de duas versões
- **THEN** a resposta mostra o que mudou entre elas

### Requirement: Concurrent edits are detected
Cada edição SHALL informar a versão em que se baseou. Se outra pessoa salvou antes, a resposta SHALL ser 409 e nada é gravado.

#### Scenario: Stale edit
- **GIVEN** dois editores partindo da versão 3
- **WHEN** o primeiro salva e depois o segundo salva
- **THEN** o segundo recebe 409 e a versão do primeiro permanece

### Requirement: Content writes are audited
Toda escrita de conteúdo SHALL gerar um registro de auditoria com o canal usado.

#### Scenario: Audit on publish
- **WHEN** um admin publica um item
- **THEN** existe um registro de auditoria com ação de publicação e canal `session`

### Requirement: Admin content API is documented for agents
O contrato OpenAPI SHALL descrever completamente a API de conteúdo, e os erros de validação SHALL ser estruturados e explicativos o bastante para quem escreve (pessoa ou agente) corrigir o item sozinho.

#### Scenario: Structured validation error
- **WHEN** um rascunho inválido é enviado para revisão
- **THEN** a resposta traz, para cada problema, o campo, um código e uma mensagem explicativa

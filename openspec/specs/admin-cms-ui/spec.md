# admin-cms-ui Specification

## Purpose
Oferecer ao admin as telas para criar, revisar, publicar e auditar conteúdo, sem editar arquivos nem fazer deploy.

## Requirements

### Requirement: Content lists and review queue
O painel SHALL listar o conteúdo por tipo, mostrando estado, autor e canal da última edição, e SHALL ter a fila "em revisão" como tela principal de trabalho, com o item mais antigo primeiro.

#### Scenario: Review queue order
- **GIVEN** dois itens em revisão enviados em momentos diferentes
- **WHEN** o admin abre a fila
- **THEN** o enviado há mais tempo aparece primeiro

### Requirement: Editors for every content type
O admin SHALL editar lições em Markdown com pré-visualização igual à página pública, e quizzes, glossário, biblioteca, linha do tempo, orações, santos e catálogo por formulários. As referências e os metadados editoriais SHALL mostrar o que falta para o item poder ser publicado. O CMS MUST NOT oferecer upload de imagem.

#### Scenario: Preview matches public page
- **WHEN** o admin edita o Markdown de uma lição
- **THEN** a pré-visualização é renderizada como a página pública da lição

#### Scenario: Publish criteria visible
- **GIVEN** um item sem referência
- **WHEN** o admin abre o formulário
- **THEN** a falta de referência aparece como pendência para publicar

#### Scenario: Prayer is listed, created and edited
- **GIVEN** o admin na lista de conteúdo
- **WHEN** ele escolhe o tipo oração e cria `ave-maria`
- **THEN** o formulário oferece título, resumo, texto, origem e latim, além dos campos editoriais
- **AND** a oração aparece na lista de orações com seu estado

#### Scenario: Saint is listed, created and edited
- **GIVEN** o admin na lista de conteúdo
- **WHEN** ele escolhe o tipo santo e cria `santa-clara`
- **THEN** o formulário oferece título, resumo, conhecido por, época, patronato, vida, tradição, obras e oração associada, além dos campos editoriais
- **AND** cada obra e a oração associada são preenchidas com título ou nome e "sobre o quê", sem campo para o texto da obra
- **AND** o santo aparece na lista de santos com seu estado

### Requirement: Review, publish and return
Na revisão o admin SHALL ver o diff entre o rascunho e a versão publicada e poder publicar ou devolver com uma nota.

#### Scenario: Return with note
- **WHEN** o admin devolve um item com uma nota
- **THEN** o item volta a rascunho e a nota é mostrada ao próximo editor

### Requirement: History and conflict handling
O admin SHALL consultar o histórico de um item, comparar duas versões e restaurar uma como rascunho. Ao receber 409, a tela SHALL explicar o conflito e oferecer recarregar a versão mais nova.

#### Scenario: Conflict explained
- **WHEN** salvar devolve 409
- **THEN** a tela explica que outra edição ocorreu antes e oferece recarregar a versão mais nova

### Requirement: Admin edits devotions
The admin SHALL list, create and edit devotions with a form for the common fields, editable lists for the steps of the opening, decade and closing, and the groups with weekdays and mysteries. Saving, review and publishing follow the flow of other content.

#### Scenario: Create a devotion and add a step
- **GIVEN** an admin on the new devotion screen
- **WHEN** they fill the required fields, add an opening step with prayer `pai-nosso` and save
- **THEN** the devotion appears in the devotions list with its state

### Requirement: Devotion step names an existing prayer
In the devotion form a prayer step SHALL be chosen from the prayers of the package, with a number of repetitions, or be an instruction. A step naming an unknown prayer SHALL be reported as a publish pendency.

#### Scenario: Unknown prayer blocks publishing
- **GIVEN** a devotion with a step naming prayer `inexistente`
- **WHEN** the admin tries to publish
- **THEN** the pendency names the step and the prayer

### Requirement: Admin edits virtues
The admin SHALL list, create and edit virtues with the existing draft, review and publish flow, offering title, summary, group, order, teaching text, practices (area and example), lack, excess, purpose, examination questions, related items and the editorial fields, and showing what is missing to publish.

#### Scenario: Create a virtue
- **GIVEN** the admin on the content list
- **WHEN** they create a virtue with all required fields
- **THEN** it appears in the virtue list with its state

### Requirement: Admin edits capital sins
The admin SHALL list, create and edit capital sins with a form (title, order, summary, explanation, temptation note, virtue name and about, one line per example, step and question, related items and editorial fields), with the same draft, review and publish flow as other content.

#### Scenario: Create a capital sin
- **WHEN** the admin chooses the type capital sin and creates `inveja`
- **THEN** the form offers those fields and the item appears in the list with its state

#### Scenario: Incomplete item cannot be published
- **GIVEN** a capital sin with no examination question
- **WHEN** the admin tries to publish it
- **THEN** publication is refused naming what is missing

# Spec Delta

## MODIFIED Requirements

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

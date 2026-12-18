# Spec Delta

## MODIFIED Requirements

### Requirement: Content routes carry their own metadata in the initial HTML
Para as rotas de lição, entrada da biblioteca, evento da linha do tempo, termo do glossário, oração e santo, o servidor SHALL devolver no HTML inicial `<title>`, `description`, `canonical`, `og:title`, `og:description`, `og:url` e `og:type` derivados do conteúdo publicado, sem depender de JavaScript.

#### Scenario: Library entry metadata
- **GIVEN** a entrada `eucaristia` publicada com título e resumo
- **WHEN** um cliente pede `/biblioteca/eucaristia`
- **THEN** o `<title>` contém o título da entrada
- **AND** `og:description` é derivado do resumo

#### Scenario: Lesson metadata
- **GIVEN** uma lição publicada
- **WHEN** um cliente pede o caminho da lição no catálogo
- **THEN** o HTML traz o título da lição e uma descrição em texto plano tirada do início do corpo

#### Scenario: Glossary term metadata
- **GIVEN** o termo `bispo` publicado
- **WHEN** um cliente pede `/glossario/bispo`
- **THEN** o `<title>` contém `Bispo`
- **AND** a descrição é o início da definição em texto plano, sem Markdown

#### Scenario: Prayer metadata
- **GIVEN** a oração `pai-nosso` publicada com título e resumo
- **WHEN** um cliente pede `/oracoes/pai-nosso`
- **THEN** o `<title>` contém o título da oração
- **AND** `og:description` é derivado do resumo
- **AND** `og:type` é `article`

#### Scenario: Saint metadata
- **GIVEN** o santo `santa-clara` publicado com título e resumo
- **WHEN** um cliente pede `/santos/santa-clara`
- **THEN** o `<title>` contém o título do santo
- **AND** `og:description` é derivado do resumo
- **AND** `og:type` é `article`

### Requirement: sitemap.xml lists public content
O servidor SHALL servir `/sitemap.xml` válido com a URL canônica de cada página inicial, lição, biblioteca, entrada da biblioteca, glossário, termo, linha do tempo, evento, lista de orações, oração, lista de santos e santo publicados, e SHALL omitir telas de conta, favoritos, revisão, quiz e admin.

#### Scenario: Sitemap reflects the published package
- **GIVEN** um pacote com uma lição, uma entrada, um termo e um evento
- **WHEN** um cliente pede `/sitemap.xml`
- **THEN** a resposta é XML com a URL canônica de cada um
- **AND** não contém `/entrar`, `/favoritos`, `/revisar` nem `/admin`

#### Scenario: Sitemap lists prayers
- **GIVEN** um pacote com a oração `ave-maria`
- **WHEN** um cliente pede `/sitemap.xml`
- **THEN** a resposta traz as URLs canônicas de `/oracoes` e de `/oracoes/ave-maria`

#### Scenario: Sitemap lists saints
- **GIVEN** um pacote com o santo `sao-bento`
- **WHEN** um cliente pede `/sitemap.xml`
- **THEN** a resposta traz as URLs canônicas de `/santos` e de `/santos/sao-bento`

#### Scenario: Sitemap without origin
- **GIVEN** `PUBLIC_BASE_URL` ausente
- **WHEN** um cliente pede `/sitemap.xml`
- **THEN** a resposta é 404

## ADDED Requirements

### Requirement: Unknown saint has not-found status
Pedido a `/santos/<id>` cujo identificador não existe no pacote publicado SHALL responder 404 com `index.html` e metadados padrão, sem metadados de outro conteúdo.

#### Scenario: Unknown saint
- **WHEN** um cliente pede `/santos/nao-existe`
- **THEN** o status é 404
- **AND** o corpo é o `index.html` com metadados padrão

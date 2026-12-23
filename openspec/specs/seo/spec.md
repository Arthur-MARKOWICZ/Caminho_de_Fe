# seo Specification

## Purpose
Faz o conteúdo público do Caminhos da Fé ser encontrado por buscadores e gerar boa prévia ao ser compartilhado, mesmo sendo uma SPA, entregando metadados por rota no HTML inicial, `robots.txt` e `sitemap.xml`.

## Requirements

### Requirement: Default share metadata is present
O `index.html` servido SHALL conter `meta description`, Open Graph e Twitter Card padrão, incluindo uma imagem de compartilhamento.

#### Scenario: Home page carries default metadata
- **WHEN** um cliente pede `/`
- **THEN** o HTML contém `<title>`, `meta name="description"`, `og:title`, `og:description`, `og:image` e `twitter:card`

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

### Requirement: Injected values are escaped
Valores de conteúdo injetados no HTML SHALL ser escapados para atributos e texto HTML.

#### Scenario: Title with markup characters
- **GIVEN** um conteúdo cujo título contém `"` e `<`
- **WHEN** a rota desse conteúdo é pedida
- **THEN** o HTML não contém o título cru e o atributo permanece íntegro

### Requirement: Canonical URLs are absolute and stable
Cada página com metadados SHALL declarar `canonical` e `og:url` absolutos a partir da origem pública configurada. A URL canônica de uma lição SHALL ser seu caminho completo no catálogo; um termo usa `/glossario/<id>`.

#### Scenario: Canonical uses the public origin
- **GIVEN** `PUBLIC_BASE_URL` igual a `https://exemplo.test`
- **WHEN** um cliente pede `/biblioteca/eucaristia`
- **THEN** `canonical` e `og:url` são `https://exemplo.test/biblioteca/eucaristia`

#### Scenario: Origin not configured
- **GIVEN** `PUBLIC_BASE_URL` ausente
- **WHEN** qualquer página é servida
- **THEN** o HTML omite `canonical`, `og:url` e URLs absolutas de imagem em vez de emitir URLs relativas ou inválidas

### Requirement: Unknown content has not-found status
Pedido a uma rota de conteúdo cujo identificador não existe no pacote publicado SHALL responder 404 com `index.html` e metadados padrão, sem metadados de outro conteúdo.

#### Scenario: Unknown library entry
- **WHEN** um cliente pede `/biblioteca/nao-existe`
- **THEN** o status é 404
- **AND** o corpo é o `index.html` com metadados padrão

### Requirement: robots.txt is served
O servidor SHALL servir `/robots.txt` permitindo o rastreamento do conteúdo público, bloqueando `/admin` e `/api/`, e apontando para o `sitemap.xml` quando a origem pública estiver configurada.

#### Scenario: robots points to the sitemap
- **GIVEN** `PUBLIC_BASE_URL` configurada
- **WHEN** um cliente pede `/robots.txt`
- **THEN** a resposta é `text/plain` e inclui `Sitemap: <origem>/sitemap.xml`
- **AND** bloqueia `/admin` e `/api/`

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

### Requirement: Default share image follows the product identity
A imagem de compartilhamento padrão SHALL ser um PNG de 1200×630 servido pelo próprio site, usando as cores e o nome do produto definidos no `DESIGN.md`.

#### Scenario: OG image is reachable
- **WHEN** um cliente pede a URL de `og:image`
- **THEN** a resposta é 200 com `Content-Type: image/png`

### Requirement: Search results page is not crawled
O `robots.txt` SHALL bloquear `/busca`, e o `sitemap.xml` SHALL omitir `/busca`.

#### Scenario: Robots blocks search
- **WHEN** um cliente pede `/robots.txt`
- **THEN** a resposta inclui `Disallow: /busca`

### Requirement: Unknown prayer has not-found status
Pedido a `/oracoes/<id>` cujo identificador não existe no pacote publicado SHALL responder 404 com `index.html` e metadados padrão, sem metadados de outro conteúdo.

#### Scenario: Unknown prayer
- **WHEN** um cliente pede `/oracoes/nao-existe`
- **THEN** o status é 404
- **AND** o corpo é o `index.html` com metadados padrão

### Requirement: Unknown saint has not-found status
Pedido a `/santos/<id>` cujo identificador não existe no pacote publicado SHALL responder 404 com `index.html` e metadados padrão, sem metadados de outro conteúdo.

#### Scenario: Unknown saint
- **WHEN** um cliente pede `/santos/nao-existe`
- **THEN** o status é 404
- **AND** o corpo é o `index.html` com metadados padrão

### Requirement: Devotion routes carry their own metadata
For `/devocoes` and `/devocoes/<id>` the server SHALL return in the initial HTML a `<title>`, `description`, `canonical`, `og:title`, `og:description` and `og:url`; for a devotion, the title and summary of the devotion and `og:type` `article`. Unknown devotions SHALL answer 404 with the default metadata, and published devotions SHALL be listed in `sitemap.xml`.

#### Scenario: Devotion metadata
- **GIVEN** the devotion `terco` published with title and summary
- **WHEN** a client requests `/devocoes/terco`
- **THEN** the `<title>` contains the title of the devotion
- **AND** `og:description` is derived from the summary
- **AND** `og:type` is `article`

#### Scenario: Unknown devotion has not-found status
- **WHEN** a client requests `/devocoes/inexistente`
- **THEN** the status is 404 with the default metadata

#### Scenario: Sitemap lists devotions
- **WHEN** a client requests `/sitemap.xml`
- **THEN** it lists `/devocoes` and `/devocoes/terco`

### Requirement: Virtue routes have metadata and sitemap entries
The server SHALL give `/virtudes` default metadata and `/virtudes/<id>` metadata derived from the virtue (title, summary, canonical, `og:type=article`) in the initial HTML. An unknown id SHALL answer 404 with default metadata. `sitemap.xml` SHALL list `/virtudes` and each virtue.

#### Scenario: Virtue metadata
- **WHEN** a client requests `/virtudes/prudencia`
- **THEN** the `<title>` contains its title and `og:type` is `article`

#### Scenario: Unknown virtue
- **WHEN** a client requests `/virtudes/nao-existe`
- **THEN** the status is 404 with default metadata

### Requirement: Capital sin routes carry their own metadata
For `/pecados-capitais` and `/pecados-capitais/<id>` the server SHALL return in the initial HTML a `<title>`, `description`, `canonical`, `og:title`, `og:description` and `og:url`; for a capital sin, its title and summary and `og:type` `article`. Unknown ones SHALL answer 404 with the default metadata, and published ones SHALL be listed in `sitemap.xml`.

#### Scenario: Capital sin metadata
- **WHEN** a client requests `/pecados-capitais/inveja`
- **THEN** the `<title>` contains its title and `og:type` is `article`
- **AND** `sitemap.xml` lists that address

#### Scenario: Unknown capital sin
- **WHEN** a client requests `/pecados-capitais/nao-existe`
- **THEN** the status is 404 with the default metadata

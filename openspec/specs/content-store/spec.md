# content-store Specification

## Purpose
Define onde o conteúdo educacional mora e como chega ao público: itens com histórico de versões no PostgreSQL, a versão publicada que o Content Runtime serve, a recarga sem reiniciar e os comandos que importam o pacote de arquivos e o exportam de volta.

## Requirements

### Requirement: Content lives in the PostgreSQL database
The system SHALL keep every content document (lesson, quiz, glossary term, library entry, library categories, timeline event and catalog) as an item in the same PostgreSQL database as the learner store, identified by its path in the content package. The server MUST NOT read content from the file system.

#### Scenario: Server serves content from the database
- **GIVEN** a database seeded from a content package
- **AND** the package directory removed from the file system
- **WHEN** the server starts and a lesson is requested
- **THEN** the lesson is served from the database

### Requirement: Items keep a history of versions
Each item SHALL keep every version of its document, in the same text format as the package file, with the date it was created and its origin. A new version MUST NOT overwrite or delete earlier ones.

#### Scenario: Changing a document adds a version
- **GIVEN** an item with one version
- **WHEN** a changed document for that item is imported
- **THEN** the item has two versions
- **AND** the first version is unchanged

### Requirement: The public sees only published versions
Each item SHALL have at most one published version. The runtime SHALL build the content it serves only from published versions; an item with no published version MUST NOT appear in any public route.

#### Scenario: Unpublished item is absent
- **GIVEN** a seeded package where a glossary term is unpublished
- **WHEN** the glossary is requested
- **THEN** that term is not listed

#### Scenario: Newer unpublished version is not served
- **GIVEN** a lesson whose published version has title "A"
- **AND** a newer version with title "B" that is not published
- **WHEN** the lesson is requested
- **THEN** its title is "A"

### Requirement: Published content follows the package rules
The set of published versions SHALL satisfy every rule that loading the package enforces today (identifiers, cross references, quiz rules, editorial metadata). The derived editorial status SHALL be computed as today.

#### Scenario: Seeded package keeps editorial status
- **GIVEN** a package with one item with editorial status `draft` and one with `published`
- **WHEN** it is seeded and the items are requested
- **THEN** each item exposes the same editorial status as when it was loaded from files

### Requirement: Public responses do not change with the move
For the same package, every public HTTP route SHALL return the same status and body when content comes from the database as when it came from the package files.

#### Scenario: Repository package served from the database
- **GIVEN** the repository package seeded into an empty database
- **WHEN** the catalog, a lesson, a quiz, the library, the glossary and the timeline are requested
- **THEN** each response equals the one produced from the package files

### Requirement: Runtime reloads content without restarting
The runtime SHALL be able to reload the published content while running. The reload SHALL build and validate the whole new content before serving it, and a request SHALL see either the previous content or the new one, never a mix.

#### Scenario: Reload serves the new published version
- **GIVEN** a running server serving a lesson with title "A"
- **WHEN** a version with title "B" becomes published and the runtime reloads
- **THEN** the lesson is served with title "B" without restarting the server

### Requirement: Invalid content is never served
If the published versions break a package rule, the reload SHALL fail with an error naming the problem, and the runtime SHALL keep serving the content it served before.

#### Scenario: Reload with a broken cross reference
- **GIVEN** a running server serving a valid package
- **WHEN** a lesson version referencing a missing quiz becomes published and the runtime reloads
- **THEN** the reload fails naming the missing quiz
- **AND** the previous lesson is still served

### Requirement: Server refuses to start without valid published content
When the database has no published content, or the published content breaks a package rule, the server SHALL exit with a non-zero status and a message naming the problem before accepting any HTTP request. When there is no content, the message SHALL say to run `content seed`.

#### Scenario: Empty content
- **GIVEN** a migrated database with no content items
- **WHEN** the server starts
- **THEN** it exits with a non-zero status
- **AND** the message tells to run `content seed`

### Requirement: Seed imports a package into an empty content store
The `content seed` command SHALL validate a content package directory with the package rules and import every document as an item with one published version. It MUST refuse to run when the database already has content items, and MUST NOT write anything when the package is invalid.

#### Scenario: Seed into an empty database
- **GIVEN** a valid package and a database with no content items
- **WHEN** `content seed` runs
- **THEN** every document becomes an item with one published version

#### Scenario: Seed refuses a database with content
- **GIVEN** a database that already has content items
- **WHEN** `content seed` runs without `--replace`
- **THEN** it exits with a non-zero status and the content is unchanged

#### Scenario: Invalid package is not imported
- **GIVEN** a package where a lesson references a missing quiz
- **WHEN** `content seed` runs
- **THEN** it exits with a non-zero status naming the problem
- **AND** no content item is written

### Requirement: Seed with replace brings package changes into the store
`content seed --replace` SHALL validate the package and, in one transaction, add and publish a new version only for documents whose text differs from the published one, create and publish new items, and unpublish items whose document is no longer in the package, keeping all versions. It SHALL report how many items were added, changed, unpublished and left unchanged.

#### Scenario: Only changed documents get a new version
- **GIVEN** a seeded database
- **AND** the package with one lesson changed and one glossary term removed
- **WHEN** `content seed --replace` runs
- **THEN** that lesson has a new published version
- **AND** the removed term is unpublished but keeps its versions
- **AND** every other item keeps its single version

#### Scenario: Running replace twice changes nothing
- **GIVEN** a database just updated by `content seed --replace` from a package
- **WHEN** `content seed --replace` runs again with the same package
- **THEN** no version is added and every item is reported unchanged

### Requirement: Export writes the published content as package files
The `content export` command SHALL write the published version of every item to a directory, at the item's path and in the package format, so that the exported directory loads as a valid package. It MUST NOT change the database.

#### Scenario: Seed and export round trip
- **GIVEN** the repository package seeded into an empty database
- **WHEN** `content export` writes to an empty directory
- **THEN** every exported file is byte-identical to the corresponding package file

#### Scenario: Unpublished items are not exported
- **GIVEN** a seeded database where one item is unpublished
- **WHEN** `content export` runs
- **THEN** that item's file is not written

# editorial-metadata Specification

## Purpose

Garante que cada conteúdo do pacote declare a sua natureza, as referências que o sustentam e os dados de revisão, e que o app exponha esses metadados e um status editorial derivado deles.

## Requirements

### Requirement: Every content item declares its nature
Every lesson, library entry, glossary term, timeline event, and quiz in the content package SHALL declare `natureza` with one of `doutrinaria`, `historica`, or `interpretativa`. Loading SHALL fail, naming the file, when `natureza` is missing, empty, or another value.

#### Scenario: Valid nature loads
- **GIVEN** a lesson whose frontmatter has `natureza: historica`
- **WHEN** the package is loaded
- **THEN** loading succeeds and the lesson's nature is `historica`

#### Scenario: Missing nature fails
- **GIVEN** a glossary term without `natureza`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the term's file

#### Scenario: Unknown nature fails
- **GIVEN** a timeline event with `natureza: devocional`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the event's file

### Requirement: Quizzes declare one nature for the whole quiz
A quiz file SHALL accept the editorial keys at its root, with a single `natureza` for the whole quiz. Questions SHALL NOT carry their own nature.

#### Scenario: Quiz nature at the root
- **GIVEN** a quiz file with `natureza: interpretativa` at its root
- **WHEN** the package is loaded
- **THEN** loading succeeds and the quiz's nature is `interpretativa`

#### Scenario: Quiz without nature fails
- **GIVEN** a quiz file without `natureza`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the quiz file

### Requirement: References are structured
A content item MAY list `referencias`. Each reference SHALL have a `tipo` from `catecismo`, `biblia`, `concilio`, `magisterio`, or `outra`, a non-empty `citacao`, and an optional `url`. Loading SHALL fail, naming the file, when a reference breaks these rules or its `url` is not an absolute `http` or `https` URL.

#### Scenario: References load in file order
- **GIVEN** a lesson listing a `catecismo` reference with citation `§1213` and URL, then a `biblia` reference with citation `Mt 28,19` and no URL
- **WHEN** the package is loaded
- **THEN** the lesson exposes both references, in that order, with their kind, citation, and URL when present

#### Scenario: Unknown reference kind fails
- **GIVEN** a library entry with a reference of `tipo: blog`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the entry's file

#### Scenario: Empty citation fails
- **GIVEN** a reference with `tipo: catecismo` and an empty `citacao`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Relative URL fails
- **GIVEN** a reference with `url: vatican.va/archive`
- **WHEN** the package is loaded
- **THEN** loading fails

### Requirement: Revision fields are optional and validated when present
A content item MAY declare `responsavelEditorial`, `classificacaoTematica`, `dataPublicacao`, and `dataUltimaRevisao`. Dates SHALL use the `AAAA-MM-DD` format. Loading SHALL fail, naming the file, when a date is malformed or not a real day, or when `dataUltimaRevisao` is earlier than `dataPublicacao`.

#### Scenario: Item without revision fields loads
- **GIVEN** a lesson with only `natureza` among the editorial keys
- **WHEN** the package is loaded
- **THEN** loading succeeds and the lesson exposes no editor, theme, or dates

#### Scenario: Malformed date fails
- **GIVEN** a lesson with `dataPublicacao: 2026-02-30`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the lesson's file

#### Scenario: Review before publication fails
- **GIVEN** a lesson with `dataPublicacao: 2026-05-10` and `dataUltimaRevisao: 2026-05-01`
- **WHEN** the package is loaded
- **THEN** loading fails

### Requirement: Editorial status is derived
Each content item SHALL have a derived editorial status. The status is `published` when `responsavelEditorial`, `classificacaoTematica`, `dataPublicacao`, and `dataUltimaRevisao` are all present and there is at least one reference. Otherwise it is `draft`. A `draft` item SHALL still load and be served like any other.

#### Scenario: Complete item is published
- **GIVEN** a lesson with nature, one reference, editor, theme, publication date, and review date
- **WHEN** the lesson is retrieved
- **THEN** its editorial status is `published`

#### Scenario: Missing reference keeps draft
- **GIVEN** a lesson with every revision field but no references
- **WHEN** the lesson is retrieved
- **THEN** its editorial status is `draft`

#### Scenario: Draft is still served
- **GIVEN** a lesson whose status is `draft`
- **WHEN** the lesson is requested by id
- **THEN** it is returned with its body and editorial data

### Requirement: Content documents expose editorial metadata
The runtime and HTTP API SHALL include an editorial object in the lesson, library entry, timeline event, and quiz retrieved by id, and in each glossary term of the glossary list. The object SHALL contain the nature, the references, the revision fields present, and the status. Summary lists (catalog, library list, timeline list) SHALL NOT change.

#### Scenario: Lesson exposes editorial object over HTTP
- **GIVEN** a fixture lesson with complete editorial metadata
- **WHEN** a client requests `GET /api/v1/lessons/{id}`
- **THEN** the response includes the nature, references, editor, theme, dates, and status `published`

#### Scenario: Glossary terms expose editorial object
- **GIVEN** a glossary term with `natureza: doutrinaria` and one reference
- **WHEN** a client requests `GET /api/v1/glossary`
- **THEN** that term includes its nature, its reference, and status `draft`

#### Scenario: Quiz exposes editorial object without answers
- **GIVEN** a quiz with `natureza: interpretativa`
- **WHEN** a client requests `GET /api/v1/quizzes/{id}`
- **THEN** the response includes the quiz's editorial object and still omits answers and explanations

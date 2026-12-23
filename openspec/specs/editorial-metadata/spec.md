# editorial-metadata Specification

## Purpose

Garante que cada conteúdo do pacote declare a sua natureza, as referências que o sustentam e os dados de revisão, e que o app exponha esses metadados e um status editorial derivado deles.

## Requirements

### Requirement: Every content item declares its nature
Every lesson, library entry, glossary term, timeline event, prayer, saint, and quiz in the content package SHALL declare `natureza` with one of `doutrinaria`, `historica`, or `interpretativa`. Loading SHALL fail, naming the file, when `natureza` is missing, empty, or another value.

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

#### Scenario: Prayer without nature fails
- **GIVEN** a prayer without `natureza`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the prayer's file

#### Scenario: Saint without nature fails
- **GIVEN** a saint without `natureza`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the saint's file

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
Each content item SHALL have a derived editorial status. The status is `published` when `classificacaoTematica`, `dataPublicacao`, and `dataUltimaRevisao` are all present and there is at least one reference; `responsavelEditorial` is optional and does not affect the status. Otherwise it is `draft`. A `draft` item SHALL still load and be served like any other.

#### Scenario: Complete item is published
- **GIVEN** a lesson with nature, one reference, editor, theme, publication date, and review date
- **WHEN** the lesson is retrieved
- **THEN** its editorial status is `published`

#### Scenario: Item without editor is published
- **GIVEN** a lesson with nature, one reference, theme, publication date, and review date, and no `responsavelEditorial`
- **WHEN** the lesson is retrieved
- **THEN** its editorial status is `published`
- **AND** it exposes no editor

#### Scenario: Missing reference keeps draft
- **GIVEN** a lesson with every revision field but no references
- **WHEN** the lesson is retrieved
- **THEN** its editorial status is `draft`

#### Scenario: Draft is still served
- **GIVEN** a lesson whose status is `draft`
- **WHEN** the lesson is requested by id
- **THEN** it is returned with its body and editorial data

### Requirement: Content documents expose editorial metadata
The runtime and HTTP API SHALL include an editorial object in the lesson, library entry, timeline event, prayer, saint, and quiz retrieved by id, and in each glossary term of the glossary list. The object SHALL contain the nature, the references, the revision fields present, and the status. Summary lists (catalog, library list, timeline list, prayer list, saint list) SHALL NOT change, except that the prayer list and the saint list carry each item's nature.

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

#### Scenario: Prayer exposes editorial object
- **GIVEN** a prayer with `natureza: doutrinaria` and one `biblia` reference
- **WHEN** a client requests `GET /api/v1/prayers/{id}`
- **THEN** the response includes its nature, its reference, and its status

#### Scenario: Saint exposes editorial object
- **GIVEN** a saint with `natureza: historica` and one `magisterio` reference
- **WHEN** a client requests `GET /api/v1/saints/{id}`
- **THEN** the response includes its nature, its reference, and its status

### Requirement: Repository package is fully published
Every lesson, quiz, library entry, glossary term, timeline event, prayer, and saint in the content package versioned in the repository SHALL have editorial status `published`. A check SHALL fail, naming each offending item, when any item is `draft`. Packages outside the repository, such as test fixtures, MAY still contain drafts.

#### Scenario: Fully published package passes
- **GIVEN** the content package in the repository
- **WHEN** the publication check runs
- **THEN** it passes
- **AND** every item exposes status `published`

#### Scenario: Draft item is reported
- **GIVEN** a copy of the repository package where one glossary term has no references
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that term

#### Scenario: Draft prayer is reported
- **GIVEN** a copy of the repository package where one prayer has no references
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that prayer

#### Scenario: Draft saint is reported
- **GIVEN** a copy of the repository package where one saint has no references
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that saint

#### Scenario: Test fixture keeps drafts
- **GIVEN** a test fixture package whose items have only `natureza`
- **WHEN** the package is loaded
- **THEN** loading succeeds and the items are `draft`

### Requirement: Repository package names an editorial responsible
Every lesson, quiz, library entry, glossary term, timeline event, prayer, and saint in the repository content package SHALL declare a non-empty `responsavelEditorial` naming a system admin who reviewed it. A check SHALL fail, naming each offender, when the field is missing or blank. Fixtures MAY omit it. Derived status rules stay unchanged: the editor stays optional for computing `published` versus `draft`.

#### Scenario: Package with editors passes
- **GIVEN** the content package in the repository where every item has a non-empty `responsavelEditorial`
- **WHEN** the publication check runs
- **THEN** it passes with respect to the editorial responsible

#### Scenario: Missing editor is reported
- **GIVEN** a copy of the repository package where one lesson omits `responsavelEditorial`
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that lesson

#### Scenario: Blank editor is reported
- **GIVEN** a copy of the repository package where one glossary term has `responsavelEditorial` set to only whitespace
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that term

#### Scenario: Prayer without editor is reported
- **GIVEN** a copy of the repository package where one prayer omits `responsavelEditorial`
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that prayer

#### Scenario: Saint without editor is reported
- **GIVEN** a copy of the repository package where one saint omits `responsavelEditorial`
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that saint

#### Scenario: Fixture may omit editor
- **GIVEN** a test fixture package whose items have no `responsavelEditorial` but otherwise load
- **WHEN** the package is loaded
- **THEN** loading succeeds and derived status still follows the existing theme, dates, and references rules

### Requirement: Doctrinal content cites a primary source
Every repository item whose nature is `doutrinaria` SHALL list at least one reference of kind `catecismo`, `biblia`, `concilio`, or `magisterio`.

#### Scenario: Doctrinal lesson with only a secondary reference is reported
- **GIVEN** a copy of the repository package with a `doutrinaria` lesson whose only reference has `tipo: outra`
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that lesson

### Requirement: Virtues follow the editorial rules
A virtue SHALL declare `natureza`, expose the editorial object when read by id, and, in the repository package, be `published` and name a `responsavelEditorial`, with the same validation and publication checks as other content.

#### Scenario: Virtue without nature fails
- **GIVEN** a virtue without `natureza`
- **WHEN** the package is loaded
- **THEN** loading fails naming the file

#### Scenario: Draft virtue is reported
- **GIVEN** a copy of the repository package where one virtue has no references
- **WHEN** the publication check runs
- **THEN** it fails naming that virtue

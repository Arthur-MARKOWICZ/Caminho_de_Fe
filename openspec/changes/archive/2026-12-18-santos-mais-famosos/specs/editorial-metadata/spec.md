# Spec Delta

## MODIFIED Requirements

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

# saints Specification

## Purpose
Define the saint as a content kind: a well-known saint shown as an object of study, with who they were, when they lived, what they are known for, patronage, history kept apart from tradition, and their works and associated prayer only cited, listed and read through the runtime and the HTTP API.

## Requirements

### Requirement: Saint is study material outside trails
A saint SHALL have a stable identifier, a title, a short summary, and a Markdown body holding the life of the saint. A saint MUST NOT need a place in the catalog, MUST NOT have a quiz, MUST NOT record completion or affect progress, and MUST NOT be tied to a date of the liturgical calendar.

#### Scenario: Saint exists without catalog or progress
- **GIVEN** a package with a saint `sao-francisco-de-assis` that no trail lists
- **WHEN** the learner reads `sao-francisco-de-assis`
- **THEN** its title, summary, and body are available
- **AND** progress is unchanged

#### Scenario: Saint needs no date
- **GIVEN** a saint file with no date of any kind
- **WHEN** the package is loaded
- **THEN** loading succeeds

### Requirement: Saint declares what it is known for and its patronage
A saint SHALL declare `conhecidoPor`, a short text on what the saint is known for. A saint MAY declare `patronato`, a list of short texts, and `epoca`, free text on when the saint lived. Each optional field is exposed only when declared, and no date format is imposed on `epoca`.

#### Scenario: Known-for is exposed
- **GIVEN** a saint with `conhecidoPor`
- **WHEN** the saint is read
- **THEN** it exposes that text

#### Scenario: Patronage keeps file order
- **GIVEN** a saint whose `patronato` lists `Itália` then `Ecologia`
- **WHEN** the saint is read
- **THEN** the patronage is `Itália` then `Ecologia`

#### Scenario: Epoch without exact dates
- **GIVEN** a saint with `epoca: séc. I`
- **WHEN** the saint is read
- **THEN** it exposes the epoch as written

#### Scenario: Saint without patronage or epoch stays valid
- **GIVEN** a saint with neither `patronato` nor `epoca`
- **WHEN** the package is loaded and the saint is read
- **THEN** loading succeeds
- **AND** the saint exposes an empty patronage and no epoch

### Requirement: Tradition is kept apart from history
A saint MAY declare `tradicao`, a Markdown text with legends and pious traditions about the saint. The summary and the body SHALL hold what the approved sources support as history, and the runtime SHALL expose `tradicao` separately from them.

#### Scenario: Tradition is exposed apart
- **GIVEN** a saint with a body and a `tradicao`
- **WHEN** the saint is read
- **THEN** the body and the tradition are two distinct fields
- **AND** the body does not include the tradition text

#### Scenario: Saint without tradition stays valid
- **GIVEN** a saint with no `tradicao`
- **WHEN** the saint is read
- **THEN** it exposes no tradition

### Requirement: Works and the associated prayer are only cited
A saint MAY declare `obras`, a list in which each work has a `titulo` and `sobre`, a short text in the project's own words on what the work is about, and MAY declare `oracao`, with `nome` and `sobre`. The package MUST NOT carry the text of a work or of a prayer in these fields. Loading SHALL fail, naming the file, when a work or the prayer lacks its title or name, or its `sobre`.

#### Scenario: Works are exposed with what they are about
- **GIVEN** a saint with the work `Confissões` and a `sobre` text
- **WHEN** the saint is read
- **THEN** its works list has that title and that text, in file order

#### Scenario: Prayer is exposed with what it is
- **GIVEN** a saint with `oracao` named `Oração da Paz` and a `sobre` text
- **WHEN** the saint is read
- **THEN** it exposes that name and that text

#### Scenario: Saint who wrote nothing stays valid
- **GIVEN** a saint with no `obras` and no `oracao`
- **WHEN** the package is loaded and the saint is read
- **THEN** loading succeeds
- **AND** the saint exposes an empty works list and no prayer

#### Scenario: Work without what it is about fails
- **GIVEN** a saint with a work that has a `titulo` and an empty `sobre`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the file

### Requirement: Saints are versioned Markdown files
Each saint SHALL be a versioned Markdown file in the package's `saints` directory, with front matter for identifier, title, summary, `conhecidoPor`, the optional fields, the editorial keys, and `relacionados`, and the life of the saint as the body. The file name without extension SHALL equal the identifier, which is also the last part of the saint's page address.

#### Scenario: Saint file loads
- **GIVEN** a file `saints/santo-agostinho.md` with identifier `santo-agostinho`, a title, a summary, a known-for text, and a body
- **WHEN** the package is loaded
- **THEN** saint `santo-agostinho` is available with those values

### Requirement: Inconsistent saint fails to load
Loading MUST fail, naming the file, when a saint has an empty identifier, title, summary, known-for text, or body, when its identifier differs from its file name, or when an identifier repeats among saints.

#### Scenario: Empty known-for fails
- **GIVEN** a saint file whose `conhecidoPor` is empty
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the file

#### Scenario: File name differing from identifier fails
- **GIVEN** a file `saints/sao-bento.md` whose identifier is `bento`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Reload keeps the previous content on failure
- **GIVEN** a running runtime
- **WHEN** a reload finds a saint with an empty summary
- **THEN** the reload fails
- **AND** the runtime keeps serving the previous content

### Requirement: Package without saints stays valid
A package without a `saints` directory SHALL load as before, with an empty saint list.

#### Scenario: Package with only lessons loads
- **GIVEN** a package with lessons and a catalog but no `saints` directory
- **WHEN** the package is loaded
- **THEN** loading succeeds
- **AND** the saint list is empty

### Requirement: Saint list summarizes every saint in alphabetical order
The saint list SHALL include every saint with its identifier, title, summary, and nature, and MUST NOT include the body, the tradition, the works, or the prayer. Saints SHALL be ordered by title ignoring accents and letter case.

#### Scenario: Accented title sorts with its base letter
- **GIVEN** saints titled `Santo Antônio`, `Santa Clara`, and `Santo Agostinho`
- **WHEN** the saint list is read
- **THEN** the order is `Santa Clara`, `Santo Agostinho`, `Santo Antônio`
- **AND** no entry in the list carries its body

#### Scenario: Empty list reads as empty
- **GIVEN** a package with no saints
- **WHEN** the saint list is read
- **THEN** it returns no saints without failing

### Requirement: Saint is read in full by identifier
Reading a saint by identifier SHALL return its title, summary, known-for text, body, the optional fields that are declared, the editorial object, and its related items. Reading an unknown identifier SHALL fail distinguishably from other errors, and over HTTP SHALL answer 404 with the code `saint_not_found`.

#### Scenario: Optional fields are omitted when absent
- **GIVEN** a saint with only the required fields
- **WHEN** a client requests `GET /api/v1/saints/{id}`
- **THEN** the response carries no epoch and no tradition, an empty patronage and an empty works list, and no prayer

#### Scenario: Unknown saint fails distinguishably
- **GIVEN** a package with no saint `inexistente`
- **WHEN** a client requests `GET /api/v1/saints/inexistente`
- **THEN** the status is 404
- **AND** the code is `saint_not_found`

### Requirement: Twelve saints ship in the repository package
The content package versioned in the repository SHALL include the saints `nossa-senhora`, `sao-jose`, `sao-francisco-de-assis`, `santo-antonio`, `santa-teresinha`, `santo-agostinho`, `sao-tomas-de-aquino`, `santa-teresa-d-avila`, `sao-joao-paulo-ii`, `santa-rita`, `sao-bento` and `santa-clara`, each with at least one reference and a named editorial responsible.

#### Scenario: Shipped package contains the twelve saints
- **GIVEN** the content package in the repository
- **WHEN** the saint list is read
- **THEN** it contains the twelve saints above
- **AND** each exposes status `published`

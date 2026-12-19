# prayers Specification

## Purpose
Define the prayer as a content kind: a traditional prayer of the Church shown as an object of study, with its text and, only when a source supports it, its origin and Latin text, listed and read through the runtime and the HTTP API.

## Requirements

### Requirement: Prayer is study material outside trails
A prayer SHALL have a stable identifier, a title, a short summary, and a Markdown body holding the prayer text. A prayer MUST NOT need a place in the catalog, MUST NOT have a quiz, and MUST NOT record completion or affect progress.

#### Scenario: Prayer exists without catalog or progress
- **GIVEN** a package with a prayer `pai-nosso` that no trail lists
- **WHEN** the learner reads `pai-nosso`
- **THEN** its title, summary, and body are available
- **AND** progress is unchanged

### Requirement: Prayer may carry its origin and its Latin text
A prayer MAY declare `origem`, a Markdown text on where the prayer comes from, and `latim`, the text of the prayer in Latin. Each is exposed only when declared, and the body SHALL NOT depend on either.

#### Scenario: Optional fields are exposed when present
- **GIVEN** a prayer with `origem` and `latim`
- **WHEN** the prayer is read
- **THEN** it exposes both, with the origin as Markdown and the Latin text as written

#### Scenario: Prayer without them stays valid
- **GIVEN** a prayer with neither `origem` nor `latim`
- **WHEN** the package is loaded and the prayer is read
- **THEN** loading succeeds
- **AND** the prayer exposes no origin and no Latin text

### Requirement: Prayers are versioned Markdown files
Each prayer SHALL be a versioned Markdown file in the package's `prayers` directory, with front matter for identifier, title, summary, the optional fields, the editorial keys, and `relacionados`, and the prayer text as the body. The file name without extension SHALL equal the identifier.

#### Scenario: Prayer file loads
- **GIVEN** a file `prayers/ave-maria.md` with identifier `ave-maria`, a title, a summary, and a body
- **WHEN** the package is loaded
- **THEN** prayer `ave-maria` is available with that title, summary, and body

### Requirement: Inconsistent prayer fails to load
Loading MUST fail, naming the file, when a prayer has an empty identifier, title, summary, or body, when its identifier differs from its file name, or when an identifier repeats among prayers.

#### Scenario: Empty body fails
- **GIVEN** a prayer file whose body is empty
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the file

#### Scenario: File name differing from identifier fails
- **GIVEN** a file `prayers/credo.md` whose identifier is `simbolo-dos-apostolos`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Reload keeps the previous content on failure
- **GIVEN** a running runtime
- **WHEN** a reload finds a prayer with an empty summary
- **THEN** the reload fails
- **AND** the runtime keeps serving the previous content

### Requirement: Package without prayers stays valid
A package without a `prayers` directory SHALL load as before, with an empty prayer list.

#### Scenario: Package with only lessons loads
- **GIVEN** a package with lessons and a catalog but no `prayers` directory
- **WHEN** the package is loaded
- **THEN** loading succeeds
- **AND** the prayer list is empty

### Requirement: Prayer list summarizes every prayer in alphabetical order
The prayer list SHALL include every prayer with its identifier, title, summary, and nature, and MUST NOT include the body, the origin, or the Latin text. Prayers SHALL be ordered by title ignoring accents and letter case.

#### Scenario: Accented title sorts with its base letter
- **GIVEN** prayers titled `Ato de Contrição`, `Ave-Maria`, and `Anjo da Guarda`
- **WHEN** the prayer list is read
- **THEN** the order is `Anjo da Guarda`, `Ato de Contrição`, `Ave-Maria`
- **AND** no entry in the list carries its body

#### Scenario: Empty list reads as empty
- **GIVEN** a package with no prayers
- **WHEN** the prayer list is read
- **THEN** it returns no prayers without failing

### Requirement: Prayer is read in full by identifier
Reading a prayer by identifier SHALL return its title, summary, Markdown body, the origin and the Latin text when declared, its editorial object, and its related items. Reading an unknown identifier SHALL fail distinguishably from other errors. Prayer payloads are educational content and MUST NOT carry learner state.

#### Scenario: Prayer opens in full
- **GIVEN** a prayer `salve-rainha` with a body and an editorial object
- **WHEN** the prayer is requested by identifier
- **THEN** the response has its title, summary, body, editorial object, and related items

#### Scenario: Unknown prayer fails distinguishably
- **GIVEN** a package with no prayer `inexistente`
- **WHEN** prayer `inexistente` is requested
- **THEN** the request fails as prayer not found

### Requirement: HTTP API exposes prayers without sign-in
The HTTP API SHALL serve the prayer list at `GET /api/v1/prayers` and one prayer at `GET /api/v1/prayers/{id}`, readable without an account, answering 404 with the error `prayer_not_found` for an unknown identifier.

#### Scenario: Visitor reads the list
- **GIVEN** a package with two prayers
- **WHEN** a client with no session requests `GET /api/v1/prayers`
- **THEN** the response is 200 with both summaries

#### Scenario: Unknown prayer over HTTP
- **WHEN** a client requests `GET /api/v1/prayers/inexistente`
- **THEN** the response is 404 with the error `prayer_not_found`

### Requirement: Repository package ships the traditional prayers
The content package versioned in the repository SHALL contain the prayers `pai-nosso`, `ave-maria`, `gloria`, `credo`, `salve-rainha`, `ato-de-contricao`, `anjo-da-guarda`, and `sinal-da-cruz`. A check SHALL fail, naming each missing identifier, when one is absent. The last one exists so the Rosary guide reuses it, and its text SHALL be only the short Trinitarian formula "Em nome do Pai e do Filho e do Espírito Santo. Amém."

#### Scenario: Repository package has the seven prayers
- **GIVEN** the content package in the repository
- **WHEN** the prayer check runs
- **THEN** it passes
- **AND** the prayer list has those seven identifiers

#### Scenario: Repository package has the prayer of the Rosary guide
- **GIVEN** the content package in the repository
- **WHEN** the prayer check runs
- **THEN** the prayer list also has `sinal-da-cruz`

#### Scenario: Missing prayer is reported
- **GIVEN** a copy of the repository package without `salve-rainha`
- **WHEN** the prayer check runs on it
- **THEN** the check fails naming `salve-rainha`

# capital-sins Specification

## Purpose
Study material on the seven capital sins: what each is, how it shows up in daily life, the opposed virtue and how to fight it, told without judging the reader.

## Requirements

### Requirement: Capital sins are versioned Markdown files
Each capital sin SHALL be one Markdown file in the `sins` directory of the content package, named after its identifier, with title, `ordem`, `resumo`, `tentacao`, `virtude` (`nome` and `sobre`), non-empty lists `cotidiano`, `passos` and `exame`, a body explaining the sin, editorial metadata and an optional `relacionados` list. A package without the directory SHALL stay valid.

#### Scenario: Complete file loads
- **GIVEN** a `sins/inveja.md` with every field
- **WHEN** the package is loaded
- **THEN** the capital sin `inveja` is available with those fields and its related items resolved

#### Scenario: Package without capital sins
- **GIVEN** a package with no `sins` directory
- **WHEN** it is loaded
- **THEN** loading succeeds and the list is empty

### Requirement: Inconsistent capital sin fails to load
Loading MUST fail, naming the file, when a required field or the body is empty, a list has no non-blank item, `ordem` is not a positive number or repeats another sin, the file name differs from the identifier, or a related item is broken.

#### Scenario: Missing examination questions
- **WHEN** a file has an empty `exame` list
- **THEN** loading fails naming that file

#### Scenario: Repeated order
- **WHEN** two files declare the same `ordem`
- **THEN** loading fails naming a file

### Requirement: Capital sins are read over the API in the traditional order
`GET /api/v1/sins` SHALL list identifier, title, summary and nature ordered by `ordem`. `GET /api/v1/sins/{id}` SHALL return every field, the related items and the editorial object. An unknown identifier SHALL answer 404 with code `sin_not_found`. Neither requires a session.

#### Scenario: List order
- **GIVEN** the repository package
- **WHEN** a client requests the list
- **THEN** it has soberba, avareza, inveja, ira, luxúria, gula and preguiça, in that order

#### Scenario: Unknown identifier
- **WHEN** a client requests `GET /api/v1/sins/nao-existe`
- **THEN** the status is 404 with code `sin_not_found`

### Requirement: Teaching is kept apart from suggestion and temptation from sin
Each capital sin SHALL explain in `tentacao` that feeling the temptation is not sinning. Daily-life examples, steps and examination questions SHALL be presented by every client as practical suggestions, not doctrine. The text MUST NOT accuse the reader or promote scrupulosity.

#### Scenario: Suggestions are labelled
- **WHEN** a learner reads a capital sin
- **THEN** the examples, steps and questions appear under a label saying they are suggestions

#### Scenario: Temptation note is shown
- **WHEN** a learner reads a capital sin
- **THEN** the note separating temptation from sin is shown before the examination questions

### Requirement: Seven capital sins ship in the repository package
The repository package SHALL contain the seven capital sins, each `published`, with a named editorial responsible, nature `doutrinaria`, a reference to the Catechism, a way to the Ato de Contrição prayer and a link to the lesson on Penance and Reconciliation. A check SHALL fail naming each offender or missing sin.

#### Scenario: Complete package passes
- **WHEN** the check runs on the repository package
- **THEN** it passes

#### Scenario: Missing sin is reported
- **GIVEN** a copy of the package without `gula`
- **WHEN** the check runs
- **THEN** it fails naming `gula`

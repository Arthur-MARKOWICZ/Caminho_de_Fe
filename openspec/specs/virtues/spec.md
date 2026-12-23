# virtues Specification

## Purpose
Define the virtue as a content kind: what the Church teaches about each of the seven virtues, kept apart from practical suggestions for daily life, listed and read through the runtime and the HTTP API.

## Requirements

### Requirement: Virtue is study material outside trails
A virtue SHALL have a stable identifier, a title, a summary, a group (`cardeal` or `teologal`), a position (`ordem`), and a Markdown body with what the Church teaches about it. It MUST NOT need a place in the catalog, have a quiz, record completion, give XP or affect progress.

#### Scenario: Virtue read without affecting progress
- **GIVEN** a package with the virtue `prudencia` that no trail lists
- **WHEN** the learner reads it
- **THEN** its title, summary and body are available and progress is unchanged

### Requirement: Practical guidance is kept apart from doctrine
A virtue SHALL declare `praticas` (a list of `area` and `exemplo`), `proposito` (a purpose for the week) and `exame` (a list of questions), and MAY declare `opostos` with `falta` and, optionally, `excesso`. These SHALL be exposed as fields separate from the body. The purpose is text only: nothing about it is marked or stored.

#### Scenario: Fields are exposed in file order
- **GIVEN** a virtue with two practices and three questions
- **WHEN** it is read
- **THEN** they are returned in file order, outside the body

#### Scenario: Virtue without excess
- **GIVEN** a virtue whose `opostos` has only `falta`
- **WHEN** it is read
- **THEN** no excess is exposed

### Requirement: Virtues are versioned files that fail loudly
Each virtue SHALL be a Markdown file in the package's `virtues` directory whose name equals its identifier. Loading MUST fail, naming the file, when identifier, title, summary, body or purpose is empty, the group is not `cardeal` or `teologal`, `praticas` or `exame` is empty or has an empty item, the file name differs from the identifier, or an identifier repeats. A failed reload SHALL keep the previous content. A package without the directory SHALL load with an empty list.

#### Scenario: Unknown group fails
- **GIVEN** a virtue with `grupo: moral`
- **WHEN** the package is loaded
- **THEN** loading fails naming the file

#### Scenario: No directory
- **GIVEN** a package without `virtues`
- **WHEN** it is loaded
- **THEN** loading succeeds and the virtue list is empty

### Requirement: Virtues are listed and read over HTTP
`GET /api/v1/virtues` SHALL return identifier, title, summary, group and nature of every virtue, ordered by `ordem` then title, without body or practical fields. `GET /api/v1/virtues/{id}` SHALL return the whole virtue with its editorial object and resolved related items. Neither needs a session. An unknown identifier SHALL answer 404 with code `virtue_not_found`.

#### Scenario: Unknown virtue
- **WHEN** a client requests `GET /api/v1/virtues/inexistente`
- **THEN** the status is 404 and the code is `virtue_not_found`

### Requirement: Seven virtues ship in the repository package
The repository package SHALL contain `prudencia`, `justica`, `fortaleza`, `temperanca` (cardinal) and `fe`, `esperanca`, `caridade` (theological), in that order. Each SHALL have at least one `biblia` reference and one `magisterio` reference to the Catechism; practices for family, work or study, friendships, use of time and money, and internet; at least one related saint and one related prayer; and a body link to an existing lesson on a sacrament. A check SHALL fail, naming what is missing.

#### Scenario: Missing virtue is reported
- **GIVEN** a copy of the repository package without `temperanca`
- **WHEN** the check runs
- **THEN** it fails naming `temperanca`

#### Scenario: Sacrament link resolves
- **GIVEN** the repository package
- **WHEN** the check runs
- **THEN** every lesson path linked from a virtue exists in the catalog

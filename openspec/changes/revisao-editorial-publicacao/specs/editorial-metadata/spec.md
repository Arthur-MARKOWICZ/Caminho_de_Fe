# Spec Delta

## ADDED Requirements

### Requirement: Repository package names an editorial responsible
Every lesson, quiz, library entry, glossary term, and timeline event in the repository content package SHALL declare a non-empty `responsavelEditorial` naming a system admin who reviewed it. A check SHALL fail, naming each offender, when the field is missing or blank. Fixtures MAY omit it. Derived status rules stay unchanged: the editor stays optional for computing `published` versus `draft`.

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

#### Scenario: Fixture may omit editor
- **GIVEN** a test fixture package whose items have no `responsavelEditorial` but otherwise load
- **WHEN** the package is loaded
- **THEN** loading succeeds and derived status still follows the existing theme, dates, and references rules

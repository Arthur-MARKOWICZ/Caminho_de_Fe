# Spec Delta

## ADDED Requirements

### Requirement: Gifts of the Holy Spirit ship in the library
The repository package SHALL declare the category `dons` with one published entry for each of the seven gifts of CIC §1831 and one overview entry `dons-e-virtudes`. Each gift entry SHALL carry an explanation, Bible and Catechism references, practical examples and a prayer. A check SHALL fail, naming what is missing, when one of these entries is absent or unpublished.

#### Scenario: Repository package has the gifts
- **GIVEN** the content package in the repository
- **WHEN** the library is listed
- **THEN** the category `dons` has eight published entries

#### Scenario: Missing gift is reported
- **GIVEN** a copy of the repository package without the entry of the gift of counsel
- **WHEN** the package check runs on it
- **THEN** the check fails naming that entry

#### Scenario: Gift is told apart from virtue
- **WHEN** the learner reads `dons-e-virtudes`
- **THEN** it explains the difference between a gift and a virtue with references to the Catechism

### Requirement: Fruits of the Holy Spirit ship in the library
The repository package SHALL declare the category `frutos` with one published entry for each of the twelve fruits listed in CIC §1832, each with an explanation and references. A check SHALL fail, naming what is missing, when one is absent or unpublished.

#### Scenario: Repository package has the fruits
- **GIVEN** the content package in the repository
- **WHEN** the library is listed
- **THEN** the category `frutos` has twelve published entries

### Requirement: Suggestions are told apart from doctrine
In the gift and fruit entries, practical examples and prayers SHALL appear under headings that present them as suggestions. A prayer written by the project MUST NOT be presented as a prayer of the Church.

#### Scenario: Gift entry labels its suggestions
- **WHEN** the learner reads a gift entry
- **THEN** the examples and the prayer are under headings that say they are suggestions

### Requirement: Gifts are linked to Confirmation
Each gift entry SHALL relate to the glossary term `crisma`, and the lesson `confirmacao` SHALL relate to `dons-e-virtudes`.

#### Scenario: Learner goes from the lesson to the gifts
- **GIVEN** the repository package
- **WHEN** the learner reads the lesson `confirmacao`
- **THEN** "Para aprofundar" lists `dons-e-virtudes`

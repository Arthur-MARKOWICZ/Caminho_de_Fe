# library Specification

## Purpose
Define a biblioteca de conhecimento: material de consulta fora das trilhas, organizado por uma lista fixa de categorias, que o aprendiz explora por categoria e por busca e lê por inteiro.

## Requirements

### Requirement: Library entry is reference material outside trails
A library entry SHALL have a stable identifier, a title, exactly one category, a short summary, and a Markdown body. Library entries MUST NOT need a place in the catalog, MUST NOT have a quiz, and MUST NOT record completion or affect progress.

#### Scenario: Entry exists without catalog or progress
- **GIVEN** a package with a library entry `cruz` that no trail lists
- **WHEN** the learner reads `cruz`
- **THEN** its title, category, summary, and body are available
- **AND** progress is unchanged

### Requirement: Categories are a fixed ordered list
The library SHALL expose categories with identifier and title in the order the package declares them. A declared category with no entries SHALL still be a valid category.

#### Scenario: Categories keep package order
- **GIVEN** the package declares categories `simbolos` then `liturgia`
- **WHEN** the library is listed
- **THEN** the categories are `simbolos` then `liturgia` with their titles

### Requirement: Library list summarizes every entry
The library list SHALL include every entry with its identifier, title, category, and summary, and MUST NOT include the entry body. Entries SHALL be ordered by category order, then by title ignoring accents and letter case.

#### Scenario: List is grouped by category order
- **GIVEN** category `simbolos` declared before `liturgia`
- **AND** entries `Pomba` and `Cruz` in `simbolos` and `Alva` in `liturgia`
- **WHEN** the library is listed
- **THEN** the order is `Cruz`, `Pomba`, `Alva`
- **AND** no entry in the list carries its body

### Requirement: Entry is read in full by identifier
Reading an entry by identifier SHALL return its title, category, summary, and Markdown body. Reading an unknown identifier SHALL fail distinguishably from other errors.

#### Scenario: Unknown entry fails distinguishably
- **GIVEN** a package with no entry `inexistente`
- **WHEN** entry `inexistente` is requested
- **THEN** the request fails as entry not found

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

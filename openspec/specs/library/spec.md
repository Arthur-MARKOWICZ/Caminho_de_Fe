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

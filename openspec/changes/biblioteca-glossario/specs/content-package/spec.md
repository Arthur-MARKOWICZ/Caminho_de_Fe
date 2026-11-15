# Spec Delta

## ADDED Requirements

### Requirement: Library entries are versioned Markdown files
Each library entry SHALL be a versioned Markdown file in the package's library directory, with front matter for identifier, title, category, and summary, and the entry body as Markdown. Files in subdirectories SHALL load like files at the top level, and subdirectories SHALL carry no meaning. The file name without extension SHALL equal the identifier.

#### Scenario: Entry in a subdirectory loads
- **GIVEN** a library file `simbolos/cruz.md` with identifier `cruz`, a category, a summary, and a body
- **WHEN** the package is loaded
- **THEN** entry `cruz` is available with that category, summary, and body

### Requirement: Library categories are declared in one file
The package SHALL declare library categories in a single versioned file in the library directory, as an ordered list of identifier and title.

#### Scenario: Declared categories load in order
- **GIVEN** a categories file listing `simbolos` then `liturgia`, each with a title
- **WHEN** the package is loaded
- **THEN** the library categories are `simbolos` then `liturgia`

### Requirement: Glossary terms are versioned Markdown files
Each glossary term SHALL be a versioned Markdown file in the package's glossary directory, with front matter for identifier and displayed term, and the definition as the Markdown body. The file name without extension SHALL equal the identifier.

#### Scenario: Term file loads
- **GIVEN** a glossary file `eucaristia.md` with identifier `eucaristia`, term `Eucaristia`, and a body
- **WHEN** the package is loaded
- **THEN** term `eucaristia` is available with that body as its definition

### Requirement: Inconsistent library or glossary fails to load
Loading MUST fail when a library entry or glossary term has an empty required field or body, its identifier differs from its file name, an identifier repeats within the library or within the glossary, a category identifier repeats, an entry names an undeclared category, or entries exist without a categories file.

#### Scenario: Unknown category fails
- **GIVEN** a library entry with category `devocoes`
- **AND** a categories file that does not declare `devocoes`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: File name differing from identifier fails
- **GIVEN** a glossary file `diacono.md` whose identifier is `diacono-permanente`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Duplicate entry identifier across subdirectories fails
- **GIVEN** library files `simbolos/cruz.md` and `liturgia/cruz.md`, both with identifier `cruz`
- **WHEN** the package is loaded
- **THEN** loading fails

### Requirement: Package without library or glossary stays valid
A package without a library directory or without a glossary directory SHALL load as before, with an empty library or an empty glossary.

#### Scenario: Package with only lessons and catalog loads
- **GIVEN** a package with lessons and catalog but no library or glossary directory
- **WHEN** the package is loaded
- **THEN** loading succeeds
- **AND** the library and glossary are empty

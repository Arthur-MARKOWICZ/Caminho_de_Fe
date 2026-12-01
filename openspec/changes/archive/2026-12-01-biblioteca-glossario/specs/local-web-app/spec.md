# Spec Delta

## ADDED Requirements

### Requirement: Library and glossary are reachable from every screen
The local web app SHALL offer, on every screen, navigation to the library page and to the glossary page.

#### Scenario: Header links open library and glossary
- **GIVEN** the learner is on a lesson screen
- **WHEN** the learner uses the library link
- **THEN** the library page opens
- **AND** the glossary link is also available

### Requirement: Library page filters by category
The library page SHALL list entry summaries and offer one filter per declared category plus an option for all categories. Choosing a category SHALL show only that category's entries.

#### Scenario: Category filter restricts the list
- **GIVEN** entries in categories `simbolos` and `liturgia`
- **WHEN** the learner chooses the `simbolos` filter
- **THEN** only `simbolos` entries are listed
- **AND** choosing all categories lists every entry again

### Requirement: Library page searches title and summary
The library page SHALL offer a text search over entry title and summary that ignores accents and letter case, combined with the active category filter. When nothing matches, the page SHALL say so.

#### Scenario: Unaccented query finds accented title
- **GIVEN** an entry titled `Pomba do Espírito`
- **WHEN** the learner searches `espirito`
- **THEN** that entry is listed

#### Scenario: Search with no match says so
- **GIVEN** the library page with entries
- **WHEN** the learner searches a text that matches no entry
- **THEN** the page states that nothing was found

### Requirement: Library entry screen shows the full entry
Opening an entry from the library SHALL show its title, category, and Markdown body rendered as readable text, with a way back to the library. An unknown entry SHALL show a not-found message.

#### Scenario: Entry opens from the list
- **GIVEN** the library page lists entry `cruz`
- **WHEN** the learner opens it
- **THEN** the entry screen shows its title, category, and rendered body

### Requirement: Glossary page lists and searches terms
The glossary page SHALL list every term with its rendered definition in alphabetical order and offer a text search over term and definition that ignores accents and letter case. When nothing matches, the page SHALL say so.

#### Scenario: Search narrows the glossary
- **GIVEN** terms `Eucaristia` and `Diácono`
- **WHEN** the learner searches `diacono`
- **THEN** only `Diácono` is listed with its definition

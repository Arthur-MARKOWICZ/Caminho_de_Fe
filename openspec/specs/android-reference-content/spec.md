# android-reference-content Specification

## Purpose
Define as telas de consulta do app Android (Busca, Biblioteca, Glossário, Linha do tempo e Orações) e a leitura de texto Markdown comum a elas e às lições, com paridade com a web.

## Requirements

### Requirement: Search screen
The Busca tab SHALL have a search field and, for queries of at least 2 characters, list results from the search endpoint with the kind label (Lição, Biblioteca, Glossário, Linha do tempo, Oração, Santo), title and snippet, each opening the matching screen. It SHALL show the total, "mostrando os N primeiros" when truncated, and a message for no results. With fewer than 2 characters it SHALL show a hint and send no request.

#### Scenario: Search with results
- **WHEN** the user submits "batismo"
- **THEN** results appear with their kind labels and tapping one opens that item

#### Scenario: Saint result
- **WHEN** the user submits "agostinho"
- **THEN** a result labeled "Santo" appears and tapping it opens the saint screen

#### Scenario: Query too short
- **WHEN** the field has 1 character
- **THEN** a hint appears and no request is sent

#### Scenario: Search failure
- **GIVEN** the API answers 500
- **WHEN** the user searches
- **THEN** the error state with "Tentar de novo" appears

### Requirement: Library screens
The Biblioteca tab SHALL list library entries with title and summary, a category filter (todas plus the fixed categories) and a text filter over title and summary, plus entries to Glossário, Linha do tempo, Orações and Santos. An entry screen SHALL show the title, Markdown body, editorial block and "Para aprofundar".

#### Scenario: Filter by category
- **WHEN** the user picks a category
- **THEN** only entries of that category are listed

#### Scenario: Open an entry
- **WHEN** the user taps an entry
- **THEN** its body and sources are shown, and an unknown id shows a "não encontrada" screen

#### Scenario: Open the saints
- **WHEN** the user taps the Santos entry
- **THEN** the saints list opens

### Requirement: Glossary screen
The glossary screen SHALL list all terms alphabetically with a letter index that scrolls to the group, a text filter, and each term's definition in Markdown. Opening it for a given term SHALL scroll to and expand that term.

#### Scenario: Jump to a letter
- **WHEN** the user taps a letter in the index
- **THEN** the list scrolls to that letter's group

#### Scenario: Open from a result
- **WHEN** the glossary opens for a term id
- **THEN** that term is visible and expanded

### Requirement: Timeline screens
The timeline screen SHALL list events in chronological order with the date label (century or year as the server gives it) and title, grouped by period, each opening an event screen with the Markdown explanation, editorial block and "Para aprofundar".

#### Scenario: Chronological list
- **WHEN** the timeline opens
- **THEN** events appear oldest first with their date labels

#### Scenario: Open an event
- **WHEN** the user taps an event
- **THEN** its explanation and sources are shown

### Requirement: Prayers screens
The app SHALL list the traditional prayers with title and summary and open a prayer screen with its text, optional origin and optional Latin, the editorial block and "Para aprofundar", reachable from Biblioteca.

#### Scenario: Prayer with Latin text
- **GIVEN** a prayer that has a Latin version
- **WHEN** its screen opens
- **THEN** the Portuguese text and the Latin text are both shown

### Requirement: Related items block
Where the content has related items, the screen SHALL show "Para aprofundar" listing each item with its kind label and title, each opening the native screen for that item, including a saint and a prayer. The block SHALL be absent when there are none.

#### Scenario: Related item opens natively
- **WHEN** the user taps a related glossary term
- **THEN** the glossary opens at that term

#### Scenario: Related saint opens natively
- **WHEN** the user taps a related saint
- **THEN** the saint screen opens

### Requirement: Safe Markdown rendering and internal links
Markdown from content SHALL render as native text with headings, paragraphs, lists, emphasis, quotes and links, with no raw HTML, scripts or remote images. The first paragraph of a lesson SHALL be the lead, numbered sections SHALL be shown as on the web, and "Para guardar" SHALL appear as a summary block. A link to an internal path SHALL open the matching native screen; any other link SHALL open in the browser.

#### Scenario: Raw HTML in content
- **WHEN** a body contains an HTML tag
- **THEN** it is shown as inert text or dropped and nothing executes

#### Scenario: Internal link
- **WHEN** the user taps a link to a library entry path
- **THEN** the app opens that entry screen

#### Scenario: External link
- **WHEN** the user taps an https link outside the site
- **THEN** it opens in the browser

### Requirement: Saints list
The app SHALL list the saints with title and summary and a text filter over the name ignoring accents and letter case, reachable from Biblioteca.

#### Scenario: Filter by name
- **GIVEN** the saints `Santo Agostinho` and `Santa Clara`
- **WHEN** the user types `clara`
- **THEN** only `Santa Clara` is listed

### Requirement: Saint screen
A saint screen SHALL show the title, the epoch and the patronage when present, what the saint is known for, the Markdown life, the editorial block and "Para aprofundar". The tradition SHALL appear in a block of its own when present, and the works (title and what each is about) and the associated prayer (name and what it is) when present. The screen MUST NOT show any text of a work or of a prayer.

#### Scenario: Saint with tradition and works
- **GIVEN** a saint with a tradition and a work
- **WHEN** its screen opens
- **THEN** the life, the tradition block and the work with what it is about are shown

#### Scenario: Saint without optional parts
- **GIVEN** a saint without tradition, works or prayer
- **WHEN** its screen opens
- **THEN** none of those headings is shown

#### Scenario: Unknown saint
- **WHEN** the screen opens for an id that does not exist
- **THEN** a "não encontrado" screen with a way back to the saints appears

### Requirement: Devotions list
The app SHALL show the list of devotions, alphabetical, with title and summary, reachable from the library screen and from the internal link `/devocoes`, with loading, error and empty states.

#### Scenario: Open the list from the library
- **GIVEN** the library screen
- **WHEN** the learner chooses Devoções
- **THEN** the devotions list opens

### Requirement: Devotion guided screen
The app SHALL show a devotion with its explanation, editorial block and a guide with the same behavior as the web: one step at a time with position, "Avançar" and "Voltar", the group of the day preselected from the device weekday with a choice of another group, the mystery title and Bible reference per decade, and a restart at the end. Nothing is stored. The internal link `/devocoes/:id` SHALL open this screen, and an unknown id SHALL show the not-found screen.

#### Scenario: Group of the day on the device
- **GIVEN** the Rosary and the device date is a Tuesday
- **WHEN** the guide opens
- **THEN** the group `dolorosos` is selected

#### Scenario: Unknown devotion
- **WHEN** the learner opens `/devocoes/inexistente`
- **THEN** the not-found screen is shown

### Requirement: Virtues list and detail
The app SHALL show the virtues list, grouped as on the web, reachable from the library screen and from the internal link `/virtudes`, and the detail of a virtue with the same sections as the web, opened also by `/virtudes/:id`. Lesson, saint and prayer links SHALL open the matching screen. An unknown id SHALL show the not-found screen.

#### Scenario: Open from the library
- **GIVEN** the library screen
- **WHEN** the learner chooses Virtudes and then Prudência
- **THEN** the detail shows the teaching and the "Sugestões práticas" section

#### Scenario: Unknown virtue
- **WHEN** the learner opens `/virtudes/inexistente`
- **THEN** the not-found screen is shown

### Requirement: Capital sins screens
The app SHALL offer a capital sins list and a screen per sin with the same parts, order, suggestion label and links as the web, reachable from Biblioteca and from search results, with the kind shown as "Pecado capital". Internal links to `/pecados-capitais` pages SHALL open the app screens.

#### Scenario: Open from Biblioteca
- **WHEN** the learner opens "Pecados capitais" in Biblioteca and chooses "Ira"
- **THEN** the screen shows every part of the sin

#### Scenario: Open from search
- **WHEN** the learner taps a search result of a capital sin
- **THEN** its screen opens

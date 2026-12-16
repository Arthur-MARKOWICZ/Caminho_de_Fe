# android-reference-content Specification

## Purpose
Define as telas de consulta do app Android (Busca, Biblioteca, Glossário, Linha do tempo e Orações) e a leitura de texto Markdown comum a elas e às lições, com paridade com a web.

## Requirements

### Requirement: Search screen
The Busca tab SHALL have a search field and, for queries of at least 2 characters, list results from the search endpoint with the kind label (Lição, Biblioteca, Glossário, Linha do tempo, Oração), title and snippet, each opening the matching screen. It SHALL show the total, "mostrando os N primeiros" when truncated, and a message for no results. With fewer than 2 characters it SHALL show a hint and send no request.

#### Scenario: Search with results
- **WHEN** the user submits "batismo"
- **THEN** results appear with their kind labels and tapping one opens that item

#### Scenario: Query too short
- **WHEN** the field has 1 character
- **THEN** a hint appears and no request is sent

#### Scenario: Search failure
- **GIVEN** the API answers 500
- **WHEN** the user searches
- **THEN** the error state with "Tentar de novo" appears

### Requirement: Library screens
The Biblioteca tab SHALL list library entries with title and summary, a category filter (todas plus the fixed categories) and a text filter over title and summary, plus entries to Glossário, Linha do tempo and Orações. An entry screen SHALL show the title, Markdown body, editorial block and "Para aprofundar".

#### Scenario: Filter by category
- **WHEN** the user picks a category
- **THEN** only entries of that category are listed

#### Scenario: Open an entry
- **WHEN** the user taps an entry
- **THEN** its body and sources are shown, and an unknown id shows a "não encontrada" screen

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
Where the content has related items, the screen SHALL show "Para aprofundar" listing each item with its kind label and title, each opening the native screen for that item. The block SHALL be absent when there are none.

#### Scenario: Related item opens natively
- **WHEN** the user taps a related glossary term
- **THEN** the glossary opens at that term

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

# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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

### Requirement: Related items block
Where the content has related items, the screen SHALL show "Para aprofundar" listing each item with its kind label and title, each opening the native screen for that item, including a saint and a prayer. The block SHALL be absent when there are none.

#### Scenario: Related item opens natively
- **WHEN** the user taps a related glossary term
- **THEN** the glossary opens at that term

#### Scenario: Related saint opens natively
- **WHEN** the user taps a related saint
- **THEN** the saint screen opens

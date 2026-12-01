# favorites Specification

## Purpose

Define como o aprendiz guarda, neste aparelho, os conteúdos aos quais quer voltar: o que pode ser favoritado, a identidade de cada favorito, a persistência local e o comportamento quando o item sai do pacote.

## Requirements

### Requirement: Learner can favorite lessons, library entries, glossary terms, and timeline events
The system SHALL let the learner favorite a lesson, a library entry, a glossary term, or a timeline event of the loaded package. A favorite SHALL be identified by its kind and the item's identifier, so items of different kinds with the same identifier are distinct favorites.

#### Scenario: Favoriting a library entry
- **GIVEN** a library entry that is not a favorite
- **WHEN** the learner favorites it
- **THEN** the favorites list contains that library entry

#### Scenario: Same identifier in two kinds
- **GIVEN** a lesson and a glossary term that share the identifier `trilha`
- **WHEN** the learner favorites only the glossary term
- **THEN** the favorites list contains the glossary term
- **AND** it does not contain the lesson

### Requirement: Favoriting and unfavoriting are idempotent
Favoriting an item that is already a favorite SHALL succeed and leave a single favorite. Unfavoriting an item that is not a favorite SHALL succeed and change nothing.

#### Scenario: Favoriting twice
- **GIVEN** a timeline event that is a favorite
- **WHEN** the learner favorites it again
- **THEN** the favorites list contains that event exactly once

#### Scenario: Unfavoriting a non-favorite
- **GIVEN** a lesson that is not a favorite
- **WHEN** the learner unfavorites it
- **THEN** the operation succeeds
- **AND** the favorites list is unchanged

### Requirement: Favoriting an unknown item is a distinguishable failure
Favoriting an identifier that the loaded package does not have for that kind, or using a kind outside lesson, library entry, glossary term, and timeline event, SHALL fail in a way distinguishable from success. The system MUST NOT record that favorite.

#### Scenario: Unknown library entry
- **WHEN** the learner favorites a library entry identifier that is not in the package
- **THEN** the system reports that the item was not found
- **AND** the favorites list is unchanged

### Requirement: Favorites persist on this device
Favorites SHALL be stored on the learner's account, outside the versioned educational content package, so they remain after the application reloads and on any device where the learner signs in. Each account SHALL have its own favorites. Favoriting MUST NOT modify package files.

#### Scenario: Favorite survives reload
- **GIVEN** the signed-in learner favorited a glossary term
- **WHEN** the application reloads from the learner store
- **THEN** the favorites list still contains that term

#### Scenario: Favorites are per account
- **GIVEN** account A favorited a glossary term
- **WHEN** account B lists favorites
- **THEN** the term is not in the list

### Requirement: Favorites list resolves each item from the current package
The favorites list SHALL present each favorite with its kind, identifier, the current title from the package, and a location to open it, ordered from most recently favorited to oldest. A favorited lesson SHALL open at the first catalog path that lists it, regardless of the path it was favorited from.

#### Scenario: Lesson listed in two trails
- **GIVEN** a lesson listed in two trails
- **AND** the learner favorited it while viewing it in the second trail
- **WHEN** the favorites list is read
- **THEN** that favorite opens the lesson at its first catalog path

#### Scenario: Newest favorite first
- **GIVEN** the learner favorited item A and then item B
- **WHEN** the favorites list is read
- **THEN** B appears before A

### Requirement: Favorites of items no longer in the package stay listed as unavailable
When a favorite's item is no longer in the loaded package, the system SHALL keep that favorite, list it as unavailable without a location to open, and allow the learner to unfavorite it. The system MUST NOT remove it automatically.

#### Scenario: Removed timeline event
- **GIVEN** a timeline event that is a favorite
- **WHEN** the event is removed from the package and the application reloads
- **THEN** the favorites list contains that favorite marked unavailable
- **AND** the learner can unfavorite it

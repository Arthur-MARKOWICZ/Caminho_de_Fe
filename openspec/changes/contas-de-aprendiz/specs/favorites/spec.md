## MODIFIED Requirements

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

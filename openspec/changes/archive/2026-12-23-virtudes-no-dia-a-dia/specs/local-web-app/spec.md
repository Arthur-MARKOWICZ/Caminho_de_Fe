# Spec Delta

## ADDED Requirements

### Requirement: Virtues pages
The web app SHALL offer `/virtudes`, listing virtues under "Cardeais" and "Teologais" with loading, error and empty states, and `/virtudes/:virtueId`, with a header link "Virtudes". The detail SHALL show the teaching first, then a section labelled "Sugestões práticas" (practices, opposites, purpose of the week, examination questions), the related items and the editorial block. It MUST NOT offer marking, favorite, "Reportar um problema", XP or progress.

#### Scenario: Doctrine and suggestions are distinguishable
- **GIVEN** the learner on `/virtudes/prudencia`
- **WHEN** the page renders
- **THEN** the practical content appears under its own "Sugestões práticas" heading

#### Scenario: Unknown virtue
- **WHEN** the learner opens `/virtudes/inexistente`
- **THEN** a not-found message with a link to the list is shown

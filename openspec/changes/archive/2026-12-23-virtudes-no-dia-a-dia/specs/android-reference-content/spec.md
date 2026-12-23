# Spec Delta

## ADDED Requirements

### Requirement: Virtues list and detail
The app SHALL show the virtues list, grouped as on the web, reachable from the library screen and from the internal link `/virtudes`, and the detail of a virtue with the same sections as the web, opened also by `/virtudes/:id`. Lesson, saint and prayer links SHALL open the matching screen. An unknown id SHALL show the not-found screen.

#### Scenario: Open from the library
- **GIVEN** the library screen
- **WHEN** the learner chooses Virtudes and then Prudência
- **THEN** the detail shows the teaching and the "Sugestões práticas" section

#### Scenario: Unknown virtue
- **WHEN** the learner opens `/virtudes/inexistente`
- **THEN** the not-found screen is shown

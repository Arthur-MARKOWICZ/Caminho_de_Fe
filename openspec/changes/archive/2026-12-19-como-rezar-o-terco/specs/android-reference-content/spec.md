# Spec Delta

## ADDED Requirements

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

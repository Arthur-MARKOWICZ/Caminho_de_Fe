# Spec Delta

## ADDED Requirements

### Requirement: Capital sins screens
The app SHALL offer a capital sins list and a screen per sin with the same parts, order, suggestion label and links as the web, reachable from Biblioteca and from search results, with the kind shown as "Pecado capital". Internal links to `/pecados-capitais` pages SHALL open the app screens.

#### Scenario: Open from Biblioteca
- **WHEN** the learner opens "Pecados capitais" in Biblioteca and chooses "Ira"
- **THEN** the screen shows every part of the sin

#### Scenario: Open from search
- **WHEN** the learner taps a search result of a capital sin
- **THEN** its screen opens

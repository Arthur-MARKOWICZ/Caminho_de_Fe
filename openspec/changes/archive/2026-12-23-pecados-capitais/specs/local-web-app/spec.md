# Spec Delta

## ADDED Requirements

### Requirement: Capital sins pages
The web app SHALL offer a header link "Pecados capitais" to `/pecados-capitais`, a list of the seven in the traditional order with title, summary and loading, error and empty states, and a page per sin with explanation, temptation note, opposed virtue, daily-life examples, steps, examination questions, editorial block and "Para aprofundar". Pages MUST NOT offer favorite, report, XP or checkboxes.

#### Scenario: List opens a capital sin
- **WHEN** the learner opens `/pecados-capitais` and chooses "Inveja"
- **THEN** its page shows every part of the sin

#### Scenario: Unknown capital sin
- **WHEN** the learner opens `/pecados-capitais/nao-existe`
- **THEN** a not-found message is shown with a way back to the list

#### Scenario: Way to Confession and prayer
- **WHEN** the learner reads a shipped capital sin
- **THEN** there is a link to the lesson on Penance and Reconciliation and one to the Ato de Contrição

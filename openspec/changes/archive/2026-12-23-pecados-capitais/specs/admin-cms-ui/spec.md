# Spec Delta

## ADDED Requirements

### Requirement: Admin edits capital sins
The admin SHALL list, create and edit capital sins with a form (title, order, summary, explanation, temptation note, virtue name and about, one line per example, step and question, related items and editorial fields), with the same draft, review and publish flow as other content.

#### Scenario: Create a capital sin
- **WHEN** the admin chooses the type capital sin and creates `inveja`
- **THEN** the form offers those fields and the item appears in the list with its state

#### Scenario: Incomplete item cannot be published
- **GIVEN** a capital sin with no examination question
- **WHEN** the admin tries to publish it
- **THEN** publication is refused naming what is missing

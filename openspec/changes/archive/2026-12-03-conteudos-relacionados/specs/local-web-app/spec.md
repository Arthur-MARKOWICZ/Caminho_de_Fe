# Spec Delta

## ADDED Requirements

### Requirement: Content pages offer a "Para aprofundar" block
The lesson page, the library entry page, and the timeline event page SHALL show a block titled "Para aprofundar" listing the related items of the content, each as a link to its page with its kind and title, in the order the content declares. The block MUST NOT appear when the content has no related items.

#### Scenario: Lesson shows its related items
- **GIVEN** a lesson related to term `eucaristia` and event `concilio-de-trento`
- **WHEN** the learner opens the lesson
- **THEN** the "Para aprofundar" block lists both, each linking to its page

#### Scenario: Page without related items shows no block
- **GIVEN** an event with no related items
- **WHEN** the learner opens the event
- **THEN** no "Para aprofundar" block is shown

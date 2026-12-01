## MODIFIED Requirements

### Requirement: Lesson completion persists on this device
When a signed-in learner marks a lesson completed, the system SHALL persist that completion on the learner's account so it remains after the application reloads and on any device where the learner signs in.

#### Scenario: Completion survives reload
- **GIVEN** a signed-in learner and a listed lesson that is not completed
- **WHEN** the learner completes that lesson
- **AND** the application reloads from the learner store
- **THEN** that lesson is still completed

#### Scenario: Completion follows the account to another device
- **GIVEN** a learner completed a lesson while signed in on one device
- **WHEN** the same account signs in on another device
- **THEN** that lesson is completed there

### Requirement: Last activity persists on this device
When last activity has been recorded for a signed-in learner, the system SHALL persist it on the learner's account so it remains after the application reloads. Each account SHALL have its own last activity.

#### Scenario: Last activity survives reload
- **GIVEN** last activity is a catalog path for an account
- **WHEN** the application reloads from the learner store
- **THEN** last activity is still that catalog path

#### Scenario: Last activity is per account
- **GIVEN** accounts A and B with different last activities
- **WHEN** each requests progress
- **THEN** each sees only its own last activity

### Requirement: Quiz attempts persist on this device
Each valid quiz attempt submitted with a session SHALL be persisted on the submitter's account with its submission time, correct count, total, pass threshold, pass outcome, and the chosen option and correctness of each question, so that it remains after the application reloads. An attempt MUST NOT be visible to another account.

#### Scenario: Attempt survives reload
- **GIVEN** a signed-in learner and a quiz with no attempts
- **WHEN** the learner submits a valid attempt
- **AND** the application reloads from the learner store
- **THEN** that attempt is in the quiz history with the same score and per-question answers

#### Scenario: Another account does not see the attempt
- **GIVEN** account A has an attempt on a quiz
- **WHEN** account B lists that quiz's attempts
- **THEN** the history is empty

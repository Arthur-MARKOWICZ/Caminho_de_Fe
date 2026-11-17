# Spec Delta

## ADDED Requirements

### Requirement: Application manages favorites through the runtime
Application clients MUST favorite, unfavorite, and list favorites through the Content Runtime. They MUST NOT read or write the learner store themselves.

#### Scenario: Web app lists favorites
- **WHEN** the web app shows the favorites page
- **THEN** it obtains the favorites from the Content Runtime

### Requirement: Runtime records XP atomically with the action that earns it
The Content Runtime SHALL record a lesson completion and its XP award as a single operation, and a quiz attempt, its answers, the resulting completion, and every XP award it earns as a single operation: either all are stored or none.

#### Scenario: Passing attempt stores attempt, completion, and XP together
- **GIVEN** a lesson with a quiz that is not completed
- **WHEN** the runtime records a passing attempt
- **THEN** the attempt is in the history
- **AND** the lesson is completed
- **AND** the total XP includes the attempt's XP and the lesson's 30 XP

### Requirement: Attempt result reports the XP it awarded
The result of a valid quiz attempt SHALL include the XP awarded by that submission, counting the lesson's XP when the submission completed the lesson for the first time.

#### Scenario: Repeated perfect attempt
- **GIVEN** a quiz already answered perfectly
- **WHEN** the learner submits another perfect attempt
- **THEN** the result reports 0 XP awarded

### Requirement: Progress includes XP and level
The progress read through the Content Runtime SHALL include the total XP, the level, the XP at which the current level starts, and the XP at which the next level starts, alongside completions, last activity, fractions, and quiz states.

#### Scenario: Empty store
- **GIVEN** an empty learner store
- **WHEN** the application reads progress
- **THEN** progress reports 0 XP at level 1 with the next level at 100 XP

### Requirement: Favorites and XP survive reload through the runtime
After a new runtime instance is opened against the same learner store and package, the Content Runtime SHALL expose the same favorites and the same total XP and level as before.

#### Scenario: Fixture to persisted favorites and XP after reload
- **GIVEN** a package fixture with a lesson without a quiz, a lesson with a two-question quiz, and an empty learner store
- **WHEN** the runtime favorites the lesson with the quiz
- **AND** completes the lesson without a quiz
- **AND** records a passing attempt with one wrong answer and then a perfect attempt
- **AND** a new runtime instance is opened against the same store and package
- **THEN** the favorites list contains the lesson with the quiz
- **AND** the total XP is 160 at level 2

### Requirement: Progress recorded before XP existed is credited once
When the runtime opens a learner store that has lesson completions or quiz attempts recorded before XP existed, it SHALL award the XP those actions would have earned under the XP rules, replaying attempts in submission order, exactly once.

#### Scenario: Existing store is upgraded
- **GIVEN** a learner store, recorded before XP existed, with one completed lesson without a quiz and, for another lesson's quiz, a failing attempt scoring 50 followed by a passing attempt scoring 100 that completed that lesson
- **WHEN** the runtime opens that store
- **THEN** the total XP is 160 (30 + 30 for the two completed lessons, 50 + 50 for the attempts)
- **AND** opening the store again leaves the total unchanged

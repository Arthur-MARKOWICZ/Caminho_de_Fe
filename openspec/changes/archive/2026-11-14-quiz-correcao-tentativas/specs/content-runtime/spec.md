# Spec Delta

## ADDED Requirements

### Requirement: Runtime exposes a lesson's quiz reference
The Content Runtime SHALL expose, with each lesson, the identifier of its quiz or the absence of one. This reference is educational content and MUST NOT carry learner state.

#### Scenario: Lesson payload names its quiz
- **GIVEN** a package where lesson A references quiz `qa`
- **WHEN** the application requests lesson A through the runtime
- **THEN** the lesson includes quiz identifier `qa`

### Requirement: Runtime presents quizzes without the answer key
The Content Runtime SHALL present a quiz by identifier with its lesson, pass threshold, questions, and options, and MUST NOT include correct answers or explanations. Requesting an unknown quiz SHALL fail distinguishably.

#### Scenario: Fixture quiz is presented without answers
- **GIVEN** a package fixture with a quiz
- **WHEN** the application requests that quiz through the runtime
- **THEN** it receives the questions and options
- **AND** it receives no correct answers or explanations

### Requirement: Runtime grades attempts against the package
The Content Runtime SHALL grade a submitted attempt against the correct answers in the loaded package and return the per-question result and score. Grading MUST NOT depend on the client.

#### Scenario: Fixture quiz to correction
- **GIVEN** a package fixture with a two-question quiz
- **WHEN** the runtime receives an attempt with one correct and one wrong answer
- **THEN** it returns 1 correct of 2
- **AND** it returns the correct option and explanation for each question

### Requirement: Runtime records attempt and completion atomically
The Content Runtime SHALL record an attempt, its answers, and the resulting lesson completion as a single operation: either all are stored or none.

#### Scenario: Passing attempt stores attempt and completion together
- **GIVEN** a lesson with a quiz that is not completed
- **WHEN** the runtime records a passing attempt
- **THEN** the attempt is in the history
- **AND** the lesson is completed

### Requirement: Attempts and quiz states survive reload through the runtime
After a new runtime instance is opened against the same learner store and package, the Content Runtime SHALL expose the same attempt history, lesson completion, and quiz states as before.

#### Scenario: Quiz fixture to persisted attempt after reload
- **GIVEN** a package fixture with a quiz and an empty learner store
- **WHEN** the runtime records a passing attempt with one wrong answer
- **AND** a new runtime instance is opened against the same store and package
- **THEN** the quiz history contains that attempt with its per-question answers
- **AND** the quiz's lesson is completed
- **AND** the quiz state is passed with errors

### Requirement: Progress includes quiz states
The progress read through the Content Runtime SHALL include, for each quiz with attempts, its lesson, state, and best score, alongside completions, last activity, and fractions.

#### Scenario: Progress lists an attempted quiz
- **GIVEN** a quiz with one failing attempt
- **WHEN** the application reads progress
- **THEN** progress lists that quiz's lesson with state failed and its best score

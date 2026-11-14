# content-runtime Specification

## Purpose

TBD - Update Purpose after archive.

## Requirements

### Requirement: Application obtains progress through the runtime
Application clients MUST obtain and update learner progress through the Content Runtime. They MUST NOT read or write the learner store themselves.

#### Scenario: Progress reaches the app through the runtime
- **GIVEN** a local learner store and a loaded content package
- **WHEN** the application reads progress, completes a lesson, or records last activity
- **THEN** the Content Runtime performs that operation
- **AND** the application does not access the learner store directly

### Requirement: Runtime records completion that survives reload
The Content Runtime SHALL record a lesson completion in the local learner store and expose that lesson as completed after the runtime is opened again against the same store.

#### Scenario: Complete then reload then still completed
- **GIVEN** a content package fixture that lists a lesson
- **AND** a local learner store with that lesson not completed
- **WHEN** the Content Runtime completes that lesson
- **AND** a new runtime instance is opened against the same store and package
- **THEN** that lesson is exposed as completed

### Requirement: Runtime records last activity that survives reload
The Content Runtime SHALL record last activity as a catalog path and expose that same path after the runtime is opened again against the same store.

#### Scenario: Record activity then reload then resume
- **GIVEN** a content package fixture that lists a lesson under a catalog path
- **AND** a local learner store with no last activity
- **WHEN** the Content Runtime records last activity as that path
- **AND** a new runtime instance is opened against the same store and package
- **THEN** last activity is that catalog path

### Requirement: Runtime exposes progress fractions from catalog and completions
The Content Runtime SHALL expose, for each trail, course, and module in the loaded catalog, completed and total counts of unique lesson identifiers, derived from recorded completions.

#### Scenario: Fixture fractions after completing a shared lesson
- **GIVEN** the repository content fixture whose two trails both list `explorar-o-catalogo`
- **AND** a local learner store with no completions
- **WHEN** the Content Runtime completes `explorar-o-catalogo`
- **THEN** the trail that lists two lessons shows 1 completed of 2
- **AND** the trail that lists one lesson shows 1 completed of 1

### Requirement: Catalog and lesson payloads stay content-only
Exposing progress MUST NOT add learner state to the catalog or lesson documents. Those documents SHALL remain educational content; progress SHALL be read through a separate progress retrieval.

#### Scenario: Catalog after completion has no completion fields
- **GIVEN** a completed lesson listed in the catalog
- **WHEN** the application requests the catalog through the runtime
- **THEN** the catalog still includes identifiers and titles
- **AND** progress is obtained from a separate progress read rather than from the catalog document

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

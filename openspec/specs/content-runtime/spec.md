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
- **GIVEN** the test content fixture whose two trails both list `explorar-o-catalogo`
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

### Requirement: Runtime exposes the timeline from the package
The Content Runtime SHALL expose the timeline list in chronological order with derived date labels, and each event in full by identifier, from the loaded package. Requesting an unknown event SHALL fail distinguishably.

#### Scenario: Timeline fixture to ordered events
- **GIVEN** a package fixture whose timeline files, in file order, are an event in 1054, an approximate event in year -4, and an event from 1545 to 1563
- **WHEN** the application requests the timeline through the runtime
- **THEN** it receives the events in the order -4, 1054, 1545 with labels `c. 4 a.C.`, `1054`, and `1545–1563`
- **AND** requesting each listed identifier returns that event with its explanation

### Requirement: Timeline payloads stay content-only
Timeline documents MUST be educational content only and MUST NOT carry learner state. Reading them MUST NOT write to the learner store.

#### Scenario: Reading the timeline leaves progress unchanged
- **GIVEN** a learner store with recorded progress
- **WHEN** the application reads the timeline and an event
- **THEN** progress read afterward is unchanged

### Requirement: Runtime exposes the library from the package
The Content Runtime SHALL expose the library list with categories and entry summaries, and each entry in full by identifier, from the loaded package. Requesting an unknown entry SHALL fail distinguishably.

#### Scenario: Library fixture to retrievable entries
- **GIVEN** a package fixture with two categories and entries in each
- **WHEN** the application requests the library through the runtime
- **THEN** it receives both categories in package order and every entry summary
- **AND** requesting each listed identifier returns that entry with its body

### Requirement: Runtime exposes the glossary from the package
The Content Runtime SHALL expose every glossary term with its definition, in alphabetical order, from the loaded package.

#### Scenario: Glossary fixture to retrievable terms
- **GIVEN** a package fixture with three glossary terms
- **WHEN** the application requests the glossary through the runtime
- **THEN** it receives the three terms in alphabetical order with their definitions

### Requirement: Library and glossary payloads stay content-only
Library and glossary documents MUST be educational content only and MUST NOT carry learner state. Reading them MUST NOT write to the learner store.

#### Scenario: Reading the library leaves progress unchanged
- **GIVEN** a learner store with recorded progress
- **WHEN** the application reads the library, an entry, and the glossary
- **THEN** progress read afterward is unchanged

### Requirement: Runtime is the only reader of the content package
The Content Runtime SHALL be the only component that reads the versioned content package. Application clients MUST obtain lesson content from the runtime, not by parsing package files themselves.

#### Scenario: Lesson content reaches the app through the runtime
- **GIVEN** a content package with a fixture lesson
- **WHEN** the application requests that lesson
- **THEN** the Content Runtime loads the lesson from the package
- **AND** the application receives the lesson from the runtime rather than from direct package file access

### Requirement: Runtime exposes the fixture lesson
Given a valid content package, the Content Runtime SHALL expose the fixture lesson's stable identifier, title, and Markdown body to the application.

#### Scenario: Fixture yields a visible lesson
- **GIVEN** a content package fixture that contains one valid lesson
- **WHEN** the Content Runtime loads that package
- **THEN** the fixture lesson is visible through the runtime seam
- **AND** the exposed lesson includes its identifier, title, and Markdown body

### Requirement: Runtime works without a remote backend
The Content Runtime SHALL load the fixture lesson from the local content package without requiring a remote server or hosted content service.

#### Scenario: Local package is enough to load the lesson
- **GIVEN** the local content package is present
- **AND** no remote backend is available
- **WHEN** the Content Runtime is asked for the fixture lesson
- **THEN** it returns the lesson from the local package

### Requirement: Missing lesson is a distinguishable failure
When the requested lesson is not in the loaded package, the Content Runtime SHALL fail in a way the application can distinguish from a successful load. It MUST NOT present an empty or placeholder lesson as a successful result.

#### Scenario: Unknown lesson identifier
- **GIVEN** a loaded content package that does not contain identifier `unknown-lesson`
- **WHEN** the application requests the lesson `unknown-lesson`
- **THEN** the Content Runtime reports a failure
- **AND** that failure is distinguishable from a successful lesson payload

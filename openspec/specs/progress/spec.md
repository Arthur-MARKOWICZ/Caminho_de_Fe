# progress Specification

## Purpose

Guarda o estado local do aprendiz — conclusões, última atividade e indicadores — neste aparelho, separado do pacote educacional versionado.

## Requirements

### Requirement: Lesson completion is recorded by lesson identifier
The system SHALL record a lesson as completed using that lesson's stable identifier, independent of which catalog path the learner used to open it.

#### Scenario: Completing a shared lesson counts in every listing
- **GIVEN** a catalog that lists the same lesson identifier in two trails
- **WHEN** the learner completes that lesson
- **THEN** the lesson is completed in both trails
- **AND** completion is not limited to a single catalog path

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

### Requirement: Completing an already completed lesson is idempotent
Completing a lesson without a quiz that is already completed SHALL leave it completed and MUST NOT fail as a conflict.

#### Scenario: Second complete keeps the lesson completed
- **GIVEN** a lesson without a quiz that is already completed
- **WHEN** the learner completes that lesson again
- **THEN** the lesson remains completed
- **AND** the operation succeeds

### Requirement: Last activity is the catalog path of the opened lesson
When the learner opens a listed lesson, the system SHALL record last activity as that lesson's trail, course, module, and lesson identifiers.

#### Scenario: Opening records the path
- **GIVEN** a lesson listed under a catalog path
- **WHEN** the learner opens that lesson from that path
- **THEN** last activity is that catalog path

### Requirement: Completing a lesson does not replace last activity
Marking a lesson completed MUST NOT change last activity. Last activity SHALL remain the catalog path last recorded when a lesson was opened.

#### Scenario: Complete after opening another lesson
- **GIVEN** last activity is the catalog path of lesson B
- **WHEN** the learner completes lesson A without opening A again
- **THEN** last activity remains the catalog path of lesson B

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

### Requirement: Progress is empty until the learner acts
Until the learner opens a lesson, the system MUST NOT present a last activity. Until the learner completes a lesson, the system MUST NOT present that lesson as completed.

#### Scenario: Fresh store has no last activity
- **GIVEN** a local learner store with no recorded activity
- **WHEN** progress is read
- **THEN** there is no last activity
- **AND** no lesson is completed

### Requirement: Progress indicators count unique completed lessons
For each trail, course, and module, the system SHALL expose completed and total counts of unique lesson identifiers in that subtree.

#### Scenario: Shared lesson increments both trails
- **GIVEN** trail T1 lists lessons A and B
- **AND** trail T2 lists only lesson A
- **AND** neither lesson is completed
- **WHEN** the learner completes lesson A
- **THEN** T1 shows 1 completed of 2
- **AND** T2 shows 1 completed of 1

### Requirement: Learner progress is stored separately from educational content
The system MUST persist learner progress outside the versioned educational content package. Completing a lesson or recording last activity MUST NOT modify package files.

#### Scenario: Completing does not change the package
- **GIVEN** a loaded content package
- **WHEN** the learner completes a lesson
- **THEN** the versioned content package files are unchanged
- **AND** the completion is stored in the learner progress store

### Requirement: Completing an unknown lesson is a distinguishable failure
When the requested lesson identifier is not in the loaded package, completing it SHALL fail in a way distinguishable from a successful completion. The system MUST NOT record that identifier as completed.

#### Scenario: Unknown lesson is not completed
- **GIVEN** a loaded content package that does not contain identifier `unknown-lesson`
- **WHEN** the learner completes `unknown-lesson`
- **THEN** the system reports a failure
- **AND** `unknown-lesson` is not recorded as completed

### Requirement: Last activity requires a catalog path that lists the lesson
Recording last activity SHALL succeed only when the catalog lists that lesson under the given trail, course, and module. Otherwise the system SHALL fail distinguishably and MUST NOT replace existing last activity.

#### Scenario: Path that does not list the lesson is rejected
- **GIVEN** a catalog that does not list lesson A under trail T
- **WHEN** last activity is recorded as trail T with lesson A
- **THEN** the system reports a failure
- **AND** previous last activity is unchanged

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

### Requirement: Attempt history lists every attempt, newest first
The system SHALL expose the history of a quiz as all its recorded attempts ordered from newest to oldest. There SHALL be no limit on the number of attempts.

#### Scenario: Two attempts in reverse order
- **GIVEN** the learner submitted attempt 1 and then attempt 2 for a quiz
- **WHEN** the quiz history is read
- **THEN** it lists attempt 2 before attempt 1

### Requirement: Recorded scores are frozen at submission
A recorded attempt's score, pass outcome, and per-question correctness MUST NOT change when the quiz file later changes. When a recorded question no longer exists in the package, the history SHALL still show that answer and mark the question as removed.

#### Scenario: Removed question stays in history
- **GIVEN** an attempt that answered question q2
- **WHEN** q2 is removed from the quiz file and the application reloads
- **THEN** the attempt keeps its original score
- **AND** its q2 answer is marked as removed from the package

### Requirement: Passing a quiz completes its lesson
When an attempt passes, the system SHALL record the quiz's lesson as completed in the same operation that records the attempt. This completion MUST NOT change last activity and SHALL be idempotent.

#### Scenario: Passing completes the lesson
- **GIVEN** a lesson with a quiz that is not completed
- **WHEN** the learner submits a passing attempt
- **THEN** the lesson is completed
- **AND** last activity is unchanged

### Requirement: Failing a quiz never removes completion
A failing attempt MUST NOT complete the lesson and MUST NOT remove an existing completion.

#### Scenario: Failing after passing keeps completion
- **GIVEN** a lesson completed by a passing attempt
- **WHEN** the learner submits a failing attempt
- **THEN** the lesson remains completed

### Requirement: Manual completion of a lesson with a quiz is a distinguishable failure
Completing a lesson that references a quiz by any means other than a passing attempt SHALL fail in a way distinguishable from success and from an unknown lesson, and MUST NOT record anything.

#### Scenario: Manual complete is rejected
- **GIVEN** a lesson with a quiz that is not completed
- **WHEN** the learner completes that lesson directly
- **THEN** the system reports that a quiz is required
- **AND** the lesson is not completed

### Requirement: Lessons with quizzes expose a review state
For each quiz with at least one attempt, the system SHALL expose a state: perfect when any attempt answered all its questions correctly; passed with errors when no attempt is perfect but some attempt passed; failed when no attempt passed. A quiz with no attempts SHALL have no state.

#### Scenario: Best attempt defines the state
- **GIVEN** a three-question quiz with threshold 2
- **WHEN** the learner submits attempts scoring 1, then 3, then 2
- **THEN** the quiz state is perfect

#### Scenario: Passed with errors
- **GIVEN** a three-question quiz with threshold 2
- **WHEN** the learner submits an attempt scoring 2
- **THEN** the quiz state is passed with errors

### Requirement: Review list contains failed and passed-with-errors quizzes
The system SHALL expose the lessons to review as the lessons whose quiz state is failed or passed with errors, each with its state and best score. Lessons with a perfect quiz or with no attempts MUST NOT be in the list.

#### Scenario: Perfect quiz leaves the review list
- **GIVEN** a lesson whose quiz state is passed with errors
- **WHEN** the learner submits a perfect attempt
- **THEN** that lesson is no longer in the review list

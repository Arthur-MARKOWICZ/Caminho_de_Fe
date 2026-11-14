# Spec Delta

## ADDED Requirements

### Requirement: Quiz attempts persist on this device
Each valid quiz attempt SHALL be persisted on this device with its submission time, correct count, total, pass threshold, pass outcome, and the chosen option and correctness of each question, so that it remains after the application reloads.

#### Scenario: Attempt survives reload
- **GIVEN** a quiz with no attempts
- **WHEN** the learner submits a valid attempt
- **AND** the application reloads from the local learner store
- **THEN** that attempt is in the quiz history with the same score and per-question answers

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

## MODIFIED Requirements

### Requirement: Completing an already completed lesson is idempotent
Completing a lesson without a quiz that is already completed SHALL leave it completed and MUST NOT fail as a conflict.

#### Scenario: Second complete keeps the lesson completed
- **GIVEN** a lesson without a quiz that is already completed
- **WHEN** the learner completes that lesson again
- **THEN** the lesson remains completed
- **AND** the operation succeeds

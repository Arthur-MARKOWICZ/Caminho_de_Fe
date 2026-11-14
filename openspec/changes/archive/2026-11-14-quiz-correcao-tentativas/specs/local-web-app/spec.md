# Spec Delta

## MODIFIED Requirements

### Requirement: Learner marks a lesson completed with an explicit control
The local web app SHALL provide an explicit control on the lesson screen that marks that lesson completed, only for lessons without a quiz. Opening the lesson MUST NOT mark it completed.

#### Scenario: Button completes, opening does not
- **GIVEN** a listed lesson without a quiz that is not completed
- **WHEN** the learner opens that lesson
- **THEN** the lesson is not completed
- **AND** when the learner uses the complete control
- **THEN** the lesson is completed

## ADDED Requirements

### Requirement: Lesson with a quiz offers the quiz instead of manual completion
On the screen of a lesson that has a quiz, the local web app SHALL show a control that opens the quiz and MUST NOT show the manual complete control.

#### Scenario: Quiz control replaces complete control
- **GIVEN** a listed lesson with a quiz
- **WHEN** the learner opens that lesson
- **THEN** a control to take the quiz is visible
- **AND** no manual complete control is visible

### Requirement: Learner answers a quiz and submits it once
The quiz screen SHALL show every question with its options and allow submission only when every question has a chosen option.

#### Scenario: Submit waits for all answers
- **GIVEN** the quiz screen of a two-question quiz
- **WHEN** the learner has answered only the first question
- **THEN** submission is not available
- **AND** when the learner answers the second question
- **THEN** submission becomes available

### Requirement: Quiz screen shows the correction
After submission, the quiz screen SHALL show the score, and for each question whether it was correct, the correct option, and the explanation. When the attempt passes, it SHALL state that the lesson is completed; when it fails, it SHALL offer to try again.

#### Scenario: Failed attempt shows correction and retry
- **GIVEN** the quiz screen of a quiz without declared threshold
- **WHEN** the learner submits an attempt with one wrong answer
- **THEN** the score, the correct option, and the explanation of each question are shown
- **AND** a control to try again is shown
- **AND** the lesson is not shown as completed

### Requirement: Quiz screen shows attempt history
The quiz screen SHALL list previous attempts newest first with date and score, and SHALL let the learner see each attempt's per-question answers, marking questions that were removed from the package.

#### Scenario: History after two attempts
- **GIVEN** the learner submitted two attempts for a quiz
- **WHEN** the learner opens that quiz screen
- **THEN** both attempts are listed, newest first, with date and score

### Requirement: Catalog lists mark lessons to review
The module's lesson list and the lesson screen SHALL mark a lesson whose quiz state is failed or passed with errors, and MUST NOT mark lessons with a perfect quiz or without attempts.

#### Scenario: Passed-with-errors lesson is marked
- **GIVEN** a module listing a lesson whose quiz state is passed with errors
- **WHEN** the learner views that module
- **THEN** that lesson shows both the completed mark and the review mark

### Requirement: Review page lists lessons to review
The local web app SHALL provide a page, reachable from every screen, that lists the lessons to review with their state and best score, each with a control that opens its quiz. When there is nothing to review, the page SHALL say so.

#### Scenario: Review page opens the quiz
- **GIVEN** a lesson whose quiz state is failed
- **WHEN** the learner opens the review page
- **THEN** that lesson is listed as failed with its best score
- **AND** its control opens that lesson's quiz

#### Scenario: Empty review page
- **GIVEN** no quiz in state failed or passed with errors
- **WHEN** the learner opens the review page
- **THEN** the page states that there is nothing to review

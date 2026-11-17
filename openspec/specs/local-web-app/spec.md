# local-web-app Specification

## Purpose

TBD - Update Purpose after archive.

## Requirements

### Requirement: Learner marks a lesson completed with an explicit control
The local web app SHALL provide an explicit control on the lesson screen that marks that lesson completed, only for lessons without a quiz. Opening the lesson MUST NOT mark it completed.

#### Scenario: Button completes, opening does not
- **GIVEN** a listed lesson without a quiz that is not completed
- **WHEN** the learner opens that lesson
- **THEN** the lesson is not completed
- **AND** when the learner uses the complete control
- **THEN** the lesson is completed

### Requirement: Opening a lesson records last activity
When the learner opens a listed lesson from the catalog, the local web app SHALL record last activity as that catalog path.

#### Scenario: Opening a lesson stores the path
- **GIVEN** a lesson listed under a catalog path
- **WHEN** the learner opens that lesson from that path
- **THEN** last activity is that catalog path

### Requirement: Home offers resume without redirecting
When last activity exists, the home screen SHALL show a continue control that opens that catalog path. Opening the application MUST still show the trail list and MUST NOT redirect to last activity.

#### Scenario: Continue on home, trails remain
- **GIVEN** last activity is a listed lesson path
- **WHEN** the learner opens the application on the home screen
- **THEN** a continue control that leads to that path is visible
- **AND** trail titles remain visible
- **AND** the app does not navigate away from home by itself

### Requirement: Continue is absent when there is no last activity
When there is no last activity, the home screen MUST NOT show a continue control.

#### Scenario: Fresh visit has no continue
- **GIVEN** there is no last activity
- **WHEN** the learner opens the application on the home screen
- **THEN** no continue control is shown
- **AND** trail titles remain visible

### Requirement: Trail, course, and module lists show completion fractions
The local web app SHALL show, on each trail, course, and module listing, the completed-of-total fraction of unique lessons in that subtree, obtained from progress through the Content Runtime.

#### Scenario: Fractions appear on catalog cards
- **GIVEN** a trail that lists two lessons, one of which is completed
- **WHEN** the learner views the home screen
- **THEN** that trail shows 1 of 2
- **AND** when the learner views a module that lists those two lessons
- **THEN** that module shows 1 of 2

### Requirement: Completed lessons show a mark in the module list
The local web app SHALL mark a completed lesson in the module's lesson list and MUST NOT mark a lesson that is not completed.

#### Scenario: Check only on completed lesson
- **GIVEN** a module that lists two lessons
- **AND** only the second listed lesson is completed
- **WHEN** the learner views that module
- **THEN** the second lesson is shown as completed
- **AND** the first lesson is not shown as completed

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

### Requirement: Detail screens show the editorial block
The lesson, library entry, timeline event, and quiz screens SHALL show an editorial block. The block has the nature label (Doutrinária, Histórica, or Interpretativa), the references, the publication and review dates, and the editor when present. The editorial status SHALL NOT be shown.

#### Scenario: Lesson shows nature and dates
- **GIVEN** a lesson with `natureza: historica`, a publication date of 2026-05-01, and a review date of 2026-06-10
- **WHEN** the learner opens the lesson screen
- **THEN** the screen shows the label "Histórica" and both dates

#### Scenario: Draft status is not shown
- **GIVEN** a lesson whose editorial status is `draft`
- **WHEN** the learner opens the lesson screen
- **THEN** the screen shows its nature label and no draft or published indicator

#### Scenario: Missing revision fields are omitted
- **GIVEN** a timeline event with only `natureza`
- **WHEN** the learner opens the event screen
- **THEN** the screen shows the nature label and no empty date, editor, or references section

### Requirement: References are grouped by source kind
The editorial block SHALL list references grouped by kind in this order: Catecismo, Bíblia, Concílio, Magistério, Outras. Within a group, references keep the package order. A reference with a URL SHALL be a link that opens outside the app; a reference without a URL SHALL be plain text.

#### Scenario: Groups follow the source hierarchy
- **GIVEN** a lesson listing a `biblia` reference, then a `catecismo` reference
- **WHEN** the learner opens the lesson screen
- **THEN** the Catecismo group appears before the Bíblia group

#### Scenario: Reference with URL is a link
- **GIVEN** a reference with citation `§1213` and an https URL
- **WHEN** the learner opens the screen
- **THEN** `§1213` is a link to that URL that opens in a new tab

### Requirement: Glossary terms show a compact nature label
Each term in the glossary list SHALL show a compact nature label next to the term. When the term has references, they SHALL be available in a collapsed section that the learner can expand.

#### Scenario: Term shows its nature
- **GIVEN** a glossary term with `natureza: doutrinaria`
- **WHEN** the learner opens the glossary
- **THEN** the term shows the label "Doutrinária"

#### Scenario: References start collapsed
- **GIVEN** a glossary term with one reference
- **WHEN** the learner opens the glossary
- **THEN** the reference is hidden until the learner expands the term's references

### Requirement: Detail screens and glossary terms offer a favorite control
The lesson, library entry, and timeline event screens, and each term in the glossary list, SHALL show a control that favorites the item when it is not a favorite and unfavorites it when it is. The control SHALL expose its current state to assistive technologies and be operable by keyboard.

#### Scenario: Favoriting from the lesson screen
- **GIVEN** a lesson that is not a favorite
- **WHEN** the learner activates the favorite control on its screen
- **THEN** the control shows the lesson as a favorite
- **AND** the lesson appears on the favorites page

#### Scenario: Unfavoriting a glossary term
- **GIVEN** a glossary term that is a favorite
- **WHEN** the learner activates its favorite control in the glossary list
- **THEN** the control shows the term as not a favorite
- **AND** the term no longer appears on the favorites page

### Requirement: Favorites page lists favorites with links
The local web app SHALL provide a favorites page, reachable from every screen, that lists favorites newest first with their title and kind. Each available favorite SHALL open its item: lessons at their first catalog path, library entries and timeline events at their screens, and glossary terms at the term in the glossary. When there are no favorites, the page SHALL say so.

#### Scenario: Glossary favorite opens the term
- **GIVEN** a favorited glossary term
- **WHEN** the learner opens it from the favorites page
- **THEN** the glossary is shown with that term in view

#### Scenario: Empty favorites page
- **GIVEN** no favorites
- **WHEN** the learner opens the favorites page
- **THEN** the page states that there are no favorites

### Requirement: Unavailable favorites can be removed from the favorites page
The favorites page SHALL show a favorite whose item is no longer in the package as unavailable, without a link, and with a control that removes it.

#### Scenario: Removing an unavailable favorite
- **GIVEN** a favorite marked unavailable
- **WHEN** the learner activates its remove control
- **THEN** the favorite is no longer listed

### Requirement: Home shows level and XP
The home screen SHALL show the learner's level, total XP, and how much XP is missing to reach the next level, obtained from progress through the Content Runtime.

#### Scenario: After completing a lesson
- **GIVEN** an empty learner store
- **WHEN** the learner completes a lesson without a quiz and returns home
- **THEN** the home screen shows level 1, 30 XP, and 70 XP to the next level

### Requirement: Quiz result shows the XP earned
After submission, the quiz screen SHALL show the XP awarded by that submission, including when it is 0.

#### Scenario: First perfect attempt
- **GIVEN** a lesson with a quiz and no attempts
- **WHEN** the learner submits a perfect attempt
- **THEN** the result shows 130 XP earned

### Requirement: Gamification uses neutral language
The local web app SHALL present levels only as "Nível" followed by the number, and XP only as a measure of study progress. It MUST NOT name levels, XP, or favorites with religious titles or describe them as spiritual merit.

#### Scenario: Level label
- **GIVEN** a learner at level 3
- **WHEN** the home screen shows the level
- **THEN** it reads "Nível 3"

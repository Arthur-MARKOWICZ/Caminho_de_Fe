# android-learning Specification

## Purpose
Define o fluxo de estudo do aprendiz no app Android: navegar da trilha à lição, ler, fazer o quiz, revisar o que errou e acompanhar atividade e XP, com o mesmo comportamento da web.

## Requirements

### Requirement: Trail, course and module screens
The app SHALL show a trail screen listing its courses (or its modules when it has a single course), a course screen listing modules, and a module screen listing lessons. Each list SHALL show counts and completed/total lessons, mark the next lesson, and mark completed lessons. Unknown identifiers SHALL show a "não encontrada" screen with a way back to Início.

#### Scenario: Module lists lessons with status
- **GIVEN** a learner who completed the first of three lessons
- **WHEN** the module screen opens
- **THEN** the first lesson is marked "Concluída", the second "Próxima lição", and the header counts "3 lições · 1 concluída"

#### Scenario: Unknown trail
- **WHEN** a trail identifier is not in the catalog
- **THEN** a "Trilha não encontrada" screen with a link to Início appears

### Requirement: Lesson reading screen
The lesson screen SHALL render the lesson title, reading time, Markdown body, editorial block (nature, dates, references) and "Para aprofundar" items, with the previous and next lesson of the trail. While loading it SHALL show a skeleton and on failure the error state.

#### Scenario: Open a lesson
- **WHEN** the user opens a listed lesson
- **THEN** the title, reading time and body appear, with previous and next lesson links when they exist

#### Scenario: Lesson not in the catalog path
- **WHEN** the lesson id is not listed under the given trail, course and module
- **THEN** a "Lição não encontrada" screen appears

### Requirement: Last activity recorded when a lesson opens
When a signed-in learner opens a listed lesson, the app SHALL record it as the last activity and refresh progress, so Início shows "Continuar" for it. Visitors SHALL NOT trigger the call.

#### Scenario: Signed-in learner opens a lesson
- **GIVEN** a signed-in learner
- **WHEN** a lesson screen opens
- **THEN** the activity is saved and Início offers "Continuar" with that lesson

#### Scenario: Visitor opens a lesson
- **WHEN** a visitor opens a lesson
- **THEN** no activity request is sent

### Requirement: Manual lesson completion
For a lesson without a quiz the app SHALL show "Marcar como concluída" for signed-in learners, change to "✓ Concluída" once done, and show the sign-in invite to visitors. If the server says the lesson needs its quiz, the app SHALL show "Esta lição é concluída pela aprovação no quiz."

#### Scenario: Complete a lesson
- **GIVEN** a signed-in learner on a lesson without a quiz
- **WHEN** the learner taps "Marcar como concluída"
- **THEN** the lesson becomes "Concluída" and progress and XP refresh

#### Scenario: Visitor on a lesson
- **WHEN** a visitor views a lesson without a quiz
- **THEN** the sign-in invite replaces the completion button

### Requirement: Quiz one question at a time
For a lesson with a quiz the lesson screen SHALL offer "Fazer o quiz" (or "Refazer o quiz" after an attempt) with the question count and the best result. The quiz screen SHALL show one question per step with progress, the pass rule, and SHALL NOT let the learner skip an unanswered question. Submitting SHALL send every answer once.

#### Scenario: Answer in order
- **WHEN** the learner has not answered question 2
- **THEN** the app does not show question 3

#### Scenario: Submit answers
- **WHEN** the learner answers the last question and confirms
- **THEN** one attempt with all answers is sent and the result screen appears

#### Scenario: Lesson without a quiz
- **WHEN** the quiz route opens for a lesson with no quiz
- **THEN** "Esta lição não tem quiz." appears

### Requirement: Quiz result and correction
The result screen SHALL show correct/total, whether the learner passed, each question with the right option and its explanation, and actions: retry, next lesson (when passed) and back to the trail. Passing SHALL refresh progress so the lesson counts as completed.

#### Scenario: Passed
- **WHEN** the attempt passes
- **THEN** the screen says "Aprovado.", offers the next lesson and the lesson shows "Concluída"

#### Scenario: Failed
- **WHEN** the attempt does not pass
- **THEN** the screen says "Ainda não foi desta vez." and "Tentar de novo" starts from question 1 with no answers kept

### Requirement: Review tab
The Revisar tab SHALL show, for signed-in learners, the lessons whose quiz is failed or passed with errors, each linking to its lesson, plus the "Continuar" or next-lesson suggestion. With nothing to review it SHALL say "Quando você passar num quiz sem acertar tudo, a lição aparece aqui." Visitors SHALL see "Entre para acompanhar o que revisar."

#### Scenario: Learner with a lesson to review
- **GIVEN** a quiz passed with errors
- **WHEN** Revisar opens
- **THEN** that lesson is listed with its best result

#### Scenario: Visitor
- **WHEN** a visitor opens Revisar
- **THEN** the sign-in invite is shown

### Requirement: XP and level display
The app SHALL show the learner's level, total XP and progress to the next level on Início (as the web does), using the values the server returns, and SHALL NOT compute XP locally.

#### Scenario: Level card after a lesson
- **WHEN** a lesson is completed and progress refreshes
- **THEN** the level card shows the new XP and level from the server

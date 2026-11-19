# content-package Specification

## Purpose

Define o pacote de conteúdo educacional versionado no repositório — lições, catálogo e quizzes — e as regras que o tornam carregável.

## Requirements

### Requirement: Lesson may reference one quiz
A lesson SHALL reference at most one quiz by identifier. A lesson without a quiz reference SHALL remain valid.

#### Scenario: Lesson with and without quiz load together
- **GIVEN** a package with lesson A referencing quiz `qa`
- **AND** lesson B with no quiz reference
- **WHEN** the package is loaded
- **THEN** lesson A has quiz `qa`
- **AND** lesson B has no quiz

### Requirement: Quiz is a versioned package file
Each quiz SHALL be a versioned file in the package with a stable identifier, an optional pass threshold, and an ordered list of questions. Each question SHALL have a stable identifier, a type, a prompt, a correct answer, and an explanation; a multiple choice question SHALL also list its options with stable identifiers.

#### Scenario: Fixture quiz exposes its questions
- **GIVEN** a quiz file with a multiple choice question and a true/false question
- **WHEN** the package is loaded
- **THEN** the quiz exposes both questions in file order with their identifiers, prompts, and options

### Requirement: Inconsistent quiz package fails to load
Loading the package MUST fail when a lesson references a missing quiz, a quiz is not referenced by exactly one lesson, a question has an unknown type, a correct answer is not one of its options, identifiers repeat within a quiz or question, a multiple choice question has fewer than two options, or the pass threshold is outside 1 to the number of questions.

#### Scenario: Missing quiz reference fails
- **GIVEN** a lesson referencing quiz `missing`
- **AND** no quiz file with identifier `missing`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Threshold above question count fails
- **GIVEN** a quiz with two questions and pass threshold 3
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Unreferenced quiz fails
- **GIVEN** a quiz file that no lesson references
- **WHEN** the package is loaded
- **THEN** loading fails

### Requirement: Package without quizzes stays valid
A package with no quiz files and no quiz references SHALL load as before.

#### Scenario: Quiz-less package loads
- **GIVEN** a package with lessons and catalog but no quizzes directory
- **WHEN** the package is loaded
- **THEN** loading succeeds
- **AND** no lesson has a quiz

### Requirement: Repository package covers the MVP scope
The content package versioned in the repository SHALL contain the trails Introdução ao Catolicismo, História da Igreja, and Os sete sacramentos; between 30 and 50 lessons; at least 90 quiz questions in total; a library category of symbols with at least 6 entries; and a timeline with at least 15 events.

#### Scenario: Repository package meets the MVP scope
- **GIVEN** the content package in the repository
- **WHEN** the package is loaded
- **THEN** the catalog lists the three MVP trails
- **AND** the number of unique lessons is between 30 and 50
- **AND** the quizzes hold at least 90 questions in total
- **AND** the library has a symbols category with at least 6 entries
- **AND** the timeline has at least 15 events

#### Scenario: Missing MVP trail is detected
- **GIVEN** a copy of the repository package without the Sacramentos trail
- **WHEN** the scope check runs on it
- **THEN** the check fails naming the missing trail

### Requirement: Sacraments trail covers the seven sacraments
The Sacramentos trail SHALL include at least one lesson for each of Batismo, Confirmação, Eucaristia, Penitência e Reconciliação, Unção dos Enfermos, Ordem, and Matrimônio, organized by the classification of initiation, healing, and service of communion.

#### Scenario: Every sacrament has a lesson
- **GIVEN** the content package in the repository
- **WHEN** the learner opens the Sacramentos trail
- **THEN** each of the seven sacraments has at least one lesson in the trail

### Requirement: Every MVP lesson has a quiz
Every lesson in the repository package SHALL reference a quiz with at least two questions, so the learning loop trail, lesson, quiz, and progress is available for every lesson.

#### Scenario: Lesson without quiz is detected
- **GIVEN** a copy of the repository package where one lesson has no quiz
- **WHEN** the scope check runs on it
- **THEN** the check fails naming that lesson

#### Scenario: Full loop on a real lesson
- **GIVEN** the content package in the repository and an empty learner store
- **WHEN** the learner opens a lesson of an MVP trail and submits a passing quiz attempt
- **THEN** the lesson is completed
- **AND** the trail's progress shows one completed lesson

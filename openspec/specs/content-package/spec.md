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

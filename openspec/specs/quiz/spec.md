# quiz Specification

## Purpose

Define como um quiz do pacote é apresentado ao aprendiz e corrigido: tipos de pergunta aceitos, sigilo do gabarito antes do envio, validação do envio, resultado por pergunta com explicação e critério de aprovação.

## Requirements

### Requirement: Quiz supports multiple choice and true/false questions
A quiz SHALL support multiple choice questions with one correct option among two or more, and true/false questions. A true/false question SHALL be presented and answered as a choice between exactly two options, true and false.

#### Scenario: True/false is answered as a two-option choice
- **GIVEN** a quiz with a true/false question
- **WHEN** the learner opens the quiz
- **THEN** that question offers exactly the options true and false
- **AND** the learner answers it by choosing one of them

#### Scenario: Multiple choice offers the package options
- **GIVEN** a quiz with a multiple choice question that has three options
- **WHEN** the learner opens the quiz
- **THEN** that question offers those three options in package order

### Requirement: Answer key is not exposed before submission
Presenting a quiz MUST NOT reveal which option is correct nor the explanations. Correct answers and explanations SHALL be revealed only in the result of a submitted attempt.

#### Scenario: Opened quiz has no answer key
- **GIVEN** a quiz whose questions have correct answers and explanations
- **WHEN** the learner opens the quiz
- **THEN** the presented quiz contains prompts and options
- **AND** it contains no indication of the correct options
- **AND** it contains no explanations

### Requirement: An attempt answers every question exactly once
An attempt SHALL be submitted as a single submission containing exactly one chosen option for every question of the quiz. A submission that omits a question, repeats a question, names an unknown question, or names an option that does not belong to its question MUST be rejected distinguishably and MUST NOT be recorded.

#### Scenario: Missing answer is rejected
- **GIVEN** a quiz with questions q1 and q2
- **WHEN** the learner submits an attempt that answers only q1
- **THEN** the submission is rejected
- **AND** no attempt is recorded

#### Scenario: Foreign option is rejected
- **GIVEN** a quiz whose question q1 has options a and b
- **WHEN** the learner submits an attempt choosing option c for q1
- **THEN** the submission is rejected
- **AND** no attempt is recorded

### Requirement: Correction reports each question with its explanation
The result of a valid attempt SHALL state, for every question, the chosen option, the correct option, whether the answer is correct, and the question's explanation, regardless of whether the answer is correct.

#### Scenario: Wrong answer shows the correct option and explanation
- **GIVEN** a quiz question whose correct option is a
- **WHEN** the learner submits an attempt choosing b for that question
- **THEN** the result marks that question as incorrect
- **AND** the result shows that a was the correct option
- **AND** the result shows that question's explanation

#### Scenario: Right answer still shows the explanation
- **GIVEN** a quiz question whose correct option is a
- **WHEN** the learner submits an attempt choosing a for that question
- **THEN** the result marks that question as correct
- **AND** the result shows that question's explanation

### Requirement: Attempt score counts correct answers
The result of a valid attempt SHALL report the number of correct answers and the total number of questions in the quiz at submission time.

#### Scenario: Score of a partially correct attempt
- **GIVEN** a quiz with three questions
- **WHEN** the learner submits an attempt with two correct answers
- **THEN** the result reports 2 correct of 3

### Requirement: Passing requires the quiz threshold, defaulting to all questions
An attempt SHALL pass when its correct count is at least the quiz's pass threshold. When the quiz declares no threshold, the threshold SHALL be the total number of questions.

#### Scenario: Default threshold requires every answer
- **GIVEN** a quiz with three questions and no declared threshold
- **WHEN** the learner submits an attempt with two correct answers
- **THEN** the attempt does not pass

#### Scenario: Declared threshold allows errors
- **GIVEN** a quiz with three questions and a declared threshold of 2
- **WHEN** the learner submits an attempt with two correct answers
- **THEN** the attempt passes

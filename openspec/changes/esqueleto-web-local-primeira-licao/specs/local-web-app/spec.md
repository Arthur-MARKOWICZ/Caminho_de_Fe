# Spec Delta

## Purpose

Permite abrir o Caminhos da Fé no navegador em modo local, sem servidor remoto, e ler a primeira lição obtida pelo Content Runtime.

## ADDED Requirements

### Requirement: App opens locally without a remote backend
The learner SHALL be able to open Caminhos da Fé in a web browser on the local machine without depending on any remote backend or hosted service.

#### Scenario: Open the app on the local machine
- **GIVEN** the local application is running on the learner's machine
- **WHEN** the learner opens the application in the browser
- **THEN** the application loads successfully
- **AND** no remote backend is required for that load

### Requirement: First lesson is displayed in the browser
The local web app SHALL display the title and body of the lesson exposed by the Content Runtime so the learner can read it in the browser.

#### Scenario: Lesson from the runtime appears in the UI
- **GIVEN** the Content Runtime exposes a lesson with a title and a body
- **WHEN** the learner opens the application in the browser
- **THEN** the lesson title is visible
- **AND** the lesson body is visible as readable content (not as raw package file paths)

### Requirement: MVP stack is recorded in the repository
The repository SHALL record, in versioned documentation, that the MVP is a local web app and which language and framework it uses, so a contributor can start the app without guessing the stack.

#### Scenario: Contributor finds how to run the local app
- **GIVEN** a clone of the repository
- **WHEN** a contributor reads the versioned project documentation at the repository root
- **THEN** the documentation states that the MVP runs locally in the browser
- **AND** it names the language and framework chosen for the MVP

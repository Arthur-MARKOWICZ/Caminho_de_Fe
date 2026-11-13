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
- **GIVEN** the repository content fixture whose two trails both list `explorar-o-catalogo`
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

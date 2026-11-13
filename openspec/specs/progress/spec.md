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
When the learner marks a lesson completed, the system SHALL persist that completion on this device so it remains after the application reloads.

#### Scenario: Completion survives reload
- **GIVEN** a listed lesson that is not completed
- **WHEN** the learner completes that lesson
- **AND** the application reloads from the local learner store
- **THEN** that lesson is still completed

### Requirement: Completing an already completed lesson is idempotent
Completing a lesson that is already completed SHALL leave it completed and MUST NOT fail as a conflict.

#### Scenario: Second complete keeps the lesson completed
- **GIVEN** a lesson that is already completed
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
When last activity has been recorded, the system SHALL persist it on this device so it remains after the application reloads.

#### Scenario: Last activity survives reload
- **GIVEN** last activity is a catalog path
- **WHEN** the application reloads from the local learner store
- **THEN** last activity is still that catalog path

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

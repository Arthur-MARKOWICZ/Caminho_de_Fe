# Spec Delta

## ADDED Requirements

### Requirement: Runtime exposes the timeline from the package
The Content Runtime SHALL expose the timeline list in chronological order with derived date labels, and each event in full by identifier, from the loaded package. Requesting an unknown event SHALL fail distinguishably.

#### Scenario: Timeline fixture to ordered events
- **GIVEN** a package fixture whose timeline files, in file order, are an event in 1054, an approximate event in year -4, and an event from 1545 to 1563
- **WHEN** the application requests the timeline through the runtime
- **THEN** it receives the events in the order -4, 1054, 1545 with labels `c. 4 a.C.`, `1054`, and `1545–1563`
- **AND** requesting each listed identifier returns that event with its explanation

### Requirement: Timeline payloads stay content-only
Timeline documents MUST be educational content only and MUST NOT carry learner state. Reading them MUST NOT write to the learner store.

#### Scenario: Reading the timeline leaves progress unchanged
- **GIVEN** a learner store with recorded progress
- **WHEN** the application reads the timeline and an event
- **THEN** progress read afterward is unchanged

# Spec Delta

## ADDED Requirements

### Requirement: Runtime exposes the library from the package
The Content Runtime SHALL expose the library list with categories and entry summaries, and each entry in full by identifier, from the loaded package. Requesting an unknown entry SHALL fail distinguishably.

#### Scenario: Library fixture to retrievable entries
- **GIVEN** a package fixture with two categories and entries in each
- **WHEN** the application requests the library through the runtime
- **THEN** it receives both categories in package order and every entry summary
- **AND** requesting each listed identifier returns that entry with its body

### Requirement: Runtime exposes the glossary from the package
The Content Runtime SHALL expose every glossary term with its definition, in alphabetical order, from the loaded package.

#### Scenario: Glossary fixture to retrievable terms
- **GIVEN** a package fixture with three glossary terms
- **WHEN** the application requests the glossary through the runtime
- **THEN** it receives the three terms in alphabetical order with their definitions

### Requirement: Library and glossary payloads stay content-only
Library and glossary documents MUST be educational content only and MUST NOT carry learner state. Reading them MUST NOT write to the learner store.

#### Scenario: Reading the library leaves progress unchanged
- **GIVEN** a learner store with recorded progress
- **WHEN** the application reads the library, an entry, and the glossary
- **THEN** progress read afterward is unchanged

# Spec Delta

## MODIFIED Requirements

### Requirement: Runtime exposes progress fractions from catalog and completions
The Content Runtime SHALL expose, for each trail, course, and module in the loaded catalog, completed and total counts of unique lesson identifiers, derived from recorded completions.

#### Scenario: Fixture fractions after completing a shared lesson
- **GIVEN** the test content fixture whose two trails both list `explorar-o-catalogo`
- **AND** a local learner store with no completions
- **WHEN** the Content Runtime completes `explorar-o-catalogo`
- **THEN** the trail that lists two lessons shows 1 completed of 2
- **AND** the trail that lists one lesson shows 1 completed of 1

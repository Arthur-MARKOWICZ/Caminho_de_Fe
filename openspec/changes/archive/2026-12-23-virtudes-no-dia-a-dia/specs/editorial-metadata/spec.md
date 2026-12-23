# Spec Delta

## ADDED Requirements

### Requirement: Virtues follow the editorial rules
A virtue SHALL declare `natureza`, expose the editorial object when read by id, and, in the repository package, be `published` and name a `responsavelEditorial`, with the same validation and publication checks as other content.

#### Scenario: Virtue without nature fails
- **GIVEN** a virtue without `natureza`
- **WHEN** the package is loaded
- **THEN** loading fails naming the file

#### Scenario: Draft virtue is reported
- **GIVEN** a copy of the repository package where one virtue has no references
- **WHEN** the publication check runs
- **THEN** it fails naming that virtue

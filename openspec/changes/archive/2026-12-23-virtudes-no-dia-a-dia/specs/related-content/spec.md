# Spec Delta

## ADDED Requirements

### Requirement: A virtue declares related items
A virtue SHALL accept the same optional related items as other content, with the same resolution and failure rules. The relation is not mirrored, and a virtue is not itself a related-item target.

#### Scenario: Virtue points to a saint and a prayer
- **GIVEN** a virtue declaring `saint:sao-jose` then `prayer:pai-nosso`
- **WHEN** it is read
- **THEN** both are listed in that order with title and path

#### Scenario: Missing target fails
- **GIVEN** a virtue declaring `saint:inexistente`
- **WHEN** the package is loaded
- **THEN** loading fails as a broken reference on `relacionados` of that virtue

# Spec Delta

## ADDED Requirements

### Requirement: Glossary term has its own address
A web app SHALL expose each glossary term at `/glossario/<id>`, showing the glossary with that term open and in view. The legacy `/glossario#<id>` SHALL keep opening the same term, and favorites of glossary terms SHALL link to the new address.

#### Scenario: Term address opens the term
- **GIVEN** the glossary term `bispo`
- **WHEN** the learner opens `/glossario/bispo`
- **THEN** the glossary is shown with `Bispo` expanded and in view

#### Scenario: Legacy hash still opens the term
- **WHEN** the learner opens `/glossario#bispo`
- **THEN** the glossary is shown with `Bispo` expanded and in view

#### Scenario: Unknown term address
- **WHEN** the learner opens `/glossario/nao-existe`
- **THEN** the app shows the not-found screen

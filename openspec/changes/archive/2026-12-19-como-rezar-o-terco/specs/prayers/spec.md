# Spec Delta

## RENAMED Requirements
- FROM: `### Requirement: Repository package ships the seven traditional prayers`
- TO: `### Requirement: Repository package ships the traditional prayers`

## MODIFIED Requirements

### Requirement: Repository package ships the traditional prayers
The content package versioned in the repository SHALL contain the prayers `pai-nosso`, `ave-maria`, `gloria`, `credo`, `salve-rainha`, `ato-de-contricao`, `anjo-da-guarda`, and `sinal-da-cruz`. A check SHALL fail, naming each missing identifier, when one is absent. The last one exists so the Rosary guide reuses it, and its text SHALL be only the short Trinitarian formula "Em nome do Pai e do Filho e do Espírito Santo. Amém."

#### Scenario: Repository package has the seven prayers
- **GIVEN** the content package in the repository
- **WHEN** the prayer check runs
- **THEN** it passes
- **AND** the prayer list has those seven identifiers

#### Scenario: Repository package has the prayer of the Rosary guide
- **GIVEN** the content package in the repository
- **WHEN** the prayer check runs
- **THEN** the prayer list also has `sinal-da-cruz`

#### Scenario: Missing prayer is reported
- **GIVEN** a copy of the repository package without `salve-rainha`
- **WHEN** the prayer check runs on it
- **THEN** the check fails naming `salve-rainha`

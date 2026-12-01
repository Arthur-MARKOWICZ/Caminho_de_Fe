# glossary Specification

## Purpose
Define o glossário de termos católicos: cada termo com uma definição legível, consultado por inteiro em ordem alfabética para que o aprendiz tire dúvidas de vocabulário durante o estudo.

## Requirements

### Requirement: Glossary term has a readable definition
A glossary term SHALL have a stable identifier, the term as displayed, and a non-empty definition in Markdown. Glossary terms MUST NOT record completion or affect progress.

#### Scenario: Term exposes its definition
- **GIVEN** a package with term `eucaristia` displayed as `Eucaristia`
- **WHEN** the glossary is read
- **THEN** it contains `Eucaristia` with its Markdown definition

### Requirement: Glossary is read whole in alphabetical order
Reading the glossary SHALL return every term with its definition, ordered by the displayed term ignoring accents and letter case.

#### Scenario: Accented term sorts with its base letter
- **GIVEN** terms `Diácono`, `Ágape`, and `batismo`
- **WHEN** the glossary is read
- **THEN** the order is `Ágape`, `batismo`, `Diácono`

#### Scenario: Empty glossary reads as empty
- **GIVEN** a package with no glossary terms
- **WHEN** the glossary is read
- **THEN** it returns no terms without failing

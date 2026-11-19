# Spec Delta

## ADDED Requirements

### Requirement: Repository package is fully published
Every lesson, quiz, library entry, glossary term, and timeline event in the content package versioned in the repository SHALL have editorial status `published`. A check SHALL fail, naming each offending item, when any item is `draft`. Packages outside the repository, such as test fixtures, MAY still contain drafts.

#### Scenario: Fully published package passes
- **GIVEN** the content package in the repository
- **WHEN** the publication check runs
- **THEN** it passes
- **AND** every item exposes status `published`

#### Scenario: Draft item is reported
- **GIVEN** a copy of the repository package where one glossary term has no references
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that term

#### Scenario: Test fixture keeps drafts
- **GIVEN** a test fixture package whose items have only `natureza`
- **WHEN** the package is loaded
- **THEN** loading succeeds and the items are `draft`

### Requirement: Doctrinal content cites a primary source
Every repository item whose nature is `doutrinaria` SHALL list at least one reference of kind `catecismo`, `biblia`, `concilio`, or `magisterio`.

#### Scenario: Doctrinal lesson with only a secondary reference is reported
- **GIVEN** a copy of the repository package with a `doutrinaria` lesson whose only reference has `tipo: outra`
- **WHEN** the publication check runs on it
- **THEN** the check fails naming that lesson

## MODIFIED Requirements

### Requirement: Editorial status is derived
Each content item SHALL have a derived editorial status. The status is `published` when `classificacaoTematica`, `dataPublicacao`, and `dataUltimaRevisao` are all present and there is at least one reference; `responsavelEditorial` is optional and does not affect the status. Otherwise it is `draft`. A `draft` item SHALL still load and be served like any other.

#### Scenario: Complete item is published
- **GIVEN** a lesson with nature, one reference, editor, theme, publication date, and review date
- **WHEN** the lesson is retrieved
- **THEN** its editorial status is `published`

#### Scenario: Item without editor is published
- **GIVEN** a lesson with nature, one reference, theme, publication date, and review date, and no `responsavelEditorial`
- **WHEN** the lesson is retrieved
- **THEN** its editorial status is `published`
- **AND** it exposes no editor

#### Scenario: Missing reference keeps draft
- **GIVEN** a lesson with every revision field but no references
- **WHEN** the lesson is retrieved
- **THEN** its editorial status is `draft`

#### Scenario: Draft is still served
- **GIVEN** a lesson whose status is `draft`
- **WHEN** the lesson is requested by id
- **THEN** it is returned with its body and editorial data

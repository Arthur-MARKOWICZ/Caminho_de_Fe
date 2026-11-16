# Spec Delta

## ADDED Requirements

### Requirement: Detail screens show the editorial block
The lesson, library entry, timeline event, and quiz screens SHALL show an editorial block. The block has the nature label (Doutrinária, Histórica, or Interpretativa), the references, the publication and review dates, and the editor when present. The editorial status SHALL NOT be shown.

#### Scenario: Lesson shows nature and dates
- **GIVEN** a lesson with `natureza: historica`, a publication date of 2026-05-01, and a review date of 2026-06-10
- **WHEN** the learner opens the lesson screen
- **THEN** the screen shows the label "Histórica" and both dates

#### Scenario: Draft status is not shown
- **GIVEN** a lesson whose editorial status is `draft`
- **WHEN** the learner opens the lesson screen
- **THEN** the screen shows its nature label and no draft or published indicator

#### Scenario: Missing revision fields are omitted
- **GIVEN** a timeline event with only `natureza`
- **WHEN** the learner opens the event screen
- **THEN** the screen shows the nature label and no empty date, editor, or references section

### Requirement: References are grouped by source kind
The editorial block SHALL list references grouped by kind in this order: Catecismo, Bíblia, Concílio, Magistério, Outras. Within a group, references keep the package order. A reference with a URL SHALL be a link that opens outside the app; a reference without a URL SHALL be plain text.

#### Scenario: Groups follow the source hierarchy
- **GIVEN** a lesson listing a `biblia` reference, then a `catecismo` reference
- **WHEN** the learner opens the lesson screen
- **THEN** the Catecismo group appears before the Bíblia group

#### Scenario: Reference with URL is a link
- **GIVEN** a reference with citation `§1213` and an https URL
- **WHEN** the learner opens the screen
- **THEN** `§1213` is a link to that URL that opens in a new tab

### Requirement: Glossary terms show a compact nature label
Each term in the glossary list SHALL show a compact nature label next to the term. When the term has references, they SHALL be available in a collapsed section that the learner can expand.

#### Scenario: Term shows its nature
- **GIVEN** a glossary term with `natureza: doutrinaria`
- **WHEN** the learner opens the glossary
- **THEN** the term shows the label "Doutrinária"

#### Scenario: References start collapsed
- **GIVEN** a glossary term with one reference
- **WHEN** the learner opens the glossary
- **THEN** the reference is hidden until the learner expands the term's references

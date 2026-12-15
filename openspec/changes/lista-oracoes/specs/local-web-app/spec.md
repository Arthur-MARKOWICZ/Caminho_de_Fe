# Spec Delta

## ADDED Requirements

### Requirement: Prayers are reachable from every screen
The local web app SHALL offer, on every screen, navigation to the prayers page.

#### Scenario: Header link opens the prayers page
- **GIVEN** the learner is on a lesson screen
- **WHEN** the learner uses the "Orações" link
- **THEN** the prayers page opens

### Requirement: Prayers page lists the prayers
The prayers page SHALL list every prayer with its title and summary, in alphabetical order, each linking to its screen. When there are no prayers, the page SHALL say so.

#### Scenario: Page lists prayers alphabetically
- **GIVEN** prayers `Salve Rainha` and `Ave-Maria`
- **WHEN** the learner opens the prayers page
- **THEN** `Ave-Maria` is listed before `Salve Rainha`, each with its summary and a link

#### Scenario: Empty page says so
- **GIVEN** a package with no prayers
- **WHEN** the learner opens the prayers page
- **THEN** the page says there are no prayers yet

### Requirement: Prayer screen shows the prayer
Opening a prayer SHALL show its title and its Markdown body with the line breaks of the text kept, with a way back to the prayers page. The Latin text SHALL appear, marked as Latin, only when the prayer has one, and the origin only when it has one. An unknown prayer SHALL show a not-found message.

#### Scenario: Prayer opens from the list
- **GIVEN** the prayers page lists `pai-nosso`
- **WHEN** the learner opens it
- **THEN** the screen shows its title and its text, one verse per line

#### Scenario: Latin and origin appear only when present
- **GIVEN** a prayer with a Latin text and an origin, and another with neither
- **WHEN** the learner opens each
- **THEN** the first shows a block marked as Latin and a block with the origin
- **AND** the second shows neither block, with no empty heading

#### Scenario: Unknown prayer shows not-found
- **WHEN** the learner opens `/oracoes/nao-existe`
- **THEN** the screen shows a not-found message and a way back to the prayers page

## MODIFIED Requirements

### Requirement: Detail screens show the editorial block
The lesson, library entry, timeline event, prayer, and quiz screens SHALL show an editorial block. The block has the nature label (Doutrinária, Histórica, or Interpretativa), the references, the publication and review dates, and the editor when present. The editorial status SHALL NOT be shown.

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

#### Scenario: Prayer shows nature and references
- **GIVEN** a prayer with `natureza: doutrinaria` and a `biblia` reference
- **WHEN** the learner opens the prayer screen
- **THEN** the screen shows the label "Doutrinária" and the reference

### Requirement: Content pages offer a "Para aprofundar" block
The lesson page, the library entry page, the timeline event page, and the prayer page SHALL show a block titled "Para aprofundar" listing the related items of the content, each as a link to its page with its kind and title, in the order the content declares. The block MUST NOT appear when the content has no related items.

#### Scenario: Lesson shows its related items
- **GIVEN** a lesson related to term `eucaristia` and event `concilio-de-trento`
- **WHEN** the learner opens the lesson
- **THEN** the "Para aprofundar" block lists both, each linking to its page

#### Scenario: Page without related items shows no block
- **GIVEN** an event with no related items
- **WHEN** the learner opens the event
- **THEN** no "Para aprofundar" block is shown

#### Scenario: Related prayer links to its page
- **GIVEN** a lesson related to prayer `pai-nosso`
- **WHEN** the learner opens the lesson
- **THEN** the block lists the prayer as a link to `/oracoes/pai-nosso`

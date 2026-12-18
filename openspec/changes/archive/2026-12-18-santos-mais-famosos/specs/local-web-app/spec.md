# Spec Delta

## ADDED Requirements

### Requirement: Saints are reachable from every screen
The local web app SHALL offer, on every screen, navigation to the saints page.

#### Scenario: Header link opens the saints page
- **GIVEN** the learner is on a lesson screen
- **WHEN** the learner uses the "Santos" link
- **THEN** the saints page opens

### Requirement: Saints page lists the saints and filters by name
The saints page SHALL list every saint with its title and summary, in alphabetical order, each linking to its screen, and SHALL offer a text field that narrows the list by name ignoring accents and letter case. When there are no saints, the page SHALL say so, and when the filter matches none, it SHALL say that no saint was found.

#### Scenario: Page lists saints alphabetically
- **GIVEN** saints `Santo Antônio` and `Santa Clara`
- **WHEN** the learner opens the saints page
- **THEN** `Santa Clara` is listed before `Santo Antônio`, each with its summary and a link

#### Scenario: Filter narrows the list by name
- **GIVEN** saints `Santo Agostinho` and `Santa Clara`
- **WHEN** the learner types `agostinho` in the field
- **THEN** only `Santo Agostinho` is listed

#### Scenario: Filter ignores accents
- **GIVEN** the saint `Santo Antônio`
- **WHEN** the learner types `antonio`
- **THEN** `Santo Antônio` is listed

#### Scenario: Filter with no match says so
- **GIVEN** saints listed
- **WHEN** the learner types a name that matches none
- **THEN** the page says no saint was found and shows no saint

#### Scenario: Empty page says so
- **GIVEN** a package with no saints
- **WHEN** the learner opens the saints page
- **THEN** the page says there are no saints yet

### Requirement: Saint screen shows the saint
Opening a saint SHALL show its title, the epoch when present, what the saint is known for, the patronage when present, the Markdown life, and a way back to the saints page. The tradition SHALL appear in its own block, titled as tradition, only when the saint has one. The works SHALL appear as a list of title and what each is about, and the associated prayer with its name and what it is, each only when present. An unknown saint SHALL show a not-found message.

#### Scenario: Saint opens from the list
- **GIVEN** the saints page lists `santo-agostinho`
- **WHEN** the learner opens it
- **THEN** the screen shows its title, what it is known for, and its life

#### Scenario: Tradition is a separate block
- **GIVEN** a saint with a tradition
- **WHEN** the learner opens it
- **THEN** the tradition appears in a block of its own, apart from the life

#### Scenario: Works and prayer are described, never reproduced
- **GIVEN** a saint with a work and an associated prayer
- **WHEN** the learner opens it
- **THEN** the screen shows the work's title with what it is about, and the prayer's name with what it is
- **AND** no text of the work or of the prayer is shown

#### Scenario: Missing optional parts leave no empty heading
- **GIVEN** a saint with no epoch, no patronage, no tradition, no works and no prayer
- **WHEN** the learner opens it
- **THEN** the screen shows none of those headings

#### Scenario: Unknown saint shows not-found
- **WHEN** the learner opens `/santos/nao-existe`
- **THEN** the screen shows a not-found message and a way back to the saints page

## MODIFIED Requirements

### Requirement: Detail screens show the editorial block
The lesson, library entry, timeline event, prayer, saint, and quiz screens SHALL show an editorial block. The block has the nature label (Doutrinária, Histórica, or Interpretativa), the references, the publication and review dates, and the editor when present. The editorial status SHALL NOT be shown.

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

#### Scenario: Saint shows nature and references
- **GIVEN** a saint with `natureza: historica` and a `magisterio` reference
- **WHEN** the learner opens the saint screen
- **THEN** the screen shows the label "Histórica" and the reference

### Requirement: Content pages offer a "Para aprofundar" block
The lesson page, the library entry page, the timeline event page, the prayer page, and the saint page SHALL show a block titled "Para aprofundar" listing the related items of the content, each as a link to its page with its kind and title, in the order the content declares. The block MUST NOT appear when the content has no related items.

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

#### Scenario: Saint links to its prayer
- **GIVEN** a saint related to prayer `ave-maria`
- **WHEN** the learner opens the saint
- **THEN** the block lists the prayer as a link to `/oracoes/ave-maria`
- **AND** a lesson related to saint `santa-clara` lists it as a link to `/santos/santa-clara`

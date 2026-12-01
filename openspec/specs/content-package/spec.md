# content-package Specification

## Purpose

Define o pacote de conteúdo educacional versionado no repositório — lições, catálogo e quizzes — e as regras que o tornam carregável.

## Requirements

### Requirement: Lesson may reference one quiz
A lesson SHALL reference at most one quiz by identifier. A lesson without a quiz reference SHALL remain valid.

#### Scenario: Lesson with and without quiz load together
- **GIVEN** a package with lesson A referencing quiz `qa`
- **AND** lesson B with no quiz reference
- **WHEN** the package is loaded
- **THEN** lesson A has quiz `qa`
- **AND** lesson B has no quiz

### Requirement: Quiz is a versioned package file
Each quiz SHALL be a versioned file in the package with a stable identifier, an optional pass threshold, and an ordered list of questions. Each question SHALL have a stable identifier, a type, a prompt, a correct answer, and an explanation; a multiple choice question SHALL also list its options with stable identifiers.

#### Scenario: Fixture quiz exposes its questions
- **GIVEN** a quiz file with a multiple choice question and a true/false question
- **WHEN** the package is loaded
- **THEN** the quiz exposes both questions in file order with their identifiers, prompts, and options

### Requirement: Inconsistent quiz package fails to load
Loading the package MUST fail when a lesson references a missing quiz, a quiz is not referenced by exactly one lesson, a question has an unknown type, a correct answer is not one of its options, identifiers repeat within a quiz or question, a multiple choice question has fewer than two options, or the pass threshold is outside 1 to the number of questions.

#### Scenario: Missing quiz reference fails
- **GIVEN** a lesson referencing quiz `missing`
- **AND** no quiz file with identifier `missing`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Threshold above question count fails
- **GIVEN** a quiz with two questions and pass threshold 3
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Unreferenced quiz fails
- **GIVEN** a quiz file that no lesson references
- **WHEN** the package is loaded
- **THEN** loading fails

### Requirement: Package without quizzes stays valid
A package with no quiz files and no quiz references SHALL load as before.

#### Scenario: Quiz-less package loads
- **GIVEN** a package with lessons and catalog but no quizzes directory
- **WHEN** the package is loaded
- **THEN** loading succeeds
- **AND** no lesson has a quiz

### Requirement: Repository package covers the MVP scope
The content package versioned in the repository SHALL contain the trails Introdução ao Catolicismo, História da Igreja, and Os sete sacramentos; between 30 and 50 lessons; at least 90 quiz questions in total; a library category of symbols with at least 6 entries; and a timeline with at least 15 events.

#### Scenario: Repository package meets the MVP scope
- **GIVEN** the content package in the repository
- **WHEN** the package is loaded
- **THEN** the catalog lists the three MVP trails
- **AND** the number of unique lessons is between 30 and 50
- **AND** the quizzes hold at least 90 questions in total
- **AND** the library has a symbols category with at least 6 entries
- **AND** the timeline has at least 15 events

#### Scenario: Missing MVP trail is detected
- **GIVEN** a copy of the repository package without the Sacramentos trail
- **WHEN** the scope check runs on it
- **THEN** the check fails naming the missing trail

### Requirement: Sacraments trail covers the seven sacraments
The Sacramentos trail SHALL include at least one lesson for each of Batismo, Confirmação, Eucaristia, Penitência e Reconciliação, Unção dos Enfermos, Ordem, and Matrimônio, organized by the classification of initiation, healing, and service of communion.

#### Scenario: Every sacrament has a lesson
- **GIVEN** the content package in the repository
- **WHEN** the learner opens the Sacramentos trail
- **THEN** each of the seven sacraments has at least one lesson in the trail

### Requirement: Every MVP lesson has a quiz
Every lesson in the repository package SHALL reference a quiz with at least two questions, so the learning loop trail, lesson, quiz, and progress is available for every lesson.

#### Scenario: Lesson without quiz is detected
- **GIVEN** a copy of the repository package where one lesson has no quiz
- **WHEN** the scope check runs on it
- **THEN** the check fails naming that lesson

#### Scenario: Full loop on a real lesson
- **GIVEN** the content package in the repository and an empty learner store
- **WHEN** the learner opens a lesson of an MVP trail and submits a passing quiz attempt
- **THEN** the lesson is completed
- **AND** the trail's progress shows one completed lesson

### Requirement: Timeline events are versioned Markdown files
Each timeline event SHALL be a versioned Markdown file in the package's timeline directory, with front matter for identifier, title, summary, start year, optional end year, and optional approximate flag defaulting to false, and the explanation as the Markdown body. The file name without extension SHALL equal the identifier.

#### Scenario: Event file loads
- **GIVEN** a timeline file `concilio-de-trento.md` with identifier `concilio-de-trento`, a title, a summary, start year 1545, end year 1563, and a body
- **WHEN** the package is loaded
- **THEN** event `concilio-de-trento` is available with that date range and body as its explanation

#### Scenario: Approximate flag defaults to false
- **GIVEN** a timeline file with start year 313 and no approximate flag
- **WHEN** the package is loaded
- **THEN** the event is not approximate

### Requirement: Inconsistent timeline fails to load
Loading MUST fail when a timeline event has an empty required field or body, a start year of zero, an end year of zero or earlier than its start year, or an identifier differing from its file name. Because the timeline directory is flat, identifiers are unique as file names are.

#### Scenario: Year zero fails
- **GIVEN** a timeline event with start year 0
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: End year before start year fails
- **GIVEN** a timeline event with start year 1563 and end year 1545
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: File name differing from identifier fails
- **GIVEN** a timeline file `trento.md` whose identifier is `concilio-de-trento`
- **WHEN** the package is loaded
- **THEN** loading fails

### Requirement: Package without timeline stays valid
A package without a timeline directory SHALL load as before, with an empty timeline.

#### Scenario: Package without timeline loads
- **GIVEN** a package with lessons and catalog but no timeline directory
- **WHEN** the package is loaded
- **THEN** loading succeeds
- **AND** the timeline is empty

### Requirement: Library entries are versioned Markdown files
Each library entry SHALL be a versioned Markdown file in the package's library directory, with front matter for identifier, title, category, and summary, and the entry body as Markdown. Files in subdirectories SHALL load like files at the top level, and subdirectories SHALL carry no meaning. The file name without extension SHALL equal the identifier.

#### Scenario: Entry in a subdirectory loads
- **GIVEN** a library file `simbolos/cruz.md` with identifier `cruz`, a category, a summary, and a body
- **WHEN** the package is loaded
- **THEN** entry `cruz` is available with that category, summary, and body

### Requirement: Library categories are declared in one file
The package SHALL declare library categories in a single versioned file in the library directory, as an ordered list of identifier and title.

#### Scenario: Declared categories load in order
- **GIVEN** a categories file listing `simbolos` then `liturgia`, each with a title
- **WHEN** the package is loaded
- **THEN** the library categories are `simbolos` then `liturgia`

### Requirement: Glossary terms are versioned Markdown files
Each glossary term SHALL be a versioned Markdown file in the package's glossary directory, with front matter for identifier and displayed term, and the definition as the Markdown body. The file name without extension SHALL equal the identifier.

#### Scenario: Term file loads
- **GIVEN** a glossary file `eucaristia.md` with identifier `eucaristia`, term `Eucaristia`, and a body
- **WHEN** the package is loaded
- **THEN** term `eucaristia` is available with that body as its definition

### Requirement: Inconsistent library or glossary fails to load
Loading MUST fail when a library entry or glossary term has an empty required field or body, its identifier differs from its file name, an identifier repeats within the library or within the glossary, a category identifier repeats, an entry names an undeclared category, or entries exist without a categories file.

#### Scenario: Unknown category fails
- **GIVEN** a library entry with category `devocoes`
- **AND** a categories file that does not declare `devocoes`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: File name differing from identifier fails
- **GIVEN** a glossary file `diacono.md` whose identifier is `diacono-permanente`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Duplicate entry identifier across subdirectories fails
- **GIVEN** library files `simbolos/cruz.md` and `liturgia/cruz.md`, both with identifier `cruz`
- **WHEN** the package is loaded
- **THEN** loading fails

### Requirement: Package without library or glossary stays valid
A package without a library directory or without a glossary directory SHALL load as before, with an empty library or an empty glossary.

#### Scenario: Package with only lessons and catalog loads
- **GIVEN** a package with lessons and catalog but no library or glossary directory
- **WHEN** the package is loaded
- **THEN** loading succeeds
- **AND** the library and glossary are empty

### Requirement: Package contains at least one versioned lesson
The content package SHALL include at least one lesson stored as versioned files in the repository, without requiring an online CMS.

#### Scenario: Fixture lesson exists in the repository
- **GIVEN** a clone of the repository
- **WHEN** the content package is inspected
- **THEN** at least one lesson is present as versioned files
- **AND** that lesson can be edited by changing those files

### Requirement: Lesson has identity, title, and Markdown body
Each lesson in the package SHALL provide a stable identifier, a human-readable title, and a Markdown body that is the source of truth for the text the learner reads.

#### Scenario: Fixture lesson exposes the fields needed to display it
- **GIVEN** the fixture lesson in the content package
- **WHEN** the lesson is read from the package
- **THEN** it has a stable identifier
- **AND** it has a non-empty title
- **AND** it has a non-empty Markdown body

### Requirement: Package subset for this change stays at one lesson
The content package for this change MUST be valid with a single lesson and MUST NOT require trails, courses, modules, quizzes, glossary, timeline, or library entries in order to load that lesson.

#### Scenario: Single-lesson package is sufficient
- **GIVEN** a content package that contains only the fixture lesson
- **WHEN** the package is used as the source of truth
- **THEN** the fixture lesson remains available
- **AND** missing catalog, quiz, or library files do not make the lesson unloadable

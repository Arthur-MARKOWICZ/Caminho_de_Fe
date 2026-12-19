# devotions Specification

## Purpose
Define the devotion as a content kind: a form of prayer described as data (opening, a decade repeated per mystery, closing, groups of mysteries tied to weekdays) that reuses the prayers of the package, listed and read through the runtime and the HTTP API, with the Rosary as the first devotion.

## Requirements

### Requirement: Devotion is study material outside trails
A devotion SHALL have a stable identifier, a title, a short summary, and a Markdown body that explains the devotion. A devotion MUST NOT need a place in the catalog, MUST NOT have a quiz, and MUST NOT record completion, give XP or affect progress.

#### Scenario: Devotion exists without catalog or progress
- **GIVEN** a package with a devotion `terco` that no trail lists
- **WHEN** the learner reads `terco`
- **THEN** its title, summary, and body are available
- **AND** progress is unchanged

### Requirement: Steps reuse prayers by identifier
A devotion SHALL declare its form in three lists of steps: `abertura`, `dezena` and `encerramento`. A step SHALL either name a prayer by identifier, with an optional number of repetitions (default one), or carry an `instrucao` text in the project's own words. The runtime SHALL return, for each prayer step, the prayer's identifier, title, and text from the prayers kind, and the package MUST NOT repeat that text in the devotion.

#### Scenario: Prayer step is resolved from the prayers kind
- **GIVEN** a devotion whose `dezena` has a step with prayer `ave-maria` repeated 10 times
- **WHEN** the devotion is read
- **THEN** that step carries the title and text of the prayer `ave-maria` and the count 10

#### Scenario: Instruction step needs no prayer
- **GIVEN** a step with only an `instrucao`
- **WHEN** the devotion is read
- **THEN** the step exposes that instruction and no prayer

#### Scenario: Unknown prayer fails to load
- **GIVEN** a devotion with a step naming prayer `inexistente`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the file and the prayer

#### Scenario: Step with neither prayer nor instruction fails
- **GIVEN** a step with no prayer and no `instrucao`
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the file

### Requirement: Groups of mysteries are tied to weekdays
A devotion MAY declare `grupos`, a list in which each group has an identifier, a name, `dias` (weekday numbers, 0 for Sunday to 6 for Saturday) and `misterios`, a list in which each mystery has a title and a Bible reference. A weekday MUST NOT belong to two groups of the same devotion. The package MUST NOT carry the text of the Bible passage or of an official meditation, and a mystery has no meditation text of its own. A devotion without groups is valid.

#### Scenario: Groups are exposed in file order with their weekdays
- **GIVEN** a devotion with the groups `gozosos` (Monday, Saturday) and `luminosos` (Thursday)
- **WHEN** the devotion is read
- **THEN** the groups are in file order, each with its weekdays and its mysteries in file order

#### Scenario: Weekday in two groups fails
- **GIVEN** two groups that both list Sunday
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the file

#### Scenario: Mystery without reference fails
- **GIVEN** a mystery whose `referencia` is empty
- **WHEN** the package is loaded
- **THEN** loading fails with an error that names the file

#### Scenario: Devotion without groups stays valid
- **GIVEN** a devotion with steps and no `grupos`
- **WHEN** the package is loaded and the devotion is read
- **THEN** loading succeeds
- **AND** the devotion exposes an empty list of groups

### Requirement: Devotions are versioned Markdown files
Each devotion SHALL be a versioned Markdown file in the package's `devotions` directory, with front matter for identifier, title, summary, the three step lists, the optional groups, the editorial keys, and the explanation as the body. The file name without extension SHALL equal the identifier, which is also the last part of the devotion's page address.

#### Scenario: Devotion file loads
- **GIVEN** a file `devotions/terco.md` with identifier `terco`, a title, a summary, steps, and a body
- **WHEN** the package is loaded
- **THEN** devotion `terco` is available with those values

### Requirement: Inconsistent devotion fails to load
Loading MUST fail, naming the file, when a devotion has an empty identifier, title, summary, or body, when its identifier differs from its file name, when an identifier repeats among devotions, or when its `dezena` is empty and it declares groups.

#### Scenario: File name differing from identifier fails
- **GIVEN** a file `devotions/terco.md` whose identifier is `rosario`
- **WHEN** the package is loaded
- **THEN** loading fails

#### Scenario: Reload keeps the previous content on failure
- **GIVEN** a running runtime
- **WHEN** a reload finds a devotion with an empty summary
- **THEN** the reload fails
- **AND** the runtime keeps serving the previous content

### Requirement: Package without devotions stays valid
A package without a `devotions` directory SHALL load as before, with an empty devotion list.

#### Scenario: Package with only lessons loads
- **GIVEN** a package with lessons and a catalog but no `devotions` directory
- **WHEN** the package is loaded
- **THEN** loading succeeds
- **AND** the devotion list is empty

### Requirement: Devotion list summarizes every devotion in alphabetical order
The devotion list SHALL include every devotion with its identifier, title, summary, and nature, and MUST NOT include the body, the steps, or the groups. Devotions SHALL be ordered by title ignoring accents and letter case.

#### Scenario: Empty list reads as empty
- **GIVEN** a package with no devotions
- **WHEN** the devotion list is read
- **THEN** it returns no devotions without failing

### Requirement: Devotion is read in full by identifier
Reading a devotion by identifier SHALL return its title, summary, body, the three lists of steps with prayers resolved, the groups, and the editorial object. Reading an unknown identifier SHALL fail distinguishably from other errors, and over HTTP SHALL answer 404 with the code `devotion_not_found`. The service SHALL NOT choose the group of the day: the client does, from the weekdays of the groups.

#### Scenario: Devotion read in full
- **GIVEN** the repository package
- **WHEN** a client requests `GET /api/v1/devotions/terco`
- **THEN** the response has the opening, decade and closing steps, four groups, and the editorial object

#### Scenario: Unknown devotion fails distinguishably
- **GIVEN** a package with no devotion `inexistente`
- **WHEN** a client requests `GET /api/v1/devotions/inexistente`
- **THEN** the status is 404
- **AND** the code is `devotion_not_found`

### Requirement: The Rosary ships in the repository package
The content package versioned in the repository SHALL contain the devotion `terco` with the groups `gozosos` (Monday, Saturday), `luminosos` (Thursday), `dolorosos` (Tuesday, Friday) and `gloriosos` (Wednesday, Sunday), five mysteries each, every mystery with a Bible reference, and the devotion with at least one reference, status `published` and a named editorial responsible. A check SHALL fail, naming what is missing, when one of these is absent.

#### Scenario: Repository package has the Rosary
- **GIVEN** the content package in the repository
- **WHEN** the devotion check runs
- **THEN** it passes
- **AND** every weekday from 0 to 6 belongs to exactly one group of `terco`

#### Scenario: Missing group is reported
- **GIVEN** a copy of the repository package where `terco` has no group `luminosos`
- **WHEN** the devotion check runs on it
- **THEN** the check fails naming `luminosos`

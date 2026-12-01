# Spec Delta

## ADDED Requirements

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

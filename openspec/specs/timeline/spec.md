# timeline Specification

## Purpose
Define a linha do tempo histórica: acontecimentos com data tipada e explicação, listados em ordem cronológica para que o aprendiz situe a história da Igreja no tempo e leia cada evento por inteiro.

## Requirements

### Requirement: Timeline event has a typed date and an explanation
A timeline event SHALL have a stable identifier, a title, a short summary, a start year, an optional end year, an approximate flag, and a non-empty Markdown explanation. Negative years SHALL mean years before Christ. Timeline events MUST NOT need a place in the catalog and MUST NOT record completion or affect progress.

#### Scenario: Event exists without catalog or progress
- **GIVEN** a package with event `edito-de-milao` in year 313 that no trail lists
- **WHEN** the learner reads `edito-de-milao`
- **THEN** its title, summary, year, and explanation are available
- **AND** progress is unchanged

### Requirement: Timeline list is in chronological order
The timeline list SHALL include every event with its identifier, title, summary, start year, end year when present, approximate flag, and date label, and MUST NOT include the explanation. Events SHALL be ordered by start year, then by end year with single-year events before ranges, then by identifier.

#### Scenario: Events sort across the era boundary
- **GIVEN** events in years 1054, -4, and 313, in that file order
- **WHEN** the timeline is listed
- **THEN** the order is -4, 313, 1054
- **AND** no event in the list carries its explanation

#### Scenario: Single-year event precedes a range starting the same year
- **GIVEN** event `a` from 1545 to 1563 and event `b` in 1545 only
- **WHEN** the timeline is listed
- **THEN** `b` comes before `a`

#### Scenario: Empty timeline lists as empty
- **GIVEN** a package with no timeline events
- **WHEN** the timeline is listed
- **THEN** it returns no events without failing

### Requirement: Event date label is derived from its date fields
Each event SHALL carry a date label derived from its start year, end year, and approximate flag, never authored as free text. Approximate dates SHALL be prefixed with `c.`. Years before Christ SHALL be marked `a.C.`; a range crossing the era boundary SHALL mark both ends, with `d.C.` on the later one. Ranges SHALL use an en dash.

#### Scenario: Labels for each date shape
- **WHEN** events are listed with these date fields
- **THEN** their labels are:
  | start | end | approximate | label |
  | 313 | — | no | `313` |
  | 30 | — | yes | `c. 30` |
  | 1545 | 1563 | no | `1545–1563` |
  | -4 | — | yes | `c. 4 a.C.` |
  | -63 | -37 | no | `63–37 a.C.` |
  | -4 | 30 | no | `4 a.C.–30 d.C.` |

### Requirement: Event is read in full by identifier
Reading an event by identifier SHALL return its list fields plus its Markdown explanation. Reading an unknown identifier SHALL fail distinguishably from other errors.

#### Scenario: Unknown event fails distinguishably
- **GIVEN** a package with no event `inexistente`
- **WHEN** event `inexistente` is requested
- **THEN** the request fails as event not found

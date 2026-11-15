# Spec Delta

## ADDED Requirements

### Requirement: Timeline is reachable from every screen
The local web app SHALL offer, on every screen, navigation to the timeline page.

#### Scenario: Header link opens the timeline
- **GIVEN** the learner is on a lesson screen
- **WHEN** the learner uses the timeline link
- **THEN** the timeline page opens

### Requirement: Timeline page groups events by century
The timeline page SHALL list events in the order the runtime provides, each with its date label, title, and summary, grouped under a heading per century of the event's start year. Centuries before Christ SHALL be labelled as such. When there are no events, the page SHALL say so.

#### Scenario: Events appear under their century
- **GIVEN** events in years -4, 313, 325, and 1054
- **WHEN** the learner opens the timeline page
- **THEN** the headings are, in order, century I a.C., century IV, and century XI
- **AND** the events from 313 and 325 both appear under century IV

#### Scenario: Century boundaries
- **WHEN** the century of a start year is computed
- **THEN** year 100 is century I, year 101 is century II, year -1 is century I a.C., and year -100 is century I a.C.

### Requirement: Timeline event screen shows the explanation
Opening an event from the timeline SHALL show its title, date label, and Markdown explanation rendered as readable text, with a way back to the timeline. An unknown event SHALL show a not-found message.

#### Scenario: Event opens from the list
- **GIVEN** the timeline page lists event `edito-de-milao`
- **WHEN** the learner opens it
- **THEN** the event screen shows its title, date label, and rendered explanation

#### Scenario: Unknown event shows not found
- **WHEN** the learner opens the event screen for an unknown identifier
- **THEN** the screen states that the event was not found

# Spec Delta

## ADDED Requirements

### Requirement: Devotions page and guided screen
The web app SHALL offer the page `/devocoes`, an alphabetical list of devotions with title and summary and loading, error and empty states, and the page `/devocoes/:devotionId`, showing the explanation, the editorial block and "Para aprofundar", with a header link "Devoções". The page MUST NOT offer a favorite toggle, "Reportar um problema", XP or progress.

#### Scenario: List opens a devotion
- **GIVEN** the devotion `terco` published
- **WHEN** the learner opens `/devocoes` and chooses it
- **THEN** the devotion page shows its title, explanation and editorial block

#### Scenario: Unknown devotion shows not-found
- **WHEN** the learner opens `/devocoes/inexistente`
- **THEN** a not-found message with a link back to the list is shown

### Requirement: Guided screen walks the devotion step by step
The devotion page SHALL offer a guide that shows one step at a time: the prayer text or instruction, the position (for example "Dezena 2 de 5, Ave-Maria 4 de 10"), and "Avançar" and "Voltar" controls. The guide SHALL start on the opening, run the decade once per mystery of the chosen group showing the mystery title and Bible reference, then the closing. "Voltar" on the first step and "Avançar" on the last SHALL be disabled, and the end SHALL offer to start again.

#### Scenario: Advance through a decade
- **GIVEN** the guide on the first step of a decade of the Rosary
- **WHEN** the learner advances ten times past the Ave-Marias
- **THEN** the guide shows the glory prayer, then the next mystery with its title and Bible reference

#### Scenario: Go back
- **GIVEN** the guide on the second step
- **WHEN** the learner chooses "Voltar"
- **THEN** the first step is shown and "Voltar" becomes disabled

#### Scenario: End offers a restart
- **GIVEN** the guide on the last step
- **WHEN** the learner looks at the controls
- **THEN** "Avançar" is disabled and "Recomeçar" is offered

### Requirement: Mystery group follows the weekday with a choice
When a devotion has groups, the guide SHALL preselect the group whose weekdays include today's weekday in the learner's time zone, and SHALL let the learner choose any other group before and during the guide. Changing the group SHALL restart the decade list from the opening.

#### Scenario: Group of the day is preselected
- **GIVEN** the Rosary and today is Thursday
- **WHEN** the guide opens
- **THEN** the group `luminosos` is selected

#### Scenario: Learner chooses another group
- **GIVEN** the guide with `luminosos` selected
- **WHEN** the learner chooses `dolorosos`
- **THEN** the guide restarts at the opening and its decades use the sorrowful mysteries

### Requirement: Guide is usable on a phone and by assistive technology
The guide SHALL work at 360 px width without horizontal scroll, keep "Avançar" and "Voltar" reachable with the thumb, be operable by keyboard alone, announce the position and the current step to screen readers when it changes, and keep contrast in light and dark mode. Nothing SHALL be stored: leaving the page loses the position.

#### Scenario: Keyboard-only use
- **GIVEN** the guide and no pointer
- **WHEN** the learner focuses "Avançar" and presses Enter
- **THEN** the next step is shown
- **AND** the new position is announced to a screen reader

### Requirement: Tab icon matches the app icon with PNG fallbacks
The web app SHALL use the same drawing as the Android launcher icon for the tab icon, and SHALL declare, besides `favicon.svg`, PNG versions of that drawing (32 px and a 180 px touch icon) for browsers that ignore SVG favicons.

#### Scenario: Head declares the icons
- **WHEN** a client requests `/`
- **THEN** the HTML declares `favicon.svg`, a 32 px PNG and a 180 px touch icon
- **AND** each file exists and is served

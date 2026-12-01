# Spec Delta

## ADDED Requirements

### Requirement: A failing screen shows a recoverable error instead of a blank page
When a screen throws while rendering, the app SHALL show an error message in Portuguese with a "Tentar de novo" control instead of a blank page, and SHALL clear the error when the learner navigates to another route.

#### Scenario: A screen throws while rendering
- **WHEN** the screen of the current route throws while rendering
- **THEN** the app shows the error message with a "Tentar de novo" control
- **AND** the site header stays usable

#### Scenario: Navigating away clears the error
- **GIVEN** the error message is showing
- **WHEN** the learner follows a link to another route
- **THEN** the new route renders normally

### Requirement: Failed loads explain the failure in Portuguese and retry a limited number of times
When a request for screen data fails, the app SHALL retry a limited number of times except on 4xx answers, then show a Portuguese message that tells network failure, rate limiting (429), and server failure (5xx) apart, with a "Tentar de novo" control.

#### Scenario: The API answers 500
- **WHEN** a screen loads data and the API answers 500
- **THEN** the app retries a limited number of times
- **AND** then shows the server-failure message with a "Tentar de novo" control

#### Scenario: The API answers 429
- **WHEN** a screen loads data and the API answers 429
- **THEN** the app shows the rate-limit message without retrying

#### Scenario: The connection is down
- **WHEN** a screen loads data and the request cannot reach the server
- **THEN** the app shows the network-failure message with a "Tentar de novo" control

### Requirement: A stale asset after a deploy reloads the page once
When a code chunk fails to load because the deploy replaced its file, the app SHALL reload the page once; if the load fails again, it SHALL show the error message instead of reloading again.

#### Scenario: First chunk failure reloads
- **WHEN** a lazily loaded screen fails to load its code chunk
- **THEN** the page reloads once

#### Scenario: Second chunk failure shows the error
- **GIVEN** the page already reloaded once for a chunk failure
- **WHEN** the chunk fails to load again
- **THEN** the app shows the error message with a "Tentar de novo" control and does not reload again

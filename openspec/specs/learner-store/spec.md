# learner-store Specification

## Purpose
Define onde e como o progresso do aprendiz (conclusões, última atividade, tentativas de quiz, favoritos e XP) é guardado: um banco PostgreSQL indicado por configuração, preparado na partida e separado do pacote editorial.

## Requirements

### Requirement: Learner store is a PostgreSQL database selected by a connection URL
The system SHALL keep learner progress in the PostgreSQL database identified by a connection URL given at startup, either as a command-line option or as the `DATABASE_URL` environment variable, with the option taking precedence. The system MUST NOT keep learner progress in a local file database.

#### Scenario: Server uses the configured database
- **GIVEN** a reachable PostgreSQL database and its connection URL in `DATABASE_URL`
- **WHEN** the server starts and the learner completes a lesson
- **THEN** the completion is stored in that database

#### Scenario: Command-line option overrides the environment
- **GIVEN** `DATABASE_URL` pointing to database A and the command-line option pointing to database B
- **WHEN** the server starts
- **THEN** learner progress is read from and written to database B

### Requirement: Server refuses to start without a usable learner store
When no connection URL is configured, or the database cannot be reached or migrated, the server SHALL exit with a non-zero status and an error message naming the problem, before accepting any HTTP request.

#### Scenario: No connection URL
- **GIVEN** no connection URL in the option or the environment
- **WHEN** the server starts
- **THEN** it exits with a non-zero status
- **AND** the message says the database URL is missing

#### Scenario: Unreachable database
- **GIVEN** a connection URL for a database that is not accepting connections
- **WHEN** the server starts
- **THEN** it exits with a non-zero status without serving HTTP
- **AND** the message identifies the connection failure without printing the password

### Requirement: Learner store schema is brought up to date at startup
At startup the system SHALL apply every pending schema migration to the learner store before serving requests, and applying migrations to an up-to-date store MUST change nothing.

#### Scenario: Empty database is prepared
- **GIVEN** an empty PostgreSQL database
- **WHEN** the server starts against it
- **THEN** the learner store is ready and progress reports no completions, no last activity, no favorites and 0 XP

#### Scenario: Restart keeps existing progress
- **GIVEN** a learner store with recorded completions, attempts, favorites and XP
- **WHEN** the server is restarted against the same database
- **THEN** the same progress, attempts, favorites and XP are exposed

### Requirement: Concurrent connections to the learner store are bounded
The system SHALL limit the number of simultaneous connections it opens to the learner store to a configured maximum, with a default suitable for a small shared server.

#### Scenario: Connections stay under the limit
- **GIVEN** a configured maximum of N connections
- **WHEN** more than N requests that touch learner progress are served at the same time
- **THEN** the server never holds more than N open connections to the database
- **AND** every request is eventually answered

### Requirement: Moving the learner store does not change the HTTP API
Changing the learner store to PostgreSQL MUST NOT change any HTTP route, request or response body, status code, error code, or timestamp format (RFC 3339 in UTC) observed by API clients.

#### Scenario: Recorded times keep their format
- **GIVEN** a lesson completed and a quiz attempt submitted
- **WHEN** the client reads progress and the attempt history
- **THEN** every timestamp is an RFC 3339 string in UTC, as before the change

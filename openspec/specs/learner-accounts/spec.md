# learner-accounts Specification

## Purpose
TBD - created by archiving change contas-de-aprendiz. Update Purpose after archive.

## Requirements

### Requirement: Visitor registers with email and password
The system SHALL let a visitor create an account with an email and a password through `POST /api/v1/auth/register`. The email SHALL be normalized (trimmed, case-folded) and unique across accounts. The password MUST have at least 10 characters and MUST NOT be rejected for its composition. The password MUST be stored only as a salted Argon2id hash. A successful registration SHALL start a session for the new account.

#### Scenario: Registration creates an account and a session
- **GIVEN** no account with `Ana@Example.com`
- **WHEN** the visitor registers `ana@example.com` with a 12-character password
- **THEN** an account exists with the normalized email
- **AND** the response carries a session cookie

#### Scenario: Short password is rejected
- **WHEN** the visitor registers with a 9-character password
- **THEN** the registration fails with a validation error and no account is created

#### Scenario: Duplicate email is rejected
- **GIVEN** an account for `ana@example.com`
- **WHEN** a visitor registers `ANA@example.com`
- **THEN** the registration fails and the existing account is unchanged

### Requirement: Account holder logs in and out
`POST /api/v1/auth/login` SHALL start a session for a correct email and password, issuing a new session token on every login. `POST /api/v1/auth/logout` SHALL end the current session so its token no longer authenticates. A failed login SHALL answer with the same error whether the email exists or not.

#### Scenario: Login issues a new token each time
- **GIVEN** an account
- **WHEN** it logs in twice
- **THEN** the two responses carry different session tokens

#### Scenario: Wrong credentials do not reveal the email
- **WHEN** a login uses an unknown email and another uses a known email with a wrong password
- **THEN** both receive the same error response

#### Scenario: Logout ends the session
- **GIVEN** a logged-in session
- **WHEN** the account logs out
- **THEN** the same token answers 401 `auth_required` on the next learner request

### Requirement: Session is opaque, expiring, and revocable
A session SHALL be an opaque random token stored only as a hash. It SHALL last 30 days from its last renewal and be renewed by use, with the stored times updated only when the last renewal is more than one day old. An expired or revoked session SHALL be treated as no session.

#### Scenario: Expired session is not valid
- **GIVEN** a session past its expiry
- **WHEN** it is used on a learner route
- **THEN** the response is 401 `auth_required`

#### Scenario: Revoking all sessions
- **GIVEN** an account with two sessions
- **WHEN** all its sessions are revoked
- **THEN** both tokens answer 401 `auth_required`

### Requirement: Session token travels in a protected cookie or a bearer header
The system SHALL accept the session token from a cookie and from an `Authorization: Bearer` header. The cookie MUST be `HttpOnly`, `Secure`, and `SameSite=Lax`, and the token MUST NOT be exposed to page scripts.

#### Scenario: Bearer token authenticates
- **GIVEN** a valid session token
- **WHEN** a request sends it as `Authorization: Bearer <token>` without a cookie
- **THEN** the request is authenticated as that account

#### Scenario: Cookie attributes
- **WHEN** a login response sets the session cookie
- **THEN** it has the `HttpOnly`, `Secure`, and `SameSite=Lax` attributes

### Requirement: Current account is exposed
`GET /api/v1/auth/me` SHALL return the id, email, and role of the account of a valid session, and 401 `auth_required` otherwise.

#### Scenario: Me without a session
- **WHEN** `GET /api/v1/auth/me` has no valid session
- **THEN** the response is 401 `auth_required`

### Requirement: Learner routes require a session
`GET /api/v1/progress`, `POST /api/v1/lessons/{id}/complete`, `PUT /api/v1/activity`, `GET /api/v1/quizzes/{id}/attempts`, and the favorites routes SHALL answer 401 `auth_required` when the request has no valid session. Catalog, lesson, quiz, library, glossary, and timeline reads SHALL stay available without a session.

#### Scenario: Progress without a session
- **WHEN** a visitor without a session requests `GET /api/v1/progress`
- **THEN** the response is 401 `auth_required`

#### Scenario: Reading lessons stays public
- **WHEN** a visitor without a session requests a lesson
- **THEN** the lesson is returned

### Requirement: Accounts never see each other's data
Completions, last activity, quiz attempts, favorites, and XP SHALL belong to one account. An account MUST NOT read or change another account's data. Two accounts SHALL be able to complete the same lesson, and each SHALL earn the XP for it. Deleting an account SHALL delete its data.

#### Scenario: Same lesson, separate progress and XP
- **GIVEN** accounts A and B
- **WHEN** both complete the same lesson and only A favorites a glossary term
- **THEN** each sees that lesson completed and 30 XP for it
- **AND** only A lists the favorite

### Requirement: Quiz submission without a session is corrected but not saved
`POST /api/v1/quizzes/{id}/attempts` SHALL stay available without a session and SHALL return the same correction as with a session, with `saved: false`. Without a session, the system MUST NOT record an attempt, award XP, or complete a lesson. With a session, the response SHALL carry `saved: true`.

#### Scenario: Visitor submits a quiz
- **WHEN** a visitor without a session submits a valid attempt
- **THEN** the response has the per-question correction and `saved: false`
- **AND** no attempt, XP, or completion is recorded

### Requirement: State-changing requests check their origin
A request that changes state SHALL be refused when it carries an `Origin` that is not the application's own origin.

#### Scenario: Foreign origin is refused
- **GIVEN** a valid session
- **WHEN** `POST /api/v1/lessons/{id}/complete` arrives with a foreign `Origin`
- **THEN** the request is refused and nothing is recorded

### Requirement: Credential endpoints resist brute force
The system SHALL limit login and registration attempts per client address and per email, and quiz submissions per client address. Beyond the limit it SHALL answer 429 without evaluating the credentials.

#### Scenario: Repeated failed logins are limited
- **WHEN** one address exceeds the login limit for one email within the window
- **THEN** further attempts answer 429, even with the correct password

### Requirement: Author's old progress is imported into an account
A server command `import-sqlite --file <path> --email <email>` SHALL create the account if it does not exist, with the `admin` role and a password read from the terminal without echo. It SHALL copy completions, last activity, quiz attempts, and favorites from the old SQLite file into that account and recompute XP by the current rules. Importing into an account that already has data MUST NOT duplicate completions or favorites.

#### Scenario: Import reproduces progress and XP
- **GIVEN** a sample SQLite file with completions, attempts, and favorites
- **WHEN** the command runs for a new email
- **THEN** the account has the same completions, attempts, and favorites
- **AND** its XP equals the XP computed by the current rules

### Requirement: Native clients receive the session token in the response body
`POST /api/v1/auth/login` and `POST /api/v1/auth/register` SHALL include the session `token` in the response body when the request carries no `Origin` header. When the request carries an `Origin` header the body MUST NOT include it, so browser scripts never see the token. The token is the same value as in the session cookie, which SHALL still be set, and authenticates as `Authorization: Bearer`. The field is optional and additive: other fields and routes are unchanged.

#### Scenario: Login without Origin returns the token
- **GIVEN** an account
- **WHEN** a client without an `Origin` header logs in
- **THEN** the body has `id`, `email`, `role` and `token`
- **AND** that token authenticates `GET /api/v1/auth/me` as a bearer header

#### Scenario: Register without Origin returns the token
- **WHEN** a client without an `Origin` header registers a new account
- **THEN** the response is 201 and the body has the `token`

#### Scenario: Browser login does not expose the token
- **WHEN** a login arrives with an allowed `Origin` header
- **THEN** the body has no `token` and the session cookie is set

#### Scenario: Logout with the bearer token
- **GIVEN** a token received in a login body
- **WHEN** the client calls `POST /api/v1/auth/logout` with it as a bearer header
- **THEN** the same token answers 401 `auth_required` afterwards

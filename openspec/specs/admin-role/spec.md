# admin-role Specification

## Purpose
TBD - created by archiving change contas-de-aprendiz. Update Purpose after archive.

## Requirements

### Requirement: Accounts have a role
Every account SHALL have a role of `learner` or `admin`, defaulting to `learner`. Public registration MUST always create a `learner`. The account created by `import-sqlite` SHALL be an `admin`. `GET /api/v1/auth/me` SHALL include the role.

#### Scenario: Public registration never yields an admin
- **WHEN** a visitor registers, including with a `role` field in the request
- **THEN** the account's role is `learner`

#### Scenario: Me includes the role
- **GIVEN** an admin session
- **WHEN** `GET /api/v1/auth/me` is requested
- **THEN** the response role is `admin`

### Requirement: Server commands promote and demote admins
The server SHALL provide `admin promote --email` and `admin demote --email`. `demote` MUST refuse to remove the last remaining admin, including when two demotions run at the same time.

#### Scenario: Last admin cannot be demoted
- **GIVEN** exactly one admin
- **WHEN** `admin demote` runs for that admin
- **THEN** the command fails and the account stays admin

#### Scenario: Promote then demote
- **GIVEN** two admins
- **WHEN** one is demoted
- **THEN** that account is a `learner` and the other stays admin

### Requirement: Admin-only routes are guarded
Routes marked admin-only SHALL answer 401 `auth_required` without a valid session and 403 `forbidden` for a session whose account is not an admin. The role SHALL be read from storage on every request, so a demotion takes effect on the next request without a new login.

#### Scenario: Learner is forbidden
- **GIVEN** a valid learner session
- **WHEN** it requests an admin-only route
- **THEN** the response is 403 `forbidden`

#### Scenario: Demotion applies immediately
- **GIVEN** an admin session that passed the guard
- **WHEN** the account is demoted
- **THEN** the same session's next request to an admin-only route is 403 `forbidden`

## ADDED Requirements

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

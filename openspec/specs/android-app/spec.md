# android-app Specification

## Purpose
Native Android learner app (Kotlin, Jetpack Compose) with parity with the web learner experience, as defined in docs/paridade-web-android.md. Admin stays web-only.

## Requirements

### Requirement: Android app scope and constraints
The system SHALL provide a native Android app in `android/` (Kotlin, Jetpack Compose, minSdk 26), pt-BR only, portrait on phones, with all strings in resources. It MUST declare only the `INTERNET` permission and include no third-party SDKs. The API base URL SHALL be set per build type (debug `http://10.0.2.2`, release the production host) with no configuration screen. The app is online-only: it SHALL use a light HTTP cache and show an error state on failure.

#### Scenario: Minimal permissions
- **WHEN** the app manifest is inspected
- **THEN** the only permission is `INTERNET`

#### Scenario: API URL by build type
- **WHEN** the debug and release builds are compared
- **THEN** debug targets the emulator host and release targets production

### Requirement: Client generated from the OpenAPI contract
The app SHALL use an API client and DTOs generated from `openapi/openapi.yaml`, with the network and domain layers free of Android types so a future KMP/iOS target is possible. The client MUST ignore unknown fields, and the app MUST NOT enforce a minimum version. Changes to the contract are additive only.

#### Scenario: Unknown field is ignored
- **WHEN** a response contains a field the app does not know
- **THEN** the response still parses and the screen renders

### Requirement: Theme follows DESIGN.md
The app SHALL use a Compose theme derived from `DESIGN.md`: the same fonts (Schibsted Grotesk and Source Serif 4), type scale, and light and dark color tokens. Dark mode SHALL follow the system setting, as the web does when no choice is stored.

#### Scenario: Dark system theme
- **GIVEN** the device uses the dark theme
- **WHEN** the app opens
- **THEN** it renders with the dark tokens

### Requirement: Session handling with a bearer token
The app SHALL sign in and sign up through the login and register routes, store the returned `token` only in encrypted storage, and send it as `Authorization: Bearer` on every request. On launch it SHALL restore the session by calling `GET /api/v1/auth/me`. A 401 SHALL clear the stored token and return the app to the signed-out state. Sign out SHALL call logout and clear the token even if the call fails.

#### Scenario: Restore session on launch
- **GIVEN** a stored valid token
- **WHEN** the app starts
- **THEN** `auth/me` succeeds and the app shows the signed-in Home

#### Scenario: Expired session
- **GIVEN** a stored token the server rejects with 401
- **WHEN** the app starts or any request returns 401
- **THEN** the token is cleared and the app shows the signed-out state

#### Scenario: Token not stored in plain text
- **WHEN** the app stores a token
- **THEN** the persisted value is encrypted with a key held in the Android Keystore

### Requirement: Bottom-bar navigation shell
The app SHALL show a bottom bar with Início, Busca, Revisar, Biblioteca and Favoritos, each with its own back stack for deeper screens. Glossary, timeline, prayers and account are reachable from Início and Biblioteca. Every bar destination SHALL open a real screen; the app MUST NOT show an "em breve" placeholder.

#### Scenario: Switching tabs
- **WHEN** the user taps a bar item
- **THEN** that destination opens and the bar stays visible

#### Scenario: Tab keeps its stack
- **GIVEN** the user opened a lesson from Biblioteca and switched to Busca
- **WHEN** the user returns to Biblioteca
- **THEN** the lesson screen is still on top of that tab's stack

#### Scenario: No placeholders
- **WHEN** each of the five bar destinations is opened
- **THEN** none shows an "em breve" screen

### Requirement: Opening screen
The app SHALL show an opening screen while it restores the session, then go to Home (signed in or as a visitor). It MUST NOT show the sign-in form first: a visitor can browse as on the web.

#### Scenario: Visitor opens the app
- **GIVEN** no stored token
- **WHEN** the app starts
- **THEN** it opens Home as a visitor with the sign-in invite

### Requirement: Sign in and sign up screens
The app SHALL have a "Entrar" screen and a "Criar conta" screen with e-mail and password fields, each linking to the other. They SHALL show the same pt-BR messages as the web: wrong credentials (401), e-mail taken (409), invalid e-mail or password shorter than 10 characters (400 and client check), and too many attempts (429). After success the app returns to where the user came from (default Home) and refreshes progress and favorites.

#### Scenario: Wrong password
- **WHEN** the user submits a wrong password on "Entrar"
- **THEN** "E-mail ou senha incorretos." appears and no token is stored

#### Scenario: Short password on sign up
- **WHEN** the user submits fewer than 10 characters on "Criar conta"
- **THEN** a message about the 10-character minimum appears without calling the server

#### Scenario: Successful sign in
- **WHEN** the user submits valid credentials
- **THEN** the token is stored and the app shows the signed-in Home

### Requirement: Home screen with progress
The Home screen SHALL show the same blocks as the web Home: the "Continuar" or "Próxima lição" block (or "Boas-vindas" with no activity), the trails list and, by session, the level card or the sign-in invite. The detail of each block is in the scenarios.

#### Scenario: Signed-in learner with activity
- **GIVEN** a learner with a last activity
- **WHEN** Home loads
- **THEN** it shows "Continuar" with the lesson, the level card, and the trails with progress

#### Scenario: Visitor
- **WHEN** a visitor opens Home
- **THEN** it shows the welcome block, the sign-in invite instead of the level card, and the trails list

### Requirement: Home secondary blocks and placeholders
For signed-in users the Home screen SHALL show the "lições para revisar" strip when there are quizzes to review, and the footer with review and favorites counts. The trails list SHALL show completed/total lessons and mark the current trail. Each entry SHALL open its real screen: a trail opens the trail screen, the continue block opens the lesson, the review strip opens Revisar, and the footer counts open Revisar and Favoritos.

#### Scenario: Learner with quizzes to review
- **GIVEN** a learner with a quiz that needs review
- **WHEN** Home loads
- **THEN** the "lições para revisar" strip and the footer counts appear

#### Scenario: Entry to a later screen
- **WHEN** the user taps a trail, the continue block or the review strip
- **THEN** the trail screen, the lesson and Revisar open respectively

### Requirement: Account screen
The app SHALL have an account screen, reachable from Início, showing the account e-mail and a "Sair" action, and for signed-out users the sign-in and sign-up entries. Admin accounts see the same screen with no admin shortcut.

#### Scenario: Sign out
- **WHEN** a signed-in user taps "Sair"
- **THEN** the token is cleared and the app shows Home as a visitor

### Requirement: Error and retry state
Every screen that loads data SHALL show an error state with a pt-BR message per failure kind (no connection, too many requests, server error) and a "Tentar de novo" button that repeats the request, with a loading skeleton while loading.

#### Scenario: Server error
- **GIVEN** the API answers 500
- **WHEN** a screen loads
- **THEN** the server-error message and "Tentar de novo" appear, and tapping it requests again

### Requirement: Accessibility
All screens SHALL work with TalkBack (labels, roles, reading order), keep touch targets of at least 48dp, support the system font scale, and keep color contrast at the web's level.

#### Scenario: Touch target size
- **WHEN** any interactive element is measured
- **THEN** its target is at least 48dp

### Requirement: Android CI
CI SHALL have an `android` job separate from the others, run only when `android/` or `openapi/` change, executing unit and Compose UI tests on the JVM without an emulator.

#### Scenario: Web-only change
- **WHEN** a pull request touches only `web/`
- **THEN** the `android` job does not run

### Requirement: Web-to-Android parity checklist
`docs/paridade-web-android.md` SHALL list every learner route of the web with the Android screen that covers it, or the recorded exception (admin, privacidade). A web route with no entry in the checklist MUST be treated as a parity gap.

#### Scenario: Route inventory
- **WHEN** the web learner routes are compared with the checklist
- **THEN** each route has an Android screen or an exception

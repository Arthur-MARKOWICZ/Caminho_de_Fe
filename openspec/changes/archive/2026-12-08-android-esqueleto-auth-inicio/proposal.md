# Proposal

## Why

Issue 76 asks for a native Android app (Kotlin, Jetpack Compose) with parity with the learner side of the web. This is change 1 of 3: it lays the foundation (project, theme, generated client, auth) and delivers the first screens (sign in, sign up, Home with progress). Changes 2 and 3 build the rest on top of it. Parity rule: `docs/paridade-web-android.md`.

## What Changes

- New `android/` Gradle project in the monorepo (Kotlin, Compose, minSdk 26, portrait, pt-BR only, no third-party SDKs, only the `INTERNET` permission).
- Compose theme derived from `DESIGN.md` (Schibsted Grotesk and Source Serif 4, light and dark tokens, dark follows the system as on the web).
- API client and DTOs generated from `openapi/openapi.yaml`; the client tolerates unknown fields.
- Auth with `Authorization: Bearer`, token kept in encrypted storage; the app restores the session on launch.
- Backend (additive): `POST /api/v1/auth/login` and `/register` also return the session `token` in the body, only when the request has no `Origin` header. Browsers keep getting the `HttpOnly` cookie and never see the token.
- Screens, each its own task: Opening (session restore), Sign in, Create account, Home, Account, error/retry state, and bottom-bar shell with placeholders for the destinations that arrive in changes 2 and 3.
- New CI job `android`, triggered by changes in `android/` or `openapi/`, with JVM-only tests (unit and Compose UI, no emulator).

Parity decisions recorded here:
- A visitor can browse the catalog without an account, as on the web; progress, XP and sign-in invites follow the web behavior (`SignInInvite`).
- Admin is web-only; admin accounts see the normal learner experience.

Out of scope (later changes): trail/course/module/lesson/quiz screens and XP/activity (change 2); search, library, glossary, timeline, favorites, related content, report a problem, privacy link and parity checklist (change 3). Play Store publishing, tablet/landscape, deep links and offline are out of scope for v1.

## Capabilities

### New Capabilities
- `android-app`: the native Android learner app: platform constraints, theme, session handling, navigation shell and the screens delivered in this change.

### Modified Capabilities
- `learner-accounts`: login and register can return the session token in the response body for native clients (requests without `Origin`).

## Impact

- New: `android/` (app, theme, generated client, tests), `.github/workflows/ci.yml` job `android`.
- Backend: `backend/internal/httpapi/handler_auth.go` (token in body), `openapi/openapi.yaml` (optional `token` on `Account`), regenerated `backend/internal/httpapi/types.gen.go` and `web/src/api/schema.d.ts`, with tests.
- No change to web behavior; the web keeps using the cookie.

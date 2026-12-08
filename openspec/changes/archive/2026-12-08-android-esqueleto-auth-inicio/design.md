# Design

## Context

See proposal.md for motivation. Today login/register answer `Account` (`id`, `email`, `role`) and deliver the session only in an `HttpOnly` cookie (`startSession` in `backend/internal/httpapi/handler_auth.go`). The server already accepts the same token as `Authorization: Bearer`, and `CheckOrigin` lets requests without `Origin` through. The web has dark mode (`.dark`, follows `prefers-color-scheme`), visitors browse without account, and progress/XP need a session. Parity rule: `docs/paridade-web-android.md`.

## Goals / Non-Goals

**Goals:** a working Android build that signs in and shows Home with real progress against the local backend; a structure that changes 2 and 3 extend without rework.

**Non-Goals:** learning screens, search, library and the rest (changes 2 and 3); offline; tablet; deep links; Play Store.

## Decisions

1. **Token in the body only when there is no `Origin`.** Optional `token` on `Account`, filled only by login/register. Browsers always send `Origin` on these POSTs, so the cookie stays `HttpOnly` and JavaScript never sees the token. Alternatives: reading `Set-Cookie` in the app (outside the contract, fragile); an opt-in header (an extra convention to maintain); always returning the token (undoes `HttpOnly`). Accepted: `curl` also gets the token, which is harmless since that caller has the cookie anyway.
2. **Client generation: openapi-generator (`kotlin`, Ktor client, kotlinx.serialization), run by Gradle** from `openapi/openapi.yaml`, output not committed. Ktor and kotlinx keep the network layer free of Android types (KMP-ready). `ignoreUnknownKeys = true`. Alternative: Retrofit/Moshi (Android-only).
3. **Layers:** `:app` (Compose UI, navigation, DI by hand), `:data` (generated client, repositories, token store), `:domain` (models, use cases) - pure Kotlin where possible. Plain ViewModel + StateFlow, no heavy DI framework.
4. **Token storage:** DataStore holding a value encrypted with an AES-GCM key in the Android Keystore. `EncryptedSharedPreferences` is deprecated.
5. **Theme:** `DESIGN.md` tokens mapped to a Compose `ColorScheme`/`Typography`; fonts bundled as resources (both OFL). Dark follows `isSystemInDarkTheme()`, no in-app toggle (the web toggle is a per-site convenience).
6. **Navigation:** Navigation Compose; five bottom-bar graphs (Início, Busca, Revisar, Biblioteca, Favoritos), each with its own stack. Not-yet-built destinations are one reusable `ComingSoon` screen.
7. **Home data:** same calls as the web (`catalog`, `progress`, `favorites`); logic ported from `web/src/lib/catalog.ts` (`continueTarget`, `needsReview`, lesson counts) into `:domain` with unit tests mirroring the web tests, to keep behavior identical.
8. **Errors:** one `ErrorState` mapping 429/5xx/network to the same pt-BR texts as `web/src/lib/errors.ts`; retry policy equals the web (none on 4xx, at most 2 retries).
9. **Tests on the JVM:** JUnit + Robolectric for Compose UI tests, MockWebServer for the client; no emulator. CI job `android` with `paths: android/**, openapi/**`.

## Risks / Trade-offs

- [Home logic drifts from the web] → port with the same cases as the web tests; the parity checklist (change 3) re-checks it.
- [Robolectric UI tests miss real-device issues] → manual verification on an emulator against the local backend before closing the change.
- [Generator output breaks on a contract change] → CI runs when `openapi/` changes, so a breaking edit fails the `android` job.
- [Token returned to any caller without `Origin`] → same trust level as the cookie; documented in the spec.

## Migration Plan

Backend change ships first and is backward compatible (new optional field). The Android project is new, so there is nothing to migrate or roll back; reverting the PR removes it.

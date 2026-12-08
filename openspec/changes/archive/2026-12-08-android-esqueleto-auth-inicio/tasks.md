# Tasks

## 1. Backend: token in the login/register body

- [x] 1.1 Add optional `token` to the `Account` schema in `openapi/openapi.yaml` and regenerate `backend/internal/httpapi/types.gen.go` and `web/src/api/schema.d.ts`; verify the repo's generation check shows no drift
- [x] 1.2 In `handler_auth.go`, return the session token in the body of login and register only when the request has no `Origin` header (cookie unchanged); verify httptest cases: no `Origin` returns a token that works as bearer on `auth/me`, with `Origin` has no `token`, and logout with the bearer token invalidates it

## 2. Project skeleton and tooling

- [x] 2.1 Create the `android/` Gradle project (`:app`, `:data`, `:domain`, minSdk 26, portrait, only `INTERNET`, pt-BR strings in resources, API URL per build type); verify `./gradlew assembleDebug` builds and a manifest test asserts the single permission
- [x] 2.2 Generate the API client and DTOs from `openapi/openapi.yaml` in Gradle (Ktor + kotlinx.serialization, unknown keys ignored); verify a unit test parses a response with an extra field
- [ ] 2.3 Add the `android` job to `.github/workflows/ci.yml` (paths `android/**` and `openapi/**`, JVM tests only); verify it runs on an `android/` change and is skipped on a `web/`-only change
- [x] 2.4 Link `docs/paridade-web-android.md` from the repo README or the `android/` README so the parity rule is visible; verify the link resolves

## 3. Theme and shared pieces

- [x] 3.1 Build the Compose theme from `DESIGN.md` (light/dark tokens, Schibsted Grotesk and Source Serif 4 fonts, type scale, 12-column feel spacing); verify a UI test renders both schemes and a screenshot-free test checks key token values
- [x] 3.2 Build the shared `ErrorState` and loading skeleton with the pt-BR messages per failure kind and "Tentar de novo"; verify tests for 429, 5xx, no connection and that retry re-requests
- [x] 3.3 Build the auth layer: encrypted token store (Keystore AES-GCM over DataStore), bearer interceptor, 401 clears the token; verify unit tests for save/restore, that the stored value is not plain text, and 401 handling
- [x] 3.4 Build the navigation shell: bottom bar (Início, Busca, Revisar, Biblioteca, Favoritos), per-tab back stack, and the reusable "em breve" placeholder for the destinations of changes 2 and 3; verify a UI test that tapping each item opens its destination and keeps the bar

## 4. Tela: Abertura

- [x] 4.1 Build the opening screen shown while the session is restored via `auth/me`, then go to Home as signed-in or visitor, never to the form first
- [x] 4.2 Verify with UI tests: stored valid token, no token (visitor), and a 401 that clears the token

## 5. Tela: Entrar

- [x] 5.1 Build the sign-in screen: e-mail and password, link to "Criar conta", the web's pt-BR messages (401, 429, generic), return to the origin screen on success and refresh of progress and favorites
- [x] 5.2 Verify with UI tests: wrong password, success, 429, TalkBack labels and targets of at least 48dp

## 6. Tela: Criar conta

- [x] 6.1 Build the sign-up screen: same form, link to "Entrar", client check of 10 characters, messages for 409, 400 and 429
- [x] 6.2 Verify with UI tests: short password without a network call, e-mail taken, success storing the token

## 7. Tela: Início

- [x] 7.1 Port the Home logic from `web/src/lib/catalog.ts` (`continueTarget`, `needsReview`, lesson counts) into `:domain`; verify unit tests mirroring the web's
- [x] 7.2 Build the Home screen: continue/welcome block, level card or sign-in invite, review strip, trails with progress, footer counts; entries to later screens open the placeholder
- [x] 7.3 Verify with UI tests: a visitor, a learner with activity, a learner with reviews

## 8. Tela: Conta

- [x] 8.1 Build the account screen: e-mail, "Sair" (calls logout, clears the token even on failure), sign-in/sign-up entries when signed out, no admin shortcut for admins
- [x] 8.2 Verify with UI tests: sign out, signed-out view, an admin account seeing the learner view

## 9. Tela: Busca (placeholder)

- [x] 9.1 Add the Busca bar destination with the "em breve" placeholder (replaced in change 3); verify it opens from the bar and back returns to Início

## 10. Tela: Revisar (placeholder)

- [x] 10.1 Add the Revisar bar destination with the "em breve" placeholder (replaced in change 2); verify it opens from the bar and back returns to Início

## 11. Tela: Biblioteca (placeholder)

- [x] 11.1 Add the Biblioteca bar destination with the "em breve" placeholder (replaced in change 3); verify it opens from the bar and back returns to Início

## 12. Tela: Favoritos (placeholder)

- [x] 12.1 Add the Favoritos bar destination with the "em breve" placeholder (replaced in change 3); verify it opens from the bar and back returns to Início

## 13. Final check

- [x] 13.1 Run all JVM tests (`./gradlew test`) and the backend and web suites; verify all green
- [ ] 13.2 Manual check on an emulator against the local backend: sign up, sign out, sign in, restart the app (session restored), open Home with real progress, dark theme; record the result in the PR
- [x] 13.3 Confirm parity for this change against the web (login, register, Home) and note any intentional difference in the PR

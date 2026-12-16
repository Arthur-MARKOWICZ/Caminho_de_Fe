# Tasks

## 1. Shared pieces (domain, data, Markdown, links)

- [x] 1.1 Port lesson/trail helpers from `web/src/lib/catalog.ts` into `:domain` (`isLessonListed`, trail lesson order, previous/next, module and trail counts, quiz label, breadcrumbs) with JUnit cases copied from `web/src/lib/catalog.test.ts`; verify `./gradlew :domain:test` passes
- [x] 1.2 Add domain models and mappers for lesson, quiz, attempt result, search result, library entry, glossary term, timeline event, prayer, related item, editorial and favorite; verify with a mapper test in `:data` that unknown fields are ignored
- [x] 1.3 Add `AppRepository` methods for lesson, quiz, submit attempt, complete lesson, put activity, search, library, prayers, glossary, timeline, favorites (list/add/remove) and reports, reusing `call()` retry rules; refresh `progress` and `favorites` after mutations; verify with MockEngine tests for 200, 401, 404, 429 and 500
- [x] 1.4 Add commonmark-java and a Markdown block model plus Compose renderer (lead paragraph, numbered `##` sections, "Para guardar" block, lists, quotes, inline emphasis, no HTML and no images); verify with unit tests on a real lesson body from `content/lessons` and a body with an HTML tag
- [x] 1.5 Add `resolveLink(href)` (native route or https external) and use it in the Markdown renderer; verify unit tests for `/biblioteca/x`, `/glossario/x`, `/trilhas/...`, an https link and an unknown path
- [x] 1.6 Add shared UI: `EditorialBlock`, `RelatedBlock` ("Para aprofundar"), `NotFound`, `ListRow` with status, and a screen scaffold with breadcrumbs/back; verify Compose tests for related item tap and not-found link; all strings in `strings.xml` (pt-BR), targets ≥ 48dp

## 2. Learning screens

- [x] 2.1 Build trail, course and module screens and routes with counts, next-lesson mark and not-found; verify a Compose test matching the web module test cases
- [x] 2.2 Build the lesson screen (body, editorial, related, previous/next) and record last activity for signed-in learners only; verify tests for open, visitor sends no activity request, and lesson not listed
- [x] 2.3 Add manual completion ("Marcar como concluída", "✓ Concluída", quiz-required message, visitor invite); verify tests for success, 409/quiz-required and visitor
- [x] 2.4 Build the quiz flow (one question per step, no skipping, submit once, back handled by the screen) and the result/correction screen with retry, next lesson and back to trail; verify tests for pass, fail and retry clearing answers
- [x] 2.5 Replace the Revisar placeholder with the review screen (to-review list, continue/next suggestion, empty and visitor states); verify tests for each state
- [x] 2.6 Show level and XP from server values on Início and refresh after lesson/quiz; verify a test that the level card changes after a completed lesson

## 3. Reference content screens

- [x] 3.1 Build Busca (debounce, 2-character minimum, kind labels, total/truncation, empty and error states) replacing the placeholder; verify tests for short query, results, truncation and 500
- [x] 3.2 Build Biblioteca (category and text filters, hub rows to Glossário, Linha do tempo and Orações) and the entry screen; verify tests for filter and entry not found
- [x] 3.3 Build Glossário (alphabetical groups, letter index, filter, expand and scroll to a term id); verify tests for jump to letter and open by term id
- [x] 3.4 Build Linha do tempo (chronological list with date labels) and the event screen; verify tests for order and event open
- [x] 3.5 Build Orações (list and prayer screen with origin and optional Latin); verify tests with and without Latin
- [x] 3.6 Wire "Para aprofundar" and Markdown links to the native routes from every content screen; verify a test that a related glossary item opens the glossary at that term

## 4. Favorites, reports and privacy

- [x] 4.1 Build `FavoriteToggle` (optimistic with rollback, visitor "Entre para favoritar") on lesson, entry, term and event screens; verify tests for add, remove and failure rollback
- [x] 4.2 Build the Favoritos tab (groups, unavailable and out-of-catalog items, empty and visitor states); verify tests for each state and for the Início footer count updating
- [x] 4.3 Build the "Reportar um problema" form with the web's types, 2000-character limit, optional e-mail and error mapping, on lesson, quiz, entry, term and event screens (not prayers: the contract `ReportKind` has no `prayer` and the web prayer page has no report); verify tests for visitor success and 400 message
- [x] 4.4 Add the "Privacidade" link (account screen and Início footer) opening `/privacidade` of the build-type site URL in the browser; verify a test of the built URL for debug and release

## 5. Navigation, Início and parity

- [x] 5.1 Remove `ComingSoon`, the `SOON` route and the "em breve" strings; point the Início blocks (trails, continue, review strip, footer counts) to the real screens; verify a test that all five bar destinations open real screens and a tab keeps its stack
- [x] 5.2 Update `docs/paridade-web-android.md` with the route-web → screen-Android checklist (privacidade and admin as exceptions); verify every route in `web/src/App.tsx` appears in it
- [ ] 5.3 Run `./gradlew test` in `android/`, then manually on an emulator against the local backend: sign up, open a lesson, complete it, pass and fail a quiz, favorite, search, open glossary, timeline and a prayer, report a problem; verify every step works and no screen shows "em breve"

## Workflow follow-up

- Verify the change with `/openspec-verify-change`, then archive it and open the PR.

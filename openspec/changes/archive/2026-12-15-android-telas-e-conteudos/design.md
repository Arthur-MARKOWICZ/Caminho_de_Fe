# Design

## Context

See proposal.md for motivation. The app already has the shell (five bar graphs, `Tab` enum in `CaminhosApp.kt`), `AppRepository` (`catalog`, `progress`, `favoriteCount`, `call()` with retries and `Outcome`), `ErrorState`, `LoadingSkeleton`, `SegmentedProgress`, and the generated Ktor client from `openapi/openapi.yaml`, which already contains every endpoint needed (lessons, quizzes, attempts, activity, search, library, prayers, glossary, timeline, favorites, reports). Four tabs and every Home link show `ComingSoon`. The logic lives in `web/src/lib/catalog.ts`; Android ports it into `:domain` (`Catalog.kt`). Web pages in `web/src/pages` are the behavior reference.

## Goals / Non-Goals

**Goals:** every web learner route has an Android screen (parity checklist); no new backend or contract change; screens follow the existing patterns (ViewModel + StateFlow, `ErrorState`, skeleton) so each group can be built and tested alone.

**Non-Goals:** offline, caching beyond the light HTTP cache, tablet/landscape, deep links, in-app privacy screen, admin.

## Decisions

1. **Navigation keeps one graph per tab; content screens live in the graph of the tab that opens them.** Routes mirror the web (`trilhas/{trailId}/cursos/{courseId}/modulos/{moduleId}/licoes/{lessonId}`, `.../quiz`, `biblioteca/{id}`, `glossario/{termId?}`, `linha-do-tempo/{eventId}`, `oracoes/{id}`). A link to a lesson from Busca or Favoritos opens it inside that tab's stack. The `ComingSoon` composable and `SOON` route are deleted. Alternative: one global graph with tab state saved by hand; rejected, it loses the per-tab back stack the shell already gives.
2. **Biblioteca tab is the hub for Glossário, Linha do tempo and Orações.** The web header links all four; the bottom bar has no room, so the Biblioteca screen shows three entry rows above the entry list. Início keeps its existing links to glossary and timeline.
3. **Lesson/quiz logic is ported to `:domain`, not rewritten per screen.** `nextLesson`, `isLessonListed`, `lessonNumber`, `quizProgressFor`, `quizStateLabel`, breadcrumbs and module/trail counts come from `catalog.ts` with unit tests mirroring `catalog.test.ts`. Screens only render.
4. **One ViewModel per screen**, each exposing `Loading | Error(kind) | Ready` like `HomeViewModel`, reading through new `AppRepository` methods that reuse `call()` (same retry rule: none on 4xx, at most 2 on network/5xx). Mutations (complete lesson, submit attempt, favorite, report, put activity) are separate methods that return `Outcome`; after a success the repository refreshes `progress`/`favorites` so Início and Revisar update without a manual reload.
5. **Quiz answers live in the ViewModel, step in state, not in the route.** The web keeps the step in `?q=`; on Android back from question 3 goes to question 2 through state and system back is handled by the screen, and leaving the quiz drops the answers. The rule "cannot skip an unanswered question" is kept by deriving the step from the answers.
6. **Markdown: commonmark-java parsed to a small block model, drawn by our own composables.** It escapes raw HTML by default and is pure JVM (testable without Robolectric). We draw headings, paragraphs, lists, quotes and inline emphasis/links ourselves so we can do the web's lead paragraph, numbered `##` sections and "Para guardar" block, drop images, and route links. Alternatives: a Compose Markdown library (heavier, harder to bend to the lesson layout, brings an image loader) and sanitizing HTML (not needed, we never render HTML).
7. **Link routing in one function.** Markdown links and "Para aprofundar" items go through `resolveLink(href)`, returning a native route for known site paths (`/biblioteca/x`, `/glossario/x`, `/linha-do-tempo/x`, `/oracoes/x`, `/trilhas/...`) or an external URL for the browser (`Intent.ACTION_VIEW`, https only). Unknown internal paths open the "não encontrada" screen.
8. **Search is state in the Busca tab's ViewModel**, debounced (300 ms), 2-character minimum as the web, results kept when navigating into one and back.
9. **Favorites toggle reads the list once per session screen** (the same `favorites` call as the web) and updates optimistically with rollback on failure; shared `FavoriteToggle` composable takes `kind` and `id`.
10. **Report form is a modal bottom sheet/dialog** with the web's fields and error mapping; works signed out. **Privacidade** builds `<API_URL origin>/privacidade` (API and site share one origin today; split into a `SITE_URL` if that changes) and opens it with `ACTION_VIEW`.
11. **Strings:** all new text in `strings.xml` (pt-BR), copied from the web wording; touch targets ≥ 48dp and TalkBack labels follow the existing components.
12. **Counts:** pt-BR has no `zero` plural category (0 would use `one`, "0 lição"), so `countText` forces the `other` form for 0 ("0 lições").
13. **Known deviations (parity gaps, also in `docs/paridade-web-android.md`):** no report on prayers (contract has no `prayer` kind; web has none); the century jump strip on Linha do tempo and the quiz attempt history ("Suas tentativas") are not ported.
14. **Tests:** pure logic in `:domain` (JUnit); repository calls in `:data` (Ktor MockEngine); screens in `:app` with Robolectric Compose tests reusing `Harness.kt` (mock engine + temporary DataStore). The web test names are the source of cases.

## Risks / Trade-offs

- [Very large change: ~17 screens in one PR] → tasks are grouped by vertical slice (shared pieces, learning, reference, favorites/reports), each ending with its tests, so apply can pause between groups and the PR can be reviewed by group.
- [Logic drift from the web] → ported functions copy the web test cases; the parity checklist lists each route and its Android screen.
- [Markdown edge cases differ from the web] → support exactly what the web renders (CommonMark, no GFM plugin: the pipe tables in three lessons show as plain paragraphs there, so they do on Android too); unsupported nodes degrade to plain paragraphs; add a test with a real lesson body from `content/lessons`.
- [Robolectric misses device issues] → manual run on an emulator against the local backend (sign up, complete lesson, quiz, favorite, search, report) before closing the change.
- [New dependency commonmark-java] → small, pure JVM, no network or permissions; app still declares only `INTERNET`.

## Migration Plan

Android only; no backend or contract change, so nothing to deploy in order. Reverting the PR restores the "em breve" placeholders. Update `docs/paridade-web-android.md` in the same PR.

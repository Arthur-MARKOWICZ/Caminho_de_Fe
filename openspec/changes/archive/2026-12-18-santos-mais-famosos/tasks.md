# Tasks

## 1. Contract and generated types

- [x] 1.1 In `openapi/openapi.yaml` add `Saint` (id, title, summary, knownFor, bodyMarkdown, optional epoch and tradition, patronage array, works array of title and about, optional prayer with name and about, editorial, related), `SaintSummary` (id, title, summary, nature), the list response, `GET /saints` and `GET /saints/{id}` (404 error `saint_not_found`), and `saint` in `SearchResultKind`, `RelatedKind` and `ContentItemType`; verify the spec lints and the existing contract checks pass
- [x] 1.2 Regenerate `backend/internal/httpapi/types.gen.go` and `web/src/api/schema.d.ts`; verify the generation check shows no drift and the `android` CI job still passes on the contract change

## 2. Runtime: loading, listing, related items and search

- [x] 2.1 Add `backend/internal/contentruntime/saints.go` (loader for `saints/*.md`, front matter, validation, `ListSaints`, `GetSaint`, `ErrSaintNotFound`) and wire it into the package build in `runtime.go`; verify `saints_test.go` covers a valid saint, every optional field present and absent, a work or prayer with an empty `sobre`, empty id, title, summary, known-for and body, file name differing from id, duplicate id, a missing `saints` directory, patronage and works keeping file order, and alphabetical order with accents
- [x] 2.2 Add `saint` to `parseDocument`, `packagePathRe` and the sentinel regexp in `validate.go`, and to `contentstore` (`TypeSaint`, `ItemType`, `IsPackagePath` for `saints/*.md`); verify tests that a saint file is typed `saint`, that a bad saint is rejected on publish naming its path, and that a reload with a bad saint keeps the previous content
- [x] 2.3 Extend `related.go` (`pagePath` returns `/santos/<id>`, `parseRelated` accepts `saint`, `resolveRelated` resolves saints and the saints' own related items) and the failure message in `validate.go`; verify `related_test.go`: a lesson relates to a saint, a saint relates to a prayer and an event, a missing saint fails as a broken reference, and the path is `/santos/<id>`
- [x] 2.4 Extend `search.go` (`KindSaint`, `kindRank` last, one `add` loop over saints with path `/santos/<id>`); verify `search_test.go`: a saint is found by name and by body, a tie lists the saint after the prayer, and the order of the existing kinds is unchanged
- [x] 2.5 Add the editorial parsing for saints (same `parseEditorial` call as prayers) and include them in the repository package checks in `package_mvp_test.go` (published, editorial responsible, doctrinal items cite a primary source); verify a draft saint and a saint without `responsavelEditorial` are reported by name in a copy of the repository package

## 3. HTTP API, SEO and admin API

- [x] 3.1 Add `backend/internal/httpapi/handler_saints.go` and the two routes in `handler.go`; verify httptest cases: list without a session, one saint with editorial object and related items, optional fields omitted when absent, empty arrays for patronage and works, 404 with `saint_not_found`
- [x] 3.2 Update `seo.go`: `/santos` default metadata, `/santos/<id>` with title, summary description and `og:type=article`, 404 with default metadata for an unknown id, and saints in `sitemapXML`; verify tests for each, including escaping of a title with markup characters
- [x] 3.3 Update `handler_admin_content.go` (`validContentType` and the query error message) so `saint` is a valid content type; verify an admin list filtered by `type=saint` returns only saints and an invalid type is still rejected

## 4. Web: saints pages

- [x] 4.1 Add `fetchSaints` and `fetchSaint` in `web/src/lib/api.ts`, the header entry "Santos" in `web/src/lib/navigation.ts` and the routes `santos` and `santos/:saintId` in `web/src/App.tsx`; verify the link appears on a lesson screen and opens the saints page
- [x] 4.2 Build `SaintsPage.tsx` (alphabetical list with title and summary, the name filter ignoring accents and case, empty-state and no-match messages, loading and error states) and verify `saints.test.tsx`: order, links, filter by name, filter with accents, no match, empty state
- [x] 4.3 Build `SaintPage.tsx`: title, epoch, known-for line, patronage, life, tradition block titled "Segundo a tradição", works list, associated prayer, back link, not-found message, editorial block and "Para aprofundar"; no favorite toggle and no "Reportar um problema"; verify tests: each optional part appears only when present with no empty heading, tradition apart from the life, works show title and what they are about, not-found, editorial block with nature and references, related block lists a related prayer
- [x] 4.4 Update `RelatedBlock.tsx` and `SearchPage.tsx` for the kind `saint` (label "Santo" and link to its path); verify tests: a lesson's related saint links to `/santos/<id>` and a search result of kind `saint` shows its label and link
- [x] 4.5 Check the saints list and a saint screen in the running app on mobile width and in light and dark mode against `DESIGN.md` (reading width, the tradition block, the header with the new link); verify with screenshots of the list and of two saints

## 5. Admin

- [x] 5.1 Add `saint` to the admin content tables (`ItemType`, labels, `frontTypes`, path parsing and `pathFor` as `saints/<id>.md`, default front matter in `documents.ts`), the form in `FrontEditor.tsx` (title, summary, known-for, epoch, patronage one per line, tradition, the new `pairs` field kind for works, prayer name and about), the tab in `ContentListPage.tsx` and creation in `NewContentPage.tsx`; verify an admin test that creates `santa-clara`, adds a work with its "about", sees the missing references as a publish pendency, saves, and finds it in the saints list with its state, and a test that the `pairs` editor adds and removes rows

## 6. Android

- [x] 6.1 In `android/domain` add `ContentKind.Saint("Santo")`, `SaintItem` and `Saint` (with work and prayer types) in `Content.kt`, and the internal paths `/santos` and `/santos/[^/]+` in `Navigation.kt`; verify the domain tests: the kind label, and an internal link to `/santos/santa-clara` resolves to the saint route
- [x] 6.2 In `android/data` add the saint mappers in `ContentMappers.kt` (including search and related kinds) and `saints()` and `saint(id)` in `AppRepository.kt`; verify `ContentDataTest`: list and detail map every field, optional fields map to absent values, a 404 maps to not-found, and a search result of kind `saint` maps to `ContentKind.Saint`
- [x] 6.3 Add `Saints.kt` (list with the name filter ignoring accents, and the saint screen with epoch, known-for, patronage, life, tradition block, works, prayer, editorial block and "Para aprofundar"), the routes in `CaminhosApp.kt`, the Santos row in `Library.kt` and the strings in `strings.xml`; verify `ReferenceTest`: filter by name, a saint with every optional part, a saint with none shows no empty heading, and an unknown id shows the not-found screen
- [x] 6.4 Add the rows `/santos` and `/santos/:saintId` to the checklist in `docs/paridade-web-android.md`; verify the table lists both with their Android screens, and run the Android unit tests and build

## 7. Sources and content

- [x] 7.1 Create `docs/santos-fontes.md` with the research and review method (approved sources only, own words, history apart from tradition, works and prayers cited and never quoted) and one section per saint to be filled as each group lands; verify the file exists and lists the whitelist domains used
- [x] 7.2 Group A: with `pesquisa-fontes` and the `editorial` skill write `content/saints/` for `nossa-senhora`, `sao-jose`, `sao-francisco-de-assis` and `santo-antonio`, with `natureza`, references, patronage, tradition apart, works and prayer cited only (for São Francisco, say that the associated prayer is attributed to him and that its authorship is uncertain, as the approved sources only call it "attributed"), related items to existing prayers where they apply, and `responsavelEditorial`; verify the repository package checks pass for these four and each claim in `docs/santos-fontes.md` names its approved source
- [x] 7.3 Group B: the same for `santa-teresinha`, `santo-agostinho`, `sao-tomas-de-aquino` and `santa-teresa-d-avila`, with their main works listed by title and described; verify the repository package checks pass and no work text is quoted
- [x] 7.4 Group C: the same for `sao-joao-paulo-ii`, `santa-rita`, `sao-bento` and `santa-clara`, with the writings of São João Paulo II described and not quoted; verify the repository package checks pass and the shipped package has exactly the twelve saints of the `saints` spec
- [x] 7.5 Review each of the twelve against the own-words and apart-from-tradition rules (no legend in `resumo` or in the life, no quoted text of a work or prayer, no text copied from a source) and record a review note per saint in `docs/santos-fontes.md`; verify a note exists for each of the twelve

## 8. Product docs and integration

- [x] 8.1 Update `PRODUCT.md` (saints as study material with no calendar and no "saint of the day", still not a devotional app) and the route list; verify the text says what a saint page is and still says the product is not a devotional app
- [ ] 8.2 Run the full suites (Go tests, web tests, type check, lint, contract generation check, Android unit tests and build) and an end-to-end pass: header link, list and filter, each of the twelve pages, search for "agostinho", a lesson or prayer that relates to a saint, sitemap, a direct request to `/santos/santa-clara` with its page metadata, and the same saint list and screen on the Android app; verify everything passes and the admin can publish a new saint

## Workflow follow-up

- Start after `lista-oracoes` is merged and archive this change after it, so syncing the specs keeps the prayer wording (design Decision 10).
- Archive the change after the project's review requirements are satisfied.
- Follow-ups outside this change: saints beyond the twelve (content only, in batches), favorites and "Reportar um problema" for saints (each needs a migration of a `CHECK` constraint), a liturgical date as an optional field if the calendar returns, and a server-side `q` filter if the list grows.

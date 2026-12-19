# Tasks

## 1. Contract and generated types

- [x] 1.1 In `openapi/openapi.yaml` add `Devotion` (id, title, summary, bodyMarkdown, `opening`, `decade`, `closing` step arrays, `groups`, editorial), `DevotionStep` (optional prayer with id, title, bodyMarkdown, `times`, optional `instruction`), `MysteryGroup` (id, name, weekdays, mysteries with title and reference), `DevotionSummary`, the list response, `GET /devotions` and `GET /devotions/{id}` (404 `devotion_not_found`), and `devotion` in `ContentItemType`; verify the spec lints and the contract checks pass
- [x] 1.2 Regenerate `backend/internal/httpapi/types.gen.go` and `web/src/api/schema.d.ts`; verify the generation check shows no drift and the `android` CI job still passes

## 2. Runtime: loading and validation

- [x] 2.1 Add `backend/internal/contentruntime/devotions.go` (loader for `devotions/*.md`, front matter, step and group validation, prayer resolution from the prayers kind, `ListDevotions`, `GetDevotion`, `ErrDevotionNotFound`) wired into the build in `runtime.go` after prayers; verify `devotions_test.go`: valid devotion, `vezes` default one, instruction step, step with neither or both fails, unknown prayer fails naming file and prayer, weekday in two groups fails, mystery without reference fails, devotion without groups valid, file name differing from id, duplicate id, missing directory, alphabetical order with accents, reload keeps previous content
- [x] 2.2 Add `devotion` to `parseDocument`, `packagePathRe` and the sentinel regexp in `validate.go`, and to `contentstore` (`TypeDevotion`, `ItemType`, `IsPackagePath` for `devotions/*.md`); verify tests: a devotion file is typed `devotion`, a bad one is rejected on publish naming its path, a reload with a bad one keeps the previous content
- [x] 2.3 Add editorial parsing for devotions (same `parseEditorial` as prayers) and the Rosary check in `package_mvp_test.go` (devotion `terco`, four groups, each weekday 0-6 in exactly one group, every mystery with a reference, published, editorial responsible, at least one reference); verify the check fails naming `luminosos` on a copy of the package without it

## 3. HTTP API, SEO and admin API

- [x] 3.1 Add `backend/internal/httpapi/handler_devotions.go` and the two routes in `handler.go`; verify httptest: list without a session, one devotion with resolved prayer text and editorial object, empty groups array when absent, 404 `devotion_not_found`
- [x] 3.2 Update `seo.go`: `/devocoes` default metadata, `/devocoes/<id>` with title, summary and `og:type=article`, 404 with default metadata for an unknown id, devotions in `sitemapXML`; verify tests for each, including escaping of a title with markup characters
- [x] 3.3 Update `handler_admin_content.go` so `devotion` is a valid content type; verify an admin list filtered by `type=devotion` returns only devotions and an invalid type is still rejected

## 4. Web: devotion pages and guide

- [x] 4.1 Add `fetchDevotions` and `fetchDevotion` in `web/src/lib/api.ts`, the header entry "Devoções" in `web/src/lib/navigation.ts` and the routes `devocoes` and `devocoes/:devotionId` in `web/src/App.tsx`; verify the link appears in the header and opens the list
- [x] 4.2 Build `DevotionsPage.tsx` (alphabetical list, loading, error and empty states) and `devotions.test.tsx` for order, links, empty state
- [x] 4.3 Add a pure function that flattens a devotion and a group into the list of positions (opening, decade per mystery with `vezes` expanded, closing) with its unit test on a small example that is also used on Android; verify the positions, the labels "Dezena 2 de 5, Ave-Maria 4 de 10" and the total count of the Rosary (opening + 5 decades + closing)
- [x] 4.4 Build `DevotionPage.tsx`: explanation, editorial block and "Para aprofundar", the group chooser with the group of the weekday preselected (injectable date for tests), and the guide with Avançar, Voltar, Recomeçar, mystery title and reference, a link to the prayer page; no favorite, no report, no XP; verify tests: group by weekday for all seven days, change of group restarts, back disabled on first and advance disabled on last, restart, not-found, no storage written
- [x] 4.5 Accessibility and layout of the guide: live region for position and step, buttons with focus ring, no horizontal scroll at 360 px, thumb-reachable controls, light and dark; verify with an axe check in the test and screenshots on mobile width of the list and three guide steps, against `DESIGN.md`
- [x] 4.6 Tab icon: generate `web/public/favicon-32.png` and `web/public/apple-touch-icon.png` (180) from `favicon.svg`, declare them in `web/index.html`; verify the files render the same drawing as the Android launcher foreground and the three links are in the served HTML

## 5. Admin

- [x] 5.1 Read `StructureEditors.tsx` and decide the editor (structured lists, else a validated YAML area, per design Decision 7); add `devotion` to the admin tables (`ItemType`, labels, `frontTypes`, path parsing, `pathFor` as `devotions/<id>.md`, default front matter), the tab in `ContentListPage.tsx` and creation in `NewContentPage.tsx`; verify an admin test that creates a devotion, adds an opening step with `pai-nosso`, saves, finds it in the list, and sees an unknown prayer as a publish pendency

## 6. Android

- [x] 6.1 In `android/domain` add `ContentKind.Devotion`, `Devotion`, `DevotionStep`, `MysteryGroup` and the flatten function with its test using the same example as 4.3, the group-of-weekday function, and the paths `/devocoes` and `/devocoes/[^/]+` in `Navigation.kt`; verify domain tests: positions and labels, weekday for 0-6, internal link resolves
- [x] 6.2 In `android/data` add mappers and `devotions()` and `devotion(id)` in `AppRepository.kt`; verify `ContentDataTest`: list and detail map every field, a 404 maps to not-found
- [x] 6.3 Add `Devotions.kt` (list and guided screen), the routes in `CaminhosApp.kt`, the Devoções row in `Library.kt` and strings in `strings.xml`; verify `ReferenceTest`: group of the day, change of group, advance and back limits, restart, not-found, no meditation text shown for a mystery
- [x] 6.4 Add the rows `/devocoes` and `/devocoes/:devotionId` to `docs/paridade-web-android.md`; verify the table lists both, and run the Android unit tests and build

## 7. Sources and content

- [x] 7.1 Create `docs/terco-fontes.md` with the method (approved sources only, own words, Bible by reference only, nothing from the CNBB or other protected prayer books) and one section per group to fill as each lands; verify the file lists the whitelist domains used
- [x] 7.2 With `pesquisa-fontes` and `editorial`, write `sinal-da-cruz` with only the short formula "Em nome do Pai e do Filho e do Espírito Santo. Amém." in `content/prayers/`; verify the prayer check passes with eight prayers and each source is recorded in `docs/terco-fontes.md` (if one cannot be cleared, apply the fallback of design Decision 6 and update the prayers spec text before archive)
- [x] 7.3 Write the mysteries gozosos and luminosos (titles and Bible references only, no meditation text) in `content/devotions/terco.md` together with the structure and the explanation body; verify the Rosary check passes for these groups and no Bible text or Magisterium text is quoted
- [x] 7.4 Write the mysteries dolorosos and gloriosos the same way (titles and references) and finish the references (Catechism and *Rosarium Virginis Mariae* from `vatican.va`); verify the Rosary check passes with all four groups and every weekday mapped once
- [x] 7.5 Editorial review of the twenty titles and Bible references (names as in the sources, each locator checked against the Bible, no legend as fact) and a review note per group in `docs/terco-fontes.md`; verify a note exists for each of the four groups

## 8. Product docs and integration

- [x] 8.1 Update `PRODUCT.md` (devotions as a guide to the form of the prayer, not a devotional app: no reminders, streaks, saved position) and the route list; verify the text says what the guide is and what it is not
- [x] 8.2 Run the full suites (Go tests, web tests, type check, lint, contract generation check, Android unit tests and build) and an end-to-end pass: header link, list, the Rosary on web with the group of today and another group, the whole sequence of one group, a direct request to `/devocoes/terco` with its metadata, sitemap, the same flow on Android, the tab icon in a browser without SVG favicon support if available; verify everything passes and the admin can publish a changed step

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Follow-ups outside this change: other devotions (Rosary of Mercy, Via Sacra), search and related items for devotions, favorites and reports for devotions (need a migration of a `CHECK` constraint), saving the guide position, liturgical-season variation of the Sunday mysteries if the calendar returns.

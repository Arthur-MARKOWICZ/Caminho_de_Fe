# Tasks

## 1. Contract and generated types

- [x] 1.1 In `openapi/openapi.yaml` add `Prayer` (id, title, summary, bodyMarkdown, optional origin and latin, editorial, related), `PrayerSummary` (id, title, summary, nature), the list response, `GET /prayers` and `GET /prayers/{id}` (404 error `prayer_not_found`), and `prayer` in `SearchResultKind`, `RelatedKind` and `ContentItemType`; verify the spec lints and the existing contract checks still pass
- [x] 1.2 Regenerate `backend/internal/httpapi/types.gen.go` and `web/src/api/schema.d.ts`; verify the repository's generation check shows no drift and the `android` CI job still passes on the contract change

## 2. Runtime: loading, listing, related items and search

- [x] 2.1 Add `backend/internal/contentruntime/prayers.go` (loader for `prayers/*.md`, front matter, validation, `ListPrayers`, `GetPrayer`, `ErrPrayerNotFound`) and wire it into the package build in `runtime.go`; verify `prayers_test.go` covers a valid prayer, optional `origem` and `latim`, empty id, title, summary and body, file name differing from id, duplicate id, a missing `prayers` directory, and alphabetical order with accents
- [x] 2.2 Add `prayer` to `parseDocument`, `packagePathRe` and the sentinel regexp in `validate.go`, and to `contentstore` (`TypePrayer`, `ItemType`, `IsPackagePath` for `prayers/*.md`); verify tests that a prayer file is typed `prayer`, that a bad prayer is rejected on publish naming its path, and that a reload with a bad prayer keeps the previous content
- [x] 2.3 Extend `related.go` (`pagePath` returns `/oracoes/<id>`, `parseRelated` accepts `prayer`, `resolveRelated` resolves prayers and resolves prayers' own related items) and update the failure message in `validate.go`; verify `related_test.go` cases: a lesson relates to a prayer, a missing prayer fails as a broken reference, a prayer declares related items, and the path of the item is `/oracoes/<id>`
- [x] 2.4 Extend `search.go` (`KindPrayer`, `kindRank` last, one `add` loop over prayers with path `/oracoes/<id>`); verify `search_test.go`: a prayer is found by title and by body, ties list the prayer after the other kinds, and the order of the existing kinds is unchanged
- [x] 2.5 Add the editorial parsing for prayers (same `parseEditorial` call as the library) and include them in the repository package checks in `package_mvp_test.go` (published, editorial responsible, doctrinal items cite a primary source); verify a draft prayer and a prayer without `responsavelEditorial` are reported by name in a copy of the repository package

## 3. HTTP API and SEO

- [x] 3.1 Add `backend/internal/httpapi/handler_prayers.go` and the two routes in `handler.go`; verify httptest cases: list without a session, one prayer with editorial object and related items, optional fields omitted when absent, 404 with `prayer_not_found`
- [x] 3.2 Update `seo.go`: `/oracoes` default metadata, `/oracoes/<id>` with title, summary description and `og:type=article`, 404 with default metadata for an unknown id, and prayers in `sitemapXML`; verify tests for each, including escaping of a title with markup characters
- [x] 3.3 Update `handler_admin_content.go` (`validContentType` and the query error message) so `prayer` is a valid content type; verify an admin list filtered by `type=prayer` returns only prayers and an invalid type is still rejected

## 4. Web: prayers pages and shared pieces

- [x] 4.1 Add `fetchPrayers` and `fetchPrayer` in `web/src/lib/api.ts`, the header entry "Orações" in `web/src/lib/navigation.ts` and the routes `oracoes` and `oracoes/:prayerId` in `web/src/App.tsx`; verify the link appears on a lesson screen and opens the prayers page
- [x] 4.2 Build `PrayersPage.tsx` (list with title and summary, alphabetical, empty-state message, loading and error states like the library) and verify `prayers.test.tsx`: order, links, empty state
- [x] 4.3 Build `PrayerPage.tsx`: title, body with `white-space: pre-line`, a Latin block with `lang="la"` and an origin block only when present, back link, not-found message, the editorial block and the "Para aprofundar" block; no favorite toggle and no "Reportar um problema"; verify tests: verses on separate lines, Latin and origin shown only when present, no empty heading, not-found, editorial block with nature and references, related block lists a related prayer
- [x] 4.4 Update `RelatedBlock.tsx` and `SearchPage.tsx` for the kind `prayer` (kind label "Oração" and link to its path); verify tests: a lesson's related prayer links to `/oracoes/<id>` and a search result of kind `prayer` shows its label and link
- [x] 4.5 Check the prayer screen in the running app on mobile width and in light and dark mode against `DESIGN.md` (reading width, verse spacing, contrast); verify with screenshots of the list and of two prayers

## 5. Admin

- [x] 5.1 Add `prayer` to the admin content tables: `ItemType`, labels, `frontTypes`, path parsing and `pathFor` (`prayers/<id>.md`) and the default front matter in `documents.ts`; the form fields for title, summary, `origem` and `latim` in `FrontEditor.tsx`; the tab in `ContentListPage.tsx`; creation in `NewContentPage.tsx`; the preview of a prayer with `white-space: pre-line`; verify an admin test that creates `ave-maria`, sees the missing references as a publish pendency, saves, and finds it in the prayers list with its state

## 6. Content and documentation

- [x] 6.1 Create `docs/oracoes-fontes.md`: the source book (title, publisher, year, ISBN), the page of each prayer, the summary of the Edições CNBB answer (author fills in the date received), the exclusion list from design Decision 9, and the sources checked and rejected; verify the file exists and the PDF is not in the repository (`git ls-files` shows no PDF of the manual)
- [x] 6.2 With the `editorial` skill, decide `natureza`, references, theme and dates for each of the seven prayers; verify the table is recorded in `docs/oracoes-fontes.md` and each `doutrinaria` prayer has a primary-source reference
- [ ] 6.3 Create `content/prayers/*.md` for `pai-nosso`, `ave-maria`, `gloria`, `credo`, `salve-rainha`, `ato-de-contricao` and `anjo-da-guarda`, transcribed from the manual pages by the author and reviewed word by word, with `responsavelEditorial` set; add `latim` only for `pai-nosso` and `credo`, checked against the Latin Catechism at `vatican.va`; add `origem` only where an approved source supports it (Pai-Nosso and Credo, from the Catechism); verify the repository package checks pass (all seven `published`, editor set) and the prayer check from the `prayers` spec passes
- [ ] 6.4 Check each of the seven texts against the exclusion list (no Nicene Creed, no "Glória a Deus nas alturas", no Angelus or its collect, no Scripture text) and keep the manual's footnotes and introduction out; verify with a review note per prayer in `docs/oracoes-fontes.md`
- [x] 6.5 Update `PRODUCT.md` (Product Purpose, Positioning and routes: traditional prayers are study material, not a devotional app) and the route list; verify the text no longer says the product has no prayers and still says it is not a devotional app

## 7. Parity and integration

- [x] 7.1 Comment on the Android issue (change 3 of issue 76) that prayers join the library, glossary and timeline screens, citing `docs/paridade-web-android.md`; verify the comment exists and the issue 68 thread links to it
- [ ] 7.2 Run the full suites (Go tests, web tests, type check, lint, contract generation check) and an end-to-end pass through the running app: header link, list, each prayer, search for "salve", a lesson that relates to a prayer, sitemap and a direct request to `/oracoes/pai-nosso` with the page metadata; verify everything passes and the admin can publish a new prayer

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Follow-ups outside this change: favorites of prayers (issue 74), a report-a-problem button for prayers (needs a migration of the reports `CHECK`), the Rosary guide (issue 73), a courtesy confirmation from the Arquidiocese de São Paulo or ACN, and the Latin of the remaining prayers once a verified source exists.

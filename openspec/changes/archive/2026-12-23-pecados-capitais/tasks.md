# Tasks

## 1. Contract

- [x] 1.1 Merge the current `main`, then add to `openapi/openapi.yaml` the schemas `Sin`, `SinSummary`, `SinVirtue`, the list response, `GET /sins`, `GET /sins/{id}` (404 `sin_not_found`) and `sin` in `SearchResultKind` and `ContentItemType`; verify the contract checks pass
- [x] 1.2 Regenerate `types.gen.go` and `web/src/api/schema.d.ts`; verify the generation check shows no drift

## 2. Backend

- [x] 2.1 Add `contentruntime/sins.go` (load, validate, order, `ListSins`, `GetSin`, related resolution) wired in `runtime.go`; verify `sins_test.go` with a fixture: complete file, each required field empty, blank list, repeated and non-positive `ordem`, file name differing from id, broken related item, missing directory, list order
- [x] 2.2 Add `sin` to `validate.go`, `contentstore` (`ItemType`, `IsPackagePath`) and the valid types of `handler_admin_content.go`; verify publishing a bad file is refused naming its path and the admin list filters by `type=sin`
- [x] 2.3 Add capital sins to `search.go` (rank 6); verify tests: found by name with its path, last on a tie
- [x] 2.4 Add `handler_sins.go`, the routes and `seo.go` metadata, 404 and sitemap; verify httptest for list, detail, `sin_not_found`, metadata and sitemap

## 3. Web

- [x] 3.1 Add the API calls, routes, header link, list page, sin page (with the suggestion label and temptation note) and the search kind label; verify tests: order, every part shown, not-found, related prayer link, no favorite, report or checkbox
- [x] 3.2 Check layout and accessibility at 360 px and desktop, light and dark, including the header; verify with screenshots and headings in order
- [x] 3.3 Add the admin type, form fields, list tab and creation; verify an admin test that creates a sin, saves it and sees a missing question as a publish pendency

## 4. Android

- [x] 4.1 Add `ContentKind` "Pecado capital", models and link paths in `domain`, mappers and calls in `data`; verify `NavigationTest` and `ContentDataTest`, including 404
- [x] 4.2 Add `Sins.kt` (list and screen), routes, the Biblioteca row and strings; verify `ReferenceTest`: order, every part, suggestion label, not-found, open from search
- [x] 4.3 Add the two routes to `docs/paridade-web-android.md`; verify unit tests and build pass

## 5. Content

- [x] 5.1 With `pesquisa-fontes`, verify CIC §1866 and the sources of each sin and record them in `docs/pecados-capitais-fontes.md`; verify only whitelist domains appear
- [x] 5.2 Write `soberba`, `avareza`, `inveja` and `ira` in `content/sins/`; verify the package loads
- [x] 5.3 Write `luxuria`, `gula` and `preguica`; verify the package loads and the list has seven in order
- [x] 5.4 Add the repository check (seven sins, published, editorial responsible, `doutrinaria` with Catechism reference, `prayer:ato-de-contricao`, Penance lesson link matching the catalog); verify it passes and fails on a copy without `gula`
- [x] 5.5 Editorial review of the seven with `editorial`: doctrine versus suggestion, temptation versus sin, welcoming tone, no scrupulosity, no copied text; verify a note per sin in the sources document

## 6. Docs and integration

- [x] 6.1 Update `PRODUCT.md` with the section and its routes; verify it says it is study material with no tracking
- [x] 6.2 Run Go tests, web tests, type check, lint, contract check, Android tests and build, and walk the flow (header, list, a sin, its links, search, sitemap, admin publish) on web and Android; verify all pass

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Possible follow-ups: link the opposed virtues to the pages of issue 104; let other content point to a capital sin.

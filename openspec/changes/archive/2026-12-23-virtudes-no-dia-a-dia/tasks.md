# Tasks

## 1. Contract

- [x] 1.1 In `openapi/openapi.yaml` add `Virtue`, `VirtueSummary`, the list response, `GET /virtues`, `GET /virtues/{id}` (404 `virtue_not_found`) and `virtue` in `ContentItemType`; verify the spec lints
- [x] 1.2 Regenerate `httpapi/types.gen.go` and `web/src/api/schema.d.ts`; verify no drift

## 2. Backend

- [x] 2.1 Add `contentruntime/virtues.go` (loader, validation, `ListVirtues`, `GetVirtue`) and related items in `related.go`, wired in `runtime.go`; verify `virtues_test.go` covers each failure in the `virtues` spec, order, missing directory, reload and broken related item
- [x] 2.2 Register `virtue` / `virtues/*.md` in `validate.go` and `contentstore` (`TypeVirtue`, `ItemType`, `IsPackagePath`); verify a bad file is rejected on publish naming its path
- [x] 2.3 Add `handler_virtues.go`, the routes, `seo.go` (metadata, 404, sitemap) and `virtue` in `handler_admin_content.go`; verify httptest for each

## 3. Web

- [x] 3.1 Add `fetchVirtues`/`fetchVirtue`, routes, header entry, `VirtuesPage.tsx` and `VirtuePage.tsx`; verify `virtues.test.tsx` (groups, sections, not-found, states, axe)
- [x] 3.2 Check the header and both pages at 360, 768, 1024 and 1280 px, light and dark, against `DESIGN.md`; verify with screenshots

## 4. Admin

- [x] 4.1 Add `virtue` to the admin tables, list tab, creation and `pathFor` (`virtues/<id>.md`), using `pairs` and `lines` fields; verify an admin test that creates, saves and lists a virtue

## 5. Android

- [x] 5.1 Add `ContentKind.Virtue`, models and `/virtudes` paths in `domain`, mappers and calls in `data`; verify domain and `ContentDataTest` tests
- [x] 5.2 Add list and detail screens, routes, Library row and strings; verify `ReferenceTest` (grouping, sections, links, not-found) and the build
- [x] 5.3 Add the two routes to `docs/paridade-web-android.md`; verify both rows are listed

## 6. Content

- [x] 6.1 Start `docs/virtudes-fontes.md` and, with `pesquisa-fontes` and `editorial`, write the four cardinal virtues in `content/virtues/`; verify each source is recorded and no protected text is copied
- [x] 6.2 Write the three theological virtues the same way; verify the same
- [x] 6.3 Add the repository check (seven virtues, references, five practice areas, saint, prayer, existing sacrament lesson link) to `package_mvp_test.go`; verify it passes and fails naming a removed virtue

## 7. Integration

- [x] 7.1 Update `PRODUCT.md`; verify it says the section is study material and tracks nothing
- [x] 7.2 Run Go, web, lint, type check, generation check and Android tests and build, then an end-to-end pass on web and Android (list, a cardinal and a theological virtue, related links, sacrament link, sitemap, admin publish); verify all pass
